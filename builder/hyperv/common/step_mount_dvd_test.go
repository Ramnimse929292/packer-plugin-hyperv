package common

import (
	"context"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepMountDVD_Run(t *testing.T) {
	state := testState(t)
	driver := state.Get("driver").(*MockDriver)
	driver.CreatedVMs["test-vm"] = true
	state.Put("vm_name", "test-vm")
	state.Put("iso_path", "C:\\test.iso")

	step := &StepMountDVD{}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue")
	}

	if driver.DVDMounted["test-vm"] != "C:\\test.iso" {
		t.Fatal("DVD was not mounted correctly")
	}
}

func TestStepMountDVD_Cleanup(t *testing.T) {
	state := testState(t)
	driver := state.Get("driver").(*MockDriver)
	driver.CreatedVMs["test-vm"] = true
	driver.DVDMounted["test-vm"] = "C:\\test.iso"
	state.Put("vm_name", "test-vm")

	step := &StepMountDVD{mounted: true}
	step.Cleanup(state)

	if _, ok := driver.DVDMounted["test-vm"]; ok {
		t.Fatal("DVD should have been unmounted during cleanup")
	}
}
