package common

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepWaitForBoot waits for the VM to boot and get an IP address.
type StepWaitForBoot struct {
	BootWait time.Duration
}

func (s *StepWaitForBoot) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)
	vmName := state.Get("vm_name").(string)

	if s.BootWait > 0 {
		ui.Say(fmt.Sprintf("Waiting %s for boot...", s.BootWait))
		select {
		case <-time.After(s.BootWait):
		case <-ctx.Done():
			return multistep.ActionHalt
		}
	}

	ui.Say("Waiting for VM to get an IP address...")

	// Poll for IP address with timeout
	timeout := 10 * time.Minute
	deadline := time.Now().Add(timeout)
	pollInterval := 5 * time.Second

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return multistep.ActionHalt
		default:
		}

		ip, err := driver.GetVMIPAddress(vmName)
		if err == nil && ip != "" {
			ui.Message(fmt.Sprintf("VM IP address: %s", ip))
			state.Put("ip_address", ip)
			return multistep.ActionContinue
		}

		ui.Message("Waiting for IP address...")
		select {
		case <-time.After(pollInterval):
		case <-ctx.Done():
			return multistep.ActionHalt
		}
	}

	err := fmt.Errorf("timeout waiting for VM to get an IP address after %s", timeout)
	state.Put("error", err)
	ui.Error(err.Error())
	return multistep.ActionHalt
}

func (s *StepWaitForBoot) Cleanup(state multistep.StateBag) {
	// Nothing to clean up
}
