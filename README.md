# Packer Plugin Hyper-V

A [Packer](https://www.packer.io) community plugin for building virtual machine images using Microsoft Hyper-V.

## Overview

This plugin provides a builder that creates Hyper-V virtual machine images from ISO files. It uses PowerShell to interact with the Hyper-V API, supporting both Generation 1 and Generation 2 VMs.

## Supported Operating Systems

The plugin works at the Hyper-V VM level — **any OS that can be installed from an ISO** is supported. This includes:

| OS Family | Distributions |
|---|---|
| **Red Hat** | RHEL 7/8/9, CentOS Stream 8/9, Fedora |
| **Oracle** | Oracle Linux 7/8/9 |
| **Debian** | Ubuntu 20.04/22.04/24.04, Debian 11/12 |
| **SUSE** | SLES 15, openSUSE Leap/Tumbleweed |
| **Arch** | Arch Linux, Manjaro |
| **Other Linux** | Alpine, Rocky Linux, AlmaLinux, Amazon Linux |
| **Windows** | Windows Server 2016/2019/2022/2025, Windows 10/11 |
| **BSD** | FreeBSD, OpenBSD |

> **Note:** RHEL-family distros use **Kickstart** files for automated installs. Debian-family distros use **preseed/cloud-init**. Sample Kickstart configs are provided in `example/http/`.

## Requirements

- **Windows 10/11 Pro, Enterprise, or Education** (or Windows Server 2016+)
- **Hyper-V** enabled (`Enable-WindowsOptionalFeature -Online -FeatureName Microsoft-Hyper-V -All`)
- **Packer** >= 1.7.0
- **Go** >= 1.21 (for building from source)
- **PowerShell** with the Hyper-V module
- **Administrator privileges** (required for Hyper-V operations)

## Installation

### Using Packer init (recommended)

Add the following to your Packer template:

```hcl
packer {
  required_plugins {
    hyperv = {
      version = ">= 0.1.0"
      source  = "github.com/Ramnimse929292/hyperv"
    }
  }
}
```

Then run:

```bash
packer init .
```

### Building from Source

```powershell
git clone https://github.com/Ramnimse929292/packer-plugin-hyperv.git
cd packer-plugin-hyperv
go build -o packer-plugin-hyperv.exe
packer plugins install --path packer-plugin-hyperv.exe github.com/Ramnimse929292/hyperv
```

## Builders

### `hyperv-iso`

Creates a Hyper-V VM from an ISO file, runs provisioners, and exports the result.

#### Required Parameters

| Parameter      | Type   | Description                        |
|----------------|--------|------------------------------------|
| `iso_url`      | string | URL or path to the installation ISO |
| `iso_checksum` | string | Checksum of the ISO file            |
| `ssh_username` | string | SSH username for communicator       |

#### VM Configuration

| Parameter                          | Type   | Default          | Description                              |
|------------------------------------|--------|------------------|------------------------------------------|
| `vm_name`                          | string | `packer-<name>`  | Name of the virtual machine              |
| `generation`                       | int    | `1`              | VM generation (1 or 2)                   |
| `cpus`                             | int    | `1`              | Number of virtual processors             |
| `memory`                           | int    | `1024`           | Memory in MB                             |
| `enable_dynamic_memory`            | bool   | `false`          | Enable dynamic memory                    |
| `enable_secure_boot`               | bool   | `false`          | Enable secure boot (Gen 2 only)          |
| `secure_boot_template`             | string | `""`             | Secure boot template name                |
| `enable_tpm`                       | bool   | `false`          | Enable TPM (Gen 2 only)                  |
| `enable_virtualization_extensions` | bool   | `false`          | Enable nested virtualization             |
| `enable_mac_address_spoofing`      | bool   | `false`          | Enable MAC address spoofing              |

#### Disk Configuration

| Parameter              | Type  | Default | Description                    |
|------------------------|-------|---------|--------------------------------|
| `disk_size`            | int   | `40960` | Primary disk size in MB        |
| `disk_block_size`      | int   | `32`    | VHD block size in MB           |
| `disk_additional_size`  | []int | `[]`    | Additional disk sizes in MB    |

#### Network Configuration

| Parameter     | Type   | Default          | Description              |
|---------------|--------|------------------|--------------------------|
| `switch_name` | string | `Default Switch` | Hyper-V virtual switch   |
| `vlan_id`     | string | `""`             | VLAN ID                  |
| `mac_address` | string | `""`             | Static MAC address       |

#### Boot & Shutdown

| Parameter          | Type     | Default | Description                          |
|--------------------|----------|---------|--------------------------------------|
| `boot_wait`        | duration | `10s`   | Wait time before boot commands       |
| `shutdown_command`  | string   | `""`    | Command to gracefully shut down      |
| `shutdown_timeout`  | duration | `5m`    | Timeout for graceful shutdown        |
| `floppy_files`     | []string | `[]`    | Files to include on floppy (Gen 1)   |

#### Output

| Parameter          | Type   | Default          | Description                |
|--------------------|--------|------------------|----------------------------|
| `output_directory` | string | `output-<name>`  | Directory for exported VM  |
| `headless`         | bool   | `false`          | Run without GUI            |
| `skip_compaction`  | bool   | `false`          | Skip VHD compaction        |
| `skip_export`      | bool   | `false`          | Skip VM export             |

## Examples

### Ubuntu Server (Gen 2, SSH)

```hcl
source "hyperv-iso" "ubuntu" {
  iso_url      = "https://releases.ubuntu.com/22.04/ubuntu-22.04.3-live-server-amd64.iso"
  iso_checksum = "sha256:a4acfda10b18da50e2ec50ccaf860d7f20b389df8765611142305c0e911d16fd"

  vm_name    = "ubuntu-22.04"
  generation = 2
  cpus       = 2
  memory     = 4096
  disk_size  = 51200

  switch_name        = "Default Switch"
  enable_secure_boot = false

  ssh_username = "ubuntu"
  ssh_password = "ubuntu"
  ssh_timeout  = "30m"

  shutdown_command = "echo 'ubuntu' | sudo -S shutdown -P now"
}

build {
  sources = ["source.hyperv-iso.ubuntu"]

  provisioner "shell" {
    inline = ["sudo apt-get update && sudo apt-get upgrade -y"]
  }
}
```

### Windows Server (Gen 2, WinRM)

```hcl
source "hyperv-iso" "windows" {
  iso_url      = "path/to/windows-server-2022.iso"
  iso_checksum = "sha256:YOUR_CHECKSUM_HERE"

  vm_name    = "windows-server-2022"
  generation = 2
  cpus       = 4
  memory     = 8192
  disk_size  = 102400

  enable_secure_boot = true
  enable_tpm         = true

  communicator   = "winrm"
  winrm_username = "Administrator"
  winrm_password = "YourPassword123!"
  winrm_timeout  = "60m"

  shutdown_command = "shutdown /s /t 10 /f"
}

build {
  sources = ["source.hyperv-iso.windows"]
}
```

## Build Workflow

The plugin follows this multistep workflow:

1. **Create temp directory** - Working directory for build artifacts
2. **Download ISO** - Download and verify the installation ISO
3. **Verify switch** - Ensure the Hyper-V virtual switch exists
4. **Create VM** - Create the VM with VHD, configure CPU/memory/features
5. **Mount DVD** - Attach the ISO to the VM's DVD drive
6. **Mount floppy** - Attach floppy image if configured (Gen 1)
7. **Start VM** - Power on the virtual machine
8. **Wait for boot** - Wait for the VM to boot and obtain an IP
9. **Connect communicator** - Establish SSH or WinRM connection
10. **Run provisioners** - Execute configured provisioners
11. **Shutdown** - Gracefully shut down or force power off
12. **Export VM** - Export the VM to the output directory

## Development

```powershell
# Build
go build -o packer-plugin-hyperv.exe

# Run unit tests
go test ./...

# Run acceptance tests (requires Hyper-V)
$env:PACKER_ACC=1; go test -v ./... -timeout=120m

# Install locally for development
packer plugins install --path packer-plugin-hyperv.exe github.com/Ramnimse929292/hyperv

# Lint
golangci-lint run ./...
```

## Project Structure

```
packer-plugin-hyperv/
├── main.go                              # Plugin entry point
├── version/
│   └── version.go                       # Version information
├── builder/hyperv/
│   ├── iso/
│   │   ├── builder.go                   # ISO builder implementation
│   │   ├── builder_test.go              # Builder tests
│   │   ├── config.go                    # Configuration struct & validation
│   │   └── config.hcl2spec.go           # HCL2 spec (auto-generated)
│   └── common/
│       ├── driver.go                    # Hyper-V PowerShell driver
│       ├── driver_test.go               # Mock driver for testing
│       ├── artifact.go                  # Build artifact
│       ├── comm.go                      # Communicator helper
│       ├── step_create_tempdir.go       # Step: create temp directory
│       ├── step_create_switch.go        # Step: verify virtual switch
│       ├── step_create_vm.go            # Step: create VM
│       ├── step_create_vm_test.go       # Step tests
│       ├── step_mount_dvd.go            # Step: mount ISO
│       ├── step_mount_floppy.go         # Step: mount floppy
│       ├── step_start_vm.go             # Step: start VM
│       ├── step_wait_for_boot.go        # Step: wait for IP
│       ├── step_shutdown.go             # Step: shutdown VM
│       └── step_export_vm.go            # Step: export VM
├── example/
│   ├── ubuntu.pkr.hcl                   # Ubuntu example
│   └── windows.pkr.hcl                  # Windows example
├── .github/workflows/
│   ├── test.yml                         # CI: test & lint
│   └── release.yml                      # CI: release
├── .goreleaser.yml                      # GoReleaser config
├── Makefile                             # Build targets
└── README.md                            # This file
```

## License

MPL-2.0
