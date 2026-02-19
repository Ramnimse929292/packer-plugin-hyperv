package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepMountFloppyDrive mounts a floppy image to the VM (Gen 1 only).
type StepMountFloppyDrive struct {
	mounted bool
}

func (s *StepMountFloppyDrive) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)

	// Check if there's a floppy path in state
	floppyPathRaw, ok := state.GetOk("floppy_path")
	if !ok {
		ui.Message("No floppy disk to mount, skipping...")
		return multistep.ActionContinue
	}

	driver := state.Get("driver").(Driver)
	vmName := state.Get("vm_name").(string)
	floppyPath := floppyPathRaw.(string)

	ui.Say("Mounting floppy drive...")
	ui.Message(fmt.Sprintf("Floppy path: %s", floppyPath))

	err := driver.MountFloppyDrive(vmName, floppyPath)
	if err != nil {
		err = fmt.Errorf("error mounting floppy drive: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	s.mounted = true
	ui.Message("Floppy drive mounted successfully.")
	return multistep.ActionContinue
}

func (s *StepMountFloppyDrive) Cleanup(state multistep.StateBag) {
	if !s.mounted {
		return
	}

	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)
	vmName := state.Get("vm_name").(string)

	ui.Say("Unmounting floppy drive...")
	err := driver.UnmountFloppyDrive(vmName)
	if err != nil {
		ui.Error(fmt.Sprintf("Error unmounting floppy drive: %s", err))
	}
}
