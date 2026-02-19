package common

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepCreateTempDir creates a temporary directory for the build.
type StepCreateTempDir struct {
	tempDir string
}

func (s *StepCreateTempDir) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)

	ui.Say("Creating temporary directory...")

	tempDir, err := os.MkdirTemp("", "packer-hyperv-")
	if err != nil {
		err = fmt.Errorf("error creating temporary directory: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	s.tempDir = tempDir
	state.Put("temp_dir", tempDir)
	ui.Message(fmt.Sprintf("Temporary directory: %s", tempDir))

	return multistep.ActionContinue
}

func (s *StepCreateTempDir) Cleanup(state multistep.StateBag) {
	if s.tempDir != "" {
		ui := state.Get("ui").(packer.Ui)
		ui.Say("Cleaning up temporary directory...")
		os.RemoveAll(s.tempDir)
	}
}
