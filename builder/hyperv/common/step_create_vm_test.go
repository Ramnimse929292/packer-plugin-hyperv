package common

import (
	"context"
	"io"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepCreateVM_Run(t *testing.T) {
	state := testState(t)
	step := &StepCreateVM{
		VMName:         "test-vm",
		Generation:     1,
		ProcessorCount: 2,
		MemorySize:     2048,
		DiskSize:       40960,
		DiskBlockSize:  32,
		SwitchName:     "Default Switch",
	}

	// Run the step
	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatalf("expected ActionContinue, got %v", action)
	}

	// Verify VM was created
	driver := state.Get("driver").(*MockDriver)
	if !driver.CreatedVMs["test-vm"] {
		t.Fatal("VM was not created")
	}

	// Verify processor count was set
	if driver.ProcessorCounts["test-vm"] != 2 {
		t.Fatalf("expected processor count 2, got %d", driver.ProcessorCounts["test-vm"])
	}

	// Verify state was set
	vmName := state.Get("vm_name").(string)
	if vmName != "test-vm" {
		t.Fatalf("expected vm_name 'test-vm', got '%s'", vmName)
	}
}

func TestStepCreateVM_VMAlreadyExists(t *testing.T) {
	state := testState(t)
	driver := state.Get("driver").(*MockDriver)
	driver.CreatedVMs["test-vm"] = true

	step := &StepCreateVM{
		VMName:     "test-vm",
		Generation: 1,
		MemorySize: 2048,
		DiskSize:   40960,
		SwitchName: "Default Switch",
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionHalt {
		t.Fatal("expected ActionHalt when VM already exists")
	}
}

func TestStepCreateVM_Cleanup(t *testing.T) {
	state := testState(t)
	driver := state.Get("driver").(*MockDriver)
	driver.CreatedVMs["test-vm"] = true
	driver.RunningVMs["test-vm"] = true

	step := &StepCreateVM{
		VMName:    "test-vm",
		vmCreated: true,
	}

	state.Put("vm_name", "test-vm")
	step.Cleanup(state)

	if driver.CreatedVMs["test-vm"] {
		t.Fatal("VM was not deleted during cleanup")
	}
	if driver.RunningVMs["test-vm"] {
		t.Fatal("VM was not stopped during cleanup")
	}
}

func testState(t *testing.T) multistep.StateBag {
	state := new(multistep.BasicStateBag)
	driver := NewMockDriver()
	state.Put("driver", driver)
	state.Put("ui", &testUi{})
	state.Put("temp_dir", t.TempDir())
	return state
}

// testUi is a minimal packer.Ui implementation for testing.
type testUi struct{}

func (u *testUi) Ask(query string) (string, error) { return "", nil }
func (u *testUi) Say(message string)                {}
func (u *testUi) Message(message string)             {}
func (u *testUi) Error(message string)               {}
func (u *testUi) Machine(t string, args ...string)   {}
func (u *testUi) TrackProgress(src string, currentSize, totalSize int64, stream io.ReadCloser) io.ReadCloser {
	return stream
}
