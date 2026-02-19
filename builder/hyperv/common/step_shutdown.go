package common

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepShutdown shuts down the VM gracefully or forcefully.
type StepShutdown struct {
	ShutdownCommand string
	ShutdownTimeout time.Duration
}

func (s *StepShutdown) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)
	vmName := state.Get("vm_name").(string)

	if s.ShutdownCommand != "" {
		ui.Say("Executing shutdown command...")

		comm := state.Get("communicator").(packer.Communicator)
		cmd := &packer.RemoteCmd{Command: s.ShutdownCommand}
		if err := comm.Start(ctx, cmd); err != nil {
			err = fmt.Errorf("error sending shutdown command: %s", err)
			state.Put("error", err)
			ui.Error(err.Error())
			return multistep.ActionHalt
		}

		// Wait for the VM to stop
		ui.Message(fmt.Sprintf("Waiting up to %s for shutdown...", s.ShutdownTimeout))
		deadline := time.Now().Add(s.ShutdownTimeout)
		for time.Now().Before(deadline) {
			running, _ := driver.IsRunning(vmName)
			if !running {
				ui.Message("VM has been shut down successfully.")
				return multistep.ActionContinue
			}
			select {
			case <-time.After(1 * time.Second):
			case <-ctx.Done():
				return multistep.ActionHalt
			}
		}

		ui.Error("Timeout waiting for graceful shutdown. Forcing power off...")
	} else {
		ui.Say("No shutdown command specified. Forcing power off...")
	}

	// Force stop
	err := driver.StopVirtualMachine(vmName)
	if err != nil {
		err = fmt.Errorf("error stopping VM: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Message("VM powered off.")
	return multistep.ActionContinue
}

func (s *StepShutdown) Cleanup(state multistep.StateBag) {
	// Nothing to clean up
}
