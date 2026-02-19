package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepStartVM starts the Hyper-V virtual machine.
type StepStartVM struct{}

func (s *StepStartVM) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)
	vmName := state.Get("vm_name").(string)

	ui.Say(fmt.Sprintf("Starting virtual machine: %s...", vmName))

	err := driver.StartVirtualMachine(vmName)
	if err != nil {
		err = fmt.Errorf("error starting VM: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Message("Virtual machine started successfully.")
	return multistep.ActionContinue
}

func (s *StepStartVM) Cleanup(state multistep.StateBag) {
	// VM cleanup is handled by StepCreateVM
}
