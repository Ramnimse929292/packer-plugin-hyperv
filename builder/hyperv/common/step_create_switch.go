package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepCreateSwitch verifies or creates a Hyper-V virtual switch.
type StepCreateSwitch struct {
	SwitchName    string
	createdSwitch bool
}

func (s *StepCreateSwitch) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)

	ui.Say(fmt.Sprintf("Checking for virtual switch: %s...", s.SwitchName))

	exists, err := driver.GetSwitchByName(s.SwitchName)
	if err != nil {
		err = fmt.Errorf("error checking for virtual switch: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if exists {
		ui.Message(fmt.Sprintf("Virtual switch '%s' already exists.", s.SwitchName))
	} else {
		ui.Message(fmt.Sprintf("Virtual switch '%s' not found. It must be created manually or use 'Default Switch'.", s.SwitchName))
		err = fmt.Errorf("virtual switch '%s' does not exist. Please create it or use an existing switch", s.SwitchName)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put("switch_name", s.SwitchName)
	return multistep.ActionContinue
}

func (s *StepCreateSwitch) Cleanup(state multistep.StateBag) {
	// We don't delete switches we didn't create
}
