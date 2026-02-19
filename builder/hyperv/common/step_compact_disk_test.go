package common

import (
	"context"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepCompactDisk_Skip(t *testing.T) {
	state := testState(t)
	step := &StepCompactDisk{SkipCompaction: true}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue when skipping compaction")
	}
}

func TestStepCompactDisk_NoVHD(t *testing.T) {
	state := testState(t)
	step := &StepCompactDisk{SkipCompaction: false}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue when no VHD path")
	}
}

func TestStepCompactDisk_Run(t *testing.T) {
	state := testState(t)
	state.Put("vhd_path", "C:\\test.vhdx")
	step := &StepCompactDisk{SkipCompaction: false}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue")
	}
}

func TestStepCompactDisk_Error(t *testing.T) {
	state := testState(t)
	driver := state.Get("driver").(*MockDriver)
	driver.Errors["CompactVirtualHardDisk"] = errMock("compact failed")
	state.Put("vhd_path", "C:\\test.vhdx")

	step := &StepCompactDisk{SkipCompaction: false}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionHalt {
		t.Fatal("expected ActionHalt on compact error")
	}
}
