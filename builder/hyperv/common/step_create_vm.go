package common

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepCreateVM creates the Hyper-V virtual machine.
type StepCreateVM struct {
	VMName                         string
	Generation                     int
	ProcessorCount                 int
	MemorySize                     int
	EnableDynamicMemory            bool
	EnableSecureBoot               bool
	SecureBootTemplate             string
	EnableTPM                      bool
	DiskSize                       int
	DiskBlockSize                  int
	SwitchName                     string
	EnableVirtualizationExtensions bool
	EnableMACAddressSpoofing       bool
	vmCreated                      bool
}

func (s *StepCreateVM) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)
	tempDir := state.Get("temp_dir").(string)

	ui.Say(fmt.Sprintf("Creating virtual machine: %s...", s.VMName))

	// Check if VM already exists
	exists, err := driver.VMExists(s.VMName)
	if err != nil {
		state.Put("error", fmt.Errorf("error checking if VM exists: %s", err))
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if exists {
		err = fmt.Errorf("virtual machine '%s' already exists", s.VMName)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	// Create the VHD path
	vhdPath := filepath.Join(tempDir, fmt.Sprintf("%s.vhdx", s.VMName))

	// Create the VHD first
	diskSizeBytes := int64(s.DiskSize) * 1024 * 1024
	blockSizeBytes := int64(s.DiskBlockSize) * 1024 * 1024
	ui.Message(fmt.Sprintf("Creating virtual hard disk: %s (%d MB)", vhdPath, s.DiskSize))
	err = driver.CreateVirtualHardDisk(vhdPath, diskSizeBytes, blockSizeBytes)
	if err != nil {
		state.Put("error", fmt.Errorf("error creating VHD: %s", err))
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	// Create the VM
	err = driver.CreateVirtualMachine(s.VMName, s.Generation, s.MemorySize, s.SwitchName, vhdPath)
	if err != nil {
		state.Put("error", fmt.Errorf("error creating VM: %s", err))
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	s.vmCreated = true

	// Set processor count
	if s.ProcessorCount > 1 {
		ui.Message(fmt.Sprintf("Setting processor count to %d...", s.ProcessorCount))
		err = driver.SetProcessorCount(s.VMName, s.ProcessorCount)
		if err != nil {
			state.Put("error", fmt.Errorf("error setting processor count: %s", err))
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
	}

	// Set dynamic memory
	if s.EnableDynamicMemory {
		ui.Message("Enabling dynamic memory...")
		err = driver.SetDynamicMemory(s.VMName, true)
		if err != nil {
			state.Put("error", fmt.Errorf("error enabling dynamic memory: %s", err))
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
	}

	// Set secure boot (Gen 2 only)
	if s.Generation == 2 {
		if s.EnableSecureBoot {
			ui.Message("Enabling secure boot...")
		} else {
			ui.Message("Disabling secure boot...")
		}
		err = driver.SetSecureBoot(s.VMName, s.EnableSecureBoot, s.SecureBootTemplate)
		if err != nil {
			state.Put("error", fmt.Errorf("error configuring secure boot: %s", err))
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
	}

	// Set TPM (Gen 2 only)
	if s.EnableTPM && s.Generation == 2 {
		ui.Message("Enabling TPM...")
		err = driver.SetTPM(s.VMName, true)
		if err != nil {
			state.Put("error", fmt.Errorf("error enabling TPM: %s", err))
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
	}

	// Set nested virtualization
	if s.EnableVirtualizationExtensions {
		ui.Message("Enabling nested virtualization...")
		err = driver.SetVirtualizationExtensions(s.VMName, true)
		if err != nil {
			state.Put("error", fmt.Errorf("error enabling virtualization extensions: %s", err))
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
	}

	// Set MAC address spoofing
	if s.EnableMACAddressSpoofing {
		ui.Message("Enabling MAC address spoofing...")
		err = driver.SetMACAddressSpoofing(s.VMName, true)
		if err != nil {
			state.Put("error", fmt.Errorf("error enabling MAC address spoofing: %s", err))
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
	}

	state.Put("vm_name", s.VMName)
	state.Put("vhd_path", vhdPath)

	ui.Message(fmt.Sprintf("Virtual machine '%s' created successfully.", s.VMName))
	return multistep.ActionContinue
}

func (s *StepCreateVM) Cleanup(state multistep.StateBag) {
	if !s.vmCreated {
		return
	}

	driver := state.Get("driver").(Driver)
	ui := state.Get("ui").(packer.Ui)

	ui.Say(fmt.Sprintf("Cleaning up virtual machine: %s...", s.VMName))

	// Stop the VM if running
	running, _ := driver.IsRunning(s.VMName)
	if running {
		ui.Message("Stopping virtual machine...")
		_ = driver.StopVirtualMachine(s.VMName)
	}

	// Delete the VM
	ui.Message("Deleting virtual machine...")
	err := driver.DeleteVirtualMachine(s.VMName)
	if err != nil {
		ui.Error(fmt.Sprintf("Error deleting VM: %s", err))
	}
}
