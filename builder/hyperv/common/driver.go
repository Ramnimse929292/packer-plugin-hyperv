package common

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

// Driver is the interface that talks to Hyper-V to perform operations.
type Driver interface {
	// VM Management
	CreateVirtualMachine(vmName string, generation int, memoryMB int, switchName string, vhdPath string) error
	DeleteVirtualMachine(vmName string) error
	StartVirtualMachine(vmName string) error
	StopVirtualMachine(vmName string) error
	GetVirtualMachineState(vmName string) (string, error)

	// VM Configuration
	SetProcessorCount(vmName string, count int) error
	SetDynamicMemory(vmName string, enable bool) error
	SetSecureBoot(vmName string, enable bool, template string) error
	SetTPM(vmName string, enable bool) error
	SetVirtualizationExtensions(vmName string, enable bool) error
	SetMACAddressSpoofing(vmName string, enable bool) error

	// Disk Management
	CreateVirtualHardDisk(path string, sizeBytes int64, blockSizeBytes int64) error
	AddVirtualHardDisk(vmName string, vhdPath string) error
	CompactVirtualHardDisk(path string) error

	// DVD/ISO Management
	MountDVDDrive(vmName string, isoPath string) error
	UnmountDVDDrive(vmName string) error

	// Floppy Management
	MountFloppyDrive(vmName string, floppyPath string) error
	UnmountFloppyDrive(vmName string) error

	// Network Management
	CreateExternalSwitch(switchName string, adapterName string) error
	GetSwitchByName(switchName string) (bool, error)
	GetVMIPAddress(vmName string) (string, error)

	// Export
	ExportVirtualMachine(vmName string, exportPath string) error

	// Checkpoints
	CreateCheckpoint(vmName string, checkpointName string) error
	RestoreCheckpoint(vmName string, checkpointName string) error
	DeleteCheckpoint(vmName string, checkpointName string) error

	// Utility
	IsRunning(vmName string) (bool, error)
	VMExists(vmName string) (bool, error)
	GetHostAdapterIPAddressForSwitch(switchName string) (string, error)
}

// HypervPSDriver is a Hyper-V driver that uses PowerShell to interact with Hyper-V.
type HypervPSDriver struct{}

// NewHypervPSDriver creates a new HypervPSDriver.
func NewHypervPSDriver() (*HypervPSDriver, error) {
	// Verify PowerShell is available
	_, err := exec.LookPath("powershell.exe")
	if err != nil {
		return nil, fmt.Errorf("powershell.exe not found in PATH: %s", err)
	}

	// Verify Hyper-V module is available
	checkCmd := "Get-Module -ListAvailable -Name Hyper-V"
	output, err := runPowerShellCommand(checkCmd)
	if err != nil {
		return nil, fmt.Errorf("Hyper-V PowerShell module not available: %s", err)
	}
	if strings.TrimSpace(output) == "" {
		return nil, fmt.Errorf("Hyper-V PowerShell module is not installed. Please enable the Hyper-V feature")
	}

	return &HypervPSDriver{}, nil
}

const (
	defaultRetryCount    = 3
	defaultRetryInterval = 2 * time.Second
	psCommandTimeout     = 5 * time.Minute
)

func runPowerShellCommand(command string) (string, error) {
	log.Printf("[DEBUG] PowerShell: %s", command)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[DEBUG] PowerShell error: %s | Output: %s", err, strings.TrimSpace(string(output)))
	}
	return string(output), err
}

func runPowerShellCommandExpectSuccess(command string) error {
	output, err := runPowerShellCommand(command)
	if err != nil {
		return fmt.Errorf("PowerShell command failed: %s\nOutput: %s", err, strings.TrimSpace(output))
	}
	return nil
}

// runPowerShellWithRetry retries a PowerShell command on transient failures.
func runPowerShellWithRetry(command string, retries int) error {
	var lastErr error
	for i := 0; i <= retries; i++ {
		if i > 0 {
			log.Printf("[WARN] Retrying PowerShell command (attempt %d/%d)...", i+1, retries+1)
			time.Sleep(defaultRetryInterval)
		}
		lastErr = runPowerShellCommandExpectSuccess(command)
		if lastErr == nil {
			return nil
		}
	}
	return fmt.Errorf("command failed after %d attempts: %s", retries+1, lastErr)
}

// CreateVirtualMachine creates a new Hyper-V VM.
func (d *HypervPSDriver) CreateVirtualMachine(vmName string, generation int, memoryMB int, switchName string, vhdPath string) error {
	memoryBytes := int64(memoryMB) * 1024 * 1024
	cmd := fmt.Sprintf(
		`New-VM -Name "%s" -Generation %d -MemoryStartupBytes %d -SwitchName "%s" -NewVHDPath "%s" -NewVHDSizeBytes 0`,
		vmName, generation, memoryBytes, switchName, vhdPath,
	)
	return runPowerShellCommandExpectSuccess(cmd)
}

// DeleteVirtualMachine removes a VM.
func (d *HypervPSDriver) DeleteVirtualMachine(vmName string) error {
	cmd := fmt.Sprintf(`Remove-VM -Name "%s" -Force`, vmName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// StartVirtualMachine starts a VM.
func (d *HypervPSDriver) StartVirtualMachine(vmName string) error {
	cmd := fmt.Sprintf(`Start-VM -Name "%s"`, vmName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// StopVirtualMachine stops a VM.
func (d *HypervPSDriver) StopVirtualMachine(vmName string) error {
	cmd := fmt.Sprintf(`Stop-VM -Name "%s" -Force -TurnOff`, vmName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// GetVirtualMachineState returns the current state of a VM.
func (d *HypervPSDriver) GetVirtualMachineState(vmName string) (string, error) {
	cmd := fmt.Sprintf(`(Get-VM -Name "%s").State`, vmName)
	output, err := runPowerShellCommand(cmd)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

// SetProcessorCount sets the number of virtual processors.
func (d *HypervPSDriver) SetProcessorCount(vmName string, count int) error {
	cmd := fmt.Sprintf(`Set-VMProcessor -VMName "%s" -Count %d`, vmName, count)
	return runPowerShellCommandExpectSuccess(cmd)
}

// SetDynamicMemory enables or disables dynamic memory.
func (d *HypervPSDriver) SetDynamicMemory(vmName string, enable bool) error {
	cmd := fmt.Sprintf(`Set-VMMemory -VMName "%s" -DynamicMemoryEnabled $%t`, vmName, enable)
	return runPowerShellCommandExpectSuccess(cmd)
}

// SetSecureBoot enables or disables secure boot (Gen 2 only).
func (d *HypervPSDriver) SetSecureBoot(vmName string, enable bool, template string) error {
	if enable {
		if template != "" {
			cmd := fmt.Sprintf(`Set-VMFirmware -VMName "%s" -EnableSecureBoot On -SecureBootTemplate "%s"`, vmName, template)
			return runPowerShellCommandExpectSuccess(cmd)
		}
		cmd := fmt.Sprintf(`Set-VMFirmware -VMName "%s" -EnableSecureBoot On`, vmName)
		return runPowerShellCommandExpectSuccess(cmd)
	}
	cmd := fmt.Sprintf(`Set-VMFirmware -VMName "%s" -EnableSecureBoot Off`, vmName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// SetTPM enables or disables TPM.
func (d *HypervPSDriver) SetTPM(vmName string, enable bool) error {
	if enable {
		cmd := fmt.Sprintf(`Set-VMKeyProtector -VMName "%s" -NewLocalKeyProtector; Enable-VMTPM -VMName "%s"`, vmName, vmName)
		return runPowerShellCommandExpectSuccess(cmd)
	}
	return nil
}

// SetVirtualizationExtensions enables or disables nested virtualization.
func (d *HypervPSDriver) SetVirtualizationExtensions(vmName string, enable bool) error {
	cmd := fmt.Sprintf(`Set-VMProcessor -VMName "%s" -ExposeVirtualizationExtensions $%t`, vmName, enable)
	return runPowerShellCommandExpectSuccess(cmd)
}

// SetMACAddressSpoofing enables or disables MAC address spoofing.
func (d *HypervPSDriver) SetMACAddressSpoofing(vmName string, enable bool) error {
	onOff := "Off"
	if enable {
		onOff = "On"
	}
	cmd := fmt.Sprintf(`Get-VMNetworkAdapter -VMName "%s" | Set-VMNetworkAdapter -MacAddressSpoofing %s`, vmName, onOff)
	return runPowerShellCommandExpectSuccess(cmd)
}

// CreateVirtualHardDisk creates a new VHDX file.
func (d *HypervPSDriver) CreateVirtualHardDisk(path string, sizeBytes int64, blockSizeBytes int64) error {
	cmd := fmt.Sprintf(`New-VHD -Path "%s" -SizeBytes %d -BlockSizeBytes %d -Dynamic`, path, sizeBytes, blockSizeBytes)
	return runPowerShellCommandExpectSuccess(cmd)
}

// AddVirtualHardDisk attaches a VHD to a VM.
func (d *HypervPSDriver) AddVirtualHardDisk(vmName string, vhdPath string) error {
	cmd := fmt.Sprintf(`Add-VMHardDiskDrive -VMName "%s" -Path "%s"`, vmName, vhdPath)
	return runPowerShellCommandExpectSuccess(cmd)
}

// CompactVirtualHardDisk compacts a VHD.
func (d *HypervPSDriver) CompactVirtualHardDisk(path string) error {
	cmd := fmt.Sprintf(`Optimize-VHD -Path "%s" -Mode Full`, path)
	return runPowerShellCommandExpectSuccess(cmd)
}

// MountDVDDrive mounts an ISO to a VM's DVD drive.
func (d *HypervPSDriver) MountDVDDrive(vmName string, isoPath string) error {
	cmd := fmt.Sprintf(`Add-VMDvdDrive -VMName "%s" -Path "%s"`, vmName, isoPath)
	return runPowerShellCommandExpectSuccess(cmd)
}

// UnmountDVDDrive removes the DVD drive from a VM.
func (d *HypervPSDriver) UnmountDVDDrive(vmName string) error {
	cmd := fmt.Sprintf(`Get-VMDvdDrive -VMName "%s" | Remove-VMDvdDrive`, vmName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// MountFloppyDrive mounts a floppy image to a VM.
func (d *HypervPSDriver) MountFloppyDrive(vmName string, floppyPath string) error {
	cmd := fmt.Sprintf(`Set-VMFloppyDiskDrive -VMName "%s" -Path "%s"`, vmName, floppyPath)
	return runPowerShellCommandExpectSuccess(cmd)
}

// UnmountFloppyDrive removes the floppy from a VM.
func (d *HypervPSDriver) UnmountFloppyDrive(vmName string) error {
	cmd := fmt.Sprintf(`Set-VMFloppyDiskDrive -VMName "%s" -Path $null`, vmName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// CreateExternalSwitch creates an external virtual switch.
func (d *HypervPSDriver) CreateExternalSwitch(switchName string, adapterName string) error {
	cmd := fmt.Sprintf(
		`New-VMSwitch -Name "%s" -NetAdapterName "%s" -AllowManagementOS $true`,
		switchName, adapterName,
	)
	return runPowerShellCommandExpectSuccess(cmd)
}

// GetSwitchByName checks if a virtual switch exists.
func (d *HypervPSDriver) GetSwitchByName(switchName string) (bool, error) {
	cmd := fmt.Sprintf(`(Get-VMSwitch -Name "%s" -ErrorAction SilentlyContinue) -ne $null`, switchName)
	output, err := runPowerShellCommand(cmd)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(strings.ToLower(output)) == "true", nil
}

// GetVMIPAddress returns the IP address of a VM.
func (d *HypervPSDriver) GetVMIPAddress(vmName string) (string, error) {
	cmd := fmt.Sprintf(
		`(Get-VMNetworkAdapter -VMName "%s").IPAddresses | Where-Object { $_ -match '^\d+\.\d+\.\d+\.\d+$' } | Select-Object -First 1`,
		vmName,
	)
	output, err := runPowerShellCommand(cmd)
	if err != nil {
		return "", err
	}
	ip := strings.TrimSpace(output)
	if ip == "" {
		return "", fmt.Errorf("no IPv4 address found for VM %s", vmName)
	}
	return ip, nil
}

// ExportVirtualMachine exports a VM to a directory.
func (d *HypervPSDriver) ExportVirtualMachine(vmName string, exportPath string) error {
	cmd := fmt.Sprintf(`Export-VM -Name "%s" -Path "%s"`, vmName, exportPath)
	return runPowerShellCommandExpectSuccess(cmd)
}

// CreateCheckpoint creates a VM checkpoint.
func (d *HypervPSDriver) CreateCheckpoint(vmName string, checkpointName string) error {
	cmd := fmt.Sprintf(`Checkpoint-VM -Name "%s" -SnapshotName "%s"`, vmName, checkpointName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// RestoreCheckpoint restores a VM checkpoint.
func (d *HypervPSDriver) RestoreCheckpoint(vmName string, checkpointName string) error {
	cmd := fmt.Sprintf(`Restore-VMCheckpoint -VMName "%s" -Name "%s" -Confirm:$false`, vmName, checkpointName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// DeleteCheckpoint deletes a VM checkpoint.
func (d *HypervPSDriver) DeleteCheckpoint(vmName string, checkpointName string) error {
	cmd := fmt.Sprintf(`Remove-VMCheckpoint -VMName "%s" -Name "%s" -Confirm:$false`, vmName, checkpointName)
	return runPowerShellCommandExpectSuccess(cmd)
}

// IsRunning checks if a VM is currently running.
func (d *HypervPSDriver) IsRunning(vmName string) (bool, error) {
	state, err := d.GetVirtualMachineState(vmName)
	if err != nil {
		return false, err
	}
	return state == "Running", nil
}

// VMExists checks if a VM exists.
func (d *HypervPSDriver) VMExists(vmName string) (bool, error) {
	cmd := fmt.Sprintf(`(Get-VM -Name "%s" -ErrorAction SilentlyContinue) -ne $null`, vmName)
	output, err := runPowerShellCommand(cmd)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(strings.ToLower(output)) == "true", nil
}

// GetHostAdapterIPAddressForSwitch returns the host IP for a given switch.
func (d *HypervPSDriver) GetHostAdapterIPAddressForSwitch(switchName string) (string, error) {
	cmd := fmt.Sprintf(
		`$switch = Get-VMSwitch -Name "%s"; `+
			`$adapter = Get-NetAdapter | Where-Object { $_.InterfaceDescription -eq $switch.NetAdapterInterfaceDescription }; `+
			`(Get-NetIPAddress -InterfaceIndex $adapter.ifIndex -AddressFamily IPv4).IPAddress`,
		switchName,
	)
	output, err := runPowerShellCommand(cmd)
	if err != nil {
		return "", err
	}
	ip := strings.TrimSpace(output)
	if ip == "" {
		return "", fmt.Errorf("no IP address found for switch %s", switchName)
	}
	return ip, nil
}
