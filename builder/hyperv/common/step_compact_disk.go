package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepCompactDisk compacts the VHD(X) to reclaim unused space before export.
type StepCompactDisk struct {
	SkipCompaction bool
}

func (s *StepCompactDisk) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)

	if s.SkipCompaction {
		ui.Message("Skipping disk compaction as requested.")
		return multistep.ActionContinue
	}

	driver := state.Get("driver").(Driver)
	vhdPath, ok := state.GetOk("vhd_path")
	if !ok {
		ui.Message("No VHD path found, skipping compaction.")
		return multistep.ActionContinue
	}

	ui.Say(fmt.Sprintf("Compacting virtual hard disk: %s...", vhdPath))

	err := driver.CompactVirtualHardDisk(vhdPath.(string))
	if err != nil {
		err = fmt.Errorf("error compacting VHD: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Message("Disk compaction complete.")
	return multistep.ActionContinue
}

func (s *StepCompactDisk) Cleanup(state multistep.StateBag) {}
