package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepMountDVD mounts the ISO to the VM's DVD drive.
type StepMountDVD struct {
	mounted bool
}

func (s *StepMountDVD) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)
	vmName := state.Get("vm_name").(string)
	isoPath := state.Get("iso_path").(string)

	ui.Say("Mounting ISO to DVD drive...")
	ui.Message(fmt.Sprintf("ISO path: %s", isoPath))

	err := driver.MountDVDDrive(vmName, isoPath)
	if err != nil {
		err = fmt.Errorf("error mounting DVD drive: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	s.mounted = true
	ui.Message("ISO mounted successfully.")
	return multistep.ActionContinue
}

func (s *StepMountDVD) Cleanup(state multistep.StateBag) {
	if !s.mounted {
		return
	}

	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)
	vmName := state.Get("vm_name").(string)

	ui.Say("Unmounting DVD drive...")
	err := driver.UnmountDVDDrive(vmName)
	if err != nil {
		ui.Error(fmt.Sprintf("Error unmounting DVD drive: %s", err))
	}
}
