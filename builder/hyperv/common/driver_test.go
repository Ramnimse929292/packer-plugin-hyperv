package common

import (
	"fmt"
	"strings"
)

// MockDriver is a mock implementation of the Driver interface for testing.
type MockDriver struct {
	CreatedVMs      map[string]bool
	RunningVMs      map[string]bool
	Switches        map[string]bool
	DVDMounted      map[string]string
	FloppyMounted   map[string]string
	ExportedVMs     map[string]string
	VMIPAddresses   map[string]string
	ProcessorCounts map[string]int
	Errors          map[string]error
}

func NewMockDriver() *MockDriver {
	return &MockDriver{
		CreatedVMs:      make(map[string]bool),
		RunningVMs:      make(map[string]bool),
		Switches:        map[string]bool{"Default Switch": true},
		DVDMounted:      make(map[string]string),
		FloppyMounted:   make(map[string]string),
		ExportedVMs:     make(map[string]string),
		VMIPAddresses:   make(map[string]string),
		ProcessorCounts: make(map[string]int),
		Errors:          make(map[string]error),
	}
}

func (d *MockDriver) getError(method string) error {
	if err, ok := d.Errors[method]; ok {
		return err
	}
	return nil
}

func (d *MockDriver) CreateVirtualMachine(vmName string, generation int, memoryMB int, switchName string, vhdPath string) error {
	if err := d.getError("CreateVirtualMachine"); err != nil {
		return err
	}
	d.CreatedVMs[vmName] = true
	return nil
}

func (d *MockDriver) DeleteVirtualMachine(vmName string) error {
	if err := d.getError("DeleteVirtualMachine"); err != nil {
		return err
	}
	delete(d.CreatedVMs, vmName)
	delete(d.RunningVMs, vmName)
	return nil
}

func (d *MockDriver) StartVirtualMachine(vmName string) error {
	if err := d.getError("StartVirtualMachine"); err != nil {
		return err
	}
	d.RunningVMs[vmName] = true
	return nil
}

func (d *MockDriver) StopVirtualMachine(vmName string) error {
	if err := d.getError("StopVirtualMachine"); err != nil {
		return err
	}
	delete(d.RunningVMs, vmName)
	return nil
}

func (d *MockDriver) GetVirtualMachineState(vmName string) (string, error) {
	if err := d.getError("GetVirtualMachineState"); err != nil {
		return "", err
	}
	if d.RunningVMs[vmName] {
		return "Running", nil
	}
	if d.CreatedVMs[vmName] {
		return "Off", nil
	}
	return "", fmt.Errorf("VM %s not found", vmName)
}

func (d *MockDriver) SetProcessorCount(vmName string, count int) error {
	if err := d.getError("SetProcessorCount"); err != nil {
		return err
	}
	d.ProcessorCounts[vmName] = count
	return nil
}

func (d *MockDriver) SetDynamicMemory(vmName string, enable bool) error {
	return d.getError("SetDynamicMemory")
}

func (d *MockDriver) SetSecureBoot(vmName string, enable bool, template string) error {
	return d.getError("SetSecureBoot")
}

func (d *MockDriver) SetTPM(vmName string, enable bool) error {
	return d.getError("SetTPM")
}

func (d *MockDriver) SetVirtualizationExtensions(vmName string, enable bool) error {
	return d.getError("SetVirtualizationExtensions")
}

func (d *MockDriver) SetMACAddressSpoofing(vmName string, enable bool) error {
	return d.getError("SetMACAddressSpoofing")
}

func (d *MockDriver) CreateVirtualHardDisk(path string, sizeBytes int64, blockSizeBytes int64) error {
	return d.getError("CreateVirtualHardDisk")
}

func (d *MockDriver) AddVirtualHardDisk(vmName string, vhdPath string) error {
	return d.getError("AddVirtualHardDisk")
}

func (d *MockDriver) CompactVirtualHardDisk(path string) error {
	return d.getError("CompactVirtualHardDisk")
}

func (d *MockDriver) MountDVDDrive(vmName string, isoPath string) error {
	if err := d.getError("MountDVDDrive"); err != nil {
		return err
	}
	d.DVDMounted[vmName] = isoPath
	return nil
}

func (d *MockDriver) UnmountDVDDrive(vmName string) error {
	if err := d.getError("UnmountDVDDrive"); err != nil {
		return err
	}
	delete(d.DVDMounted, vmName)
	return nil
}

func (d *MockDriver) MountFloppyDrive(vmName string, floppyPath string) error {
	if err := d.getError("MountFloppyDrive"); err != nil {
		return err
	}
	d.FloppyMounted[vmName] = floppyPath
	return nil
}

func (d *MockDriver) UnmountFloppyDrive(vmName string) error {
	if err := d.getError("UnmountFloppyDrive"); err != nil {
		return err
	}
	delete(d.FloppyMounted, vmName)
	return nil
}

func (d *MockDriver) CreateExternalSwitch(switchName string, adapterName string) error {
	if err := d.getError("CreateExternalSwitch"); err != nil {
		return err
	}
	d.Switches[switchName] = true
	return nil
}

func (d *MockDriver) GetSwitchByName(switchName string) (bool, error) {
	if err := d.getError("GetSwitchByName"); err != nil {
		return false, err
	}
	return d.Switches[switchName], nil
}

func (d *MockDriver) GetVMIPAddress(vmName string) (string, error) {
	if err := d.getError("GetVMIPAddress"); err != nil {
		return "", err
	}
	ip, ok := d.VMIPAddresses[vmName]
	if !ok {
		return "", fmt.Errorf("no IP address for VM %s", vmName)
	}
	return ip, nil
}

func (d *MockDriver) ExportVirtualMachine(vmName string, exportPath string) error {
	if err := d.getError("ExportVirtualMachine"); err != nil {
		return err
	}
	d.ExportedVMs[vmName] = exportPath
	return nil
}

func (d *MockDriver) CreateCheckpoint(vmName string, checkpointName string) error {
	return d.getError("CreateCheckpoint")
}

func (d *MockDriver) RestoreCheckpoint(vmName string, checkpointName string) error {
	return d.getError("RestoreCheckpoint")
}

func (d *MockDriver) DeleteCheckpoint(vmName string, checkpointName string) error {
	return d.getError("DeleteCheckpoint")
}

func (d *MockDriver) IsRunning(vmName string) (bool, error) {
	if err := d.getError("IsRunning"); err != nil {
		return false, err
	}
	return d.RunningVMs[vmName], nil
}

func (d *MockDriver) VMExists(vmName string) (bool, error) {
	if err := d.getError("VMExists"); err != nil {
		return false, err
	}
	return d.CreatedVMs[vmName], nil
}

func (d *MockDriver) GetHostAdapterIPAddressForSwitch(switchName string) (string, error) {
	if err := d.getError("GetHostAdapterIPAddressForSwitch"); err != nil {
		return "", err
	}
	_ = strings.TrimSpace(switchName)
	return "192.168.1.1", nil
}
