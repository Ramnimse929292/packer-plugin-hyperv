package common

import (
	"context"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepExportVM_Run(t *testing.T) {
	state := testState(t)
	driver := state.Get("driver").(*MockDriver)
	driver.CreatedVMs["test-vm"] = true
	state.Put("vm_name", "test-vm")

	outputDir := t.TempDir()
	step := &StepExportVM{
		OutputDir: outputDir,
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue")
	}

	if driver.ExportedVMs["test-vm"] != outputDir {
		t.Fatalf("expected export path '%s', got '%s'", outputDir, driver.ExportedVMs["test-vm"])
	}

	exportPath := state.Get("export_path").(string)
	if exportPath != outputDir {
		t.Fatalf("expected state export_path '%s', got '%s'", outputDir, exportPath)
	}
}

func TestStepExportVM_DriverError(t *testing.T) {
	state := testState(t)
	driver := state.Get("driver").(*MockDriver)
	driver.CreatedVMs["test-vm"] = true
	driver.Errors["ExportVirtualMachine"] = errMock("export failed")
	state.Put("vm_name", "test-vm")

	step := &StepExportVM{
		OutputDir: t.TempDir(),
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionHalt {
		t.Fatal("expected ActionHalt on driver error")
	}
}

type mockError struct {
	msg string
}

func (e *mockError) Error() string { return e.msg }

func errMock(msg string) error {
	return &mockError{msg: msg}
}
