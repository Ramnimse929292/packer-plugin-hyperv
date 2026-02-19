package common

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/interpolate"
)

// StepBootCommand sends boot commands (keystrokes) to the VM via Hyper-V's
// virtual keyboard integration. This is essential for automating OS installs
// by typing boot menu options, kickstart URLs, etc.
type StepBootCommand struct {
	BootCommand []string
	BootWait    time.Duration
	VMName      string
	Ctx         interpolate.Context
	HTTPPort    int
}

func (s *StepBootCommand) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)
	driver := state.Get("driver").(Driver)
	vmName := state.Get("vm_name").(string)

	if len(s.BootCommand) == 0 {
		ui.Message("No boot command specified, skipping...")
		return multistep.ActionContinue
	}

	// Get HTTP port if available
	httpPort := 0
	if hp, ok := state.GetOk("http_port"); ok {
		httpPort = hp.(int)
	}

	// Get host IP for the switch
	hostIP := ""
	if ip, ok := state.GetOk("http_ip"); ok {
		hostIP = ip.(string)
	}

	if s.BootWait > 0 {
		ui.Say(fmt.Sprintf("Waiting %s before sending boot command...", s.BootWait))
		select {
		case <-time.After(s.BootWait):
		case <-ctx.Done():
			return multistep.ActionHalt
		}
	}

	ui.Say("Sending boot command...")

	// Build interpolation context for template variables
	s.Ctx.Data = &bootCommandTemplateData{
		HTTPIP:   hostIP,
		HTTPPort: httpPort,
		Name:     vmName,
	}

	for i, command := range s.BootCommand {
		// Interpolate the command
		cmd, err := interpolate.Render(command, &s.Ctx)
		if err != nil {
			err = fmt.Errorf("error interpolating boot command[%d]: %s", i, err)
			state.Put("error", err)
			ui.Error(err.Error())
			return multistep.ActionHalt
		}

		// Send the command as keystrokes
		err = sendKeystrokes(driver, vmName, cmd)
		if err != nil {
			err = fmt.Errorf("error sending boot command[%d]: %s", i, err)
			state.Put("error", err)
			ui.Error(err.Error())
			return multistep.ActionHalt
		}

		select {
		case <-ctx.Done():
			return multistep.ActionHalt
		default:
		}
	}

	ui.Message("Boot command sent successfully.")
	return multistep.ActionContinue
}

func (s *StepBootCommand) Cleanup(state multistep.StateBag) {}

type bootCommandTemplateData struct {
	HTTPIP   string
	HTTPPort int
	Name     string
}

// sendKeystrokes sends a string of keystrokes to a Hyper-V VM using PowerShell.
// It handles special keys like <enter>, <tab>, <esc>, <wait>, etc.
func sendKeystrokes(driver Driver, vmName string, keys string) error {
	for len(keys) > 0 {
		// Check for special keys
		if strings.HasPrefix(keys, "<wait>") {
			time.Sleep(1 * time.Second)
			keys = keys[6:]
			continue
		}
		if strings.HasPrefix(keys, "<wait5>") {
			time.Sleep(5 * time.Second)
			keys = keys[7:]
			continue
		}
		if strings.HasPrefix(keys, "<wait10>") {
			time.Sleep(10 * time.Second)
			keys = keys[8:]
			continue
		}

		// Map special keys to Hyper-V virtual key codes
		specialKey, remaining, found := matchSpecialKey(keys)
		if found {
			err := sendSpecialKey(vmName, specialKey)
			if err != nil {
				return err
			}
			keys = remaining
			// Small delay between keystrokes
			time.Sleep(50 * time.Millisecond)
			continue
		}

		// Send regular character
		r, size := utf8.DecodeRuneInString(keys)
		err := sendCharacter(vmName, r)
		if err != nil {
			return err
		}
		keys = keys[size:]
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

// matchSpecialKey checks if the string starts with a known special key sequence.
func matchSpecialKey(s string) (keyCode int, remaining string, found bool) {
	specialKeys := map[string]int{
		"<enter>":     0x1C,
		"<return>":    0x1C,
		"<esc>":       0x01,
		"<tab>":       0x0F,
		"<bs>":        0x0E,
		"<del>":       0x53,
		"<insert>":    0x52,
		"<home>":      0x47,
		"<end>":       0x4F,
		"<pageUp>":    0x49,
		"<pageDown>":  0x51,
		"<up>":        0x48,
		"<down>":      0x50,
		"<left>":      0x4B,
		"<right>":     0x4D,
		"<spacebar>":  0x39,
		"<f1>":        0x3B,
		"<f2>":        0x3C,
		"<f3>":        0x3D,
		"<f4>":        0x3E,
		"<f5>":        0x3F,
		"<f6>":        0x40,
		"<f7>":        0x41,
		"<f8>":        0x42,
		"<f9>":        0x43,
		"<f10>":       0x44,
		"<f11>":       0x57,
		"<f12>":       0x58,
	}

	for key, code := range specialKeys {
		if strings.HasPrefix(strings.ToLower(s), key) {
			return code, s[len(key):], true
		}
	}
	return 0, s, false
}

// sendSpecialKey sends a special key scancode to the VM via PowerShell.
func sendSpecialKey(vmName string, scanCode int) error {
	cmd := fmt.Sprintf(
		`$vm = Get-VM -Name "%s"; `+
			`$kb = Get-VMKeyboard -VM $vm; `+
			`$kb.TypeScancodes(@(0x%02X, 0x%02X + 0x80))`,
		vmName, scanCode, scanCode,
	)
	return runPowerShellCommandExpectSuccess(cmd)
}

// sendCharacter sends a regular character to the VM via PowerShell.
func sendCharacter(vmName string, char rune) error {
	cmd := fmt.Sprintf(
		`$vm = Get-VM -Name "%s"; `+
			`$kb = Get-VMKeyboard -VM $vm; `+
			`$kb.TypeText("%s")`,
		vmName, escapeForPowerShell(string(char)),
	)
	return runPowerShellCommandExpectSuccess(cmd)
}

// escapeForPowerShell escapes special characters for PowerShell strings.
func escapeForPowerShell(s string) string {
	s = strings.ReplaceAll(s, "`", "``")
	s = strings.ReplaceAll(s, `"`, "`\"")
	s = strings.ReplaceAll(s, "$", "`$")
	return s
}
