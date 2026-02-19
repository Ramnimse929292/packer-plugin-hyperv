package common

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepExportVM exports the VM to the output directory.
type StepExportVM struct {
	OutputDir string
}

func (s *StepExportVM) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)
	vmName := state.Get("vm_name").(string)

	ui.Say(fmt.Sprintf("Exporting virtual machine to: %s...", s.OutputDir))

	// Ensure output directory exists
	err := os.MkdirAll(s.OutputDir, 0755)
	if err != nil {
		err = fmt.Errorf("error creating output directory: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	err = driver.ExportVirtualMachine(vmName, s.OutputDir)
	if err != nil {
		err = fmt.Errorf("error exporting VM: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put("export_path", s.OutputDir)
	ui.Message("Virtual machine exported successfully.")
	return multistep.ActionContinue
}

func (s *StepExportVM) Cleanup(state multistep.StateBag) {
	// Nothing to clean up - user wants the export
}
