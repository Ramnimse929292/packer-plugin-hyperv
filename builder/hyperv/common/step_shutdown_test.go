package common

import (
	"context"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepShutdown_ForceStop(t *testing.T) {
	state := testState(t)
	driver := state.Get("driver").(*MockDriver)
	driver.CreatedVMs["test-vm"] = true
	driver.RunningVMs["test-vm"] = true
	state.Put("vm_name", "test-vm")

	step := &StepShutdown{
		ShutdownCommand: "",
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue")
	}

	if driver.RunningVMs["test-vm"] {
		t.Fatal("VM should have been stopped")
	}
}
