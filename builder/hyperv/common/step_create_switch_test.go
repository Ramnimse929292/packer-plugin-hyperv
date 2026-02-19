package common

import (
	"context"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepCreateSwitch_Exists(t *testing.T) {
	state := testState(t)

	step := &StepCreateSwitch{
		SwitchName: "Default Switch",
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue when switch exists")
	}

	switchName := state.Get("switch_name").(string)
	if switchName != "Default Switch" {
		t.Fatalf("expected switch_name 'Default Switch', got '%s'", switchName)
	}
}

func TestStepCreateSwitch_NotExists(t *testing.T) {
	state := testState(t)

	step := &StepCreateSwitch{
		SwitchName: "NonExistentSwitch",
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionHalt {
		t.Fatal("expected ActionHalt when switch does not exist")
	}
}
