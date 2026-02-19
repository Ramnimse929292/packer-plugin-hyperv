Type: `builder`
Artifact BuilderId: `community.hyperv.iso`

# Hyper-V ISO Builder

The `hyperv-iso` builder creates a Hyper-V virtual machine from an ISO file, runs configured provisioners, and exports the VM.

It supports both Generation 1 and Generation 2 VMs, SSH and WinRM communicators, and works with any OS that can be installed from an ISO (Ubuntu, RHEL, Oracle Linux, Windows Server, etc.).

## Basic Example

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
}
```

## Required Parameters

- `iso_url` (string) — URL or path to the installation ISO.
- `iso_checksum` (string) — Checksum of the ISO file.
- `ssh_username` (string) — SSH username for the communicator.

## Optional Parameters

### VM Configuration

- `vm_name` (string) — Name of the virtual machine. Default: `packer-<build_name>`.
- `generation` (int) — VM generation, 1 or 2. Default: `1`.
- `cpus` (int) — Number of virtual processors. Default: `1`.
- `memory` (int) — Memory in MB. Default: `1024`.
- `enable_dynamic_memory` (bool) — Enable dynamic memory. Default: `false`.
- `enable_secure_boot` (bool) — Enable secure boot (Gen 2 only). Default: `false`.
- `secure_boot_template` (string) — Secure boot template name.
- `enable_tpm` (bool) — Enable TPM (Gen 2 only). Default: `false`.
- `enable_virtualization_extensions` (bool) — Enable nested virtualization. Default: `false`.
- `enable_mac_address_spoofing` (bool) — Enable MAC address spoofing. Default: `false`.

### Disk Configuration

- `disk_size` (int) — Primary disk size in MB. Default: `40960`.
- `disk_block_size` (int) — VHD block size in MB. Default: `32`.
- `disk_additional_size` ([]int) — Additional disk sizes in MB.

### Network Configuration

- `switch_name` (string) — Hyper-V virtual switch name. Default: `Default Switch`.
- `vlan_id` (string) — VLAN ID.
- `mac_address` (string) — Static MAC address.

### Boot & Shutdown

- `boot_wait` (duration) — Wait time before boot commands. Default: `10s`.
- `boot_command` ([]string) — Boot commands to type during install.
- `shutdown_command` (string) — Command to gracefully shut down.
- `shutdown_timeout` (duration) — Timeout for graceful shutdown. Default: `5m`.
- `floppy_files` ([]string) — Files to include on floppy (Gen 1).

### HTTP Server

- `http_directory` (string) — Directory to serve via HTTP for kickstart/preseed files.
- `http_port_min` (int) — Minimum HTTP server port. Default: `8000`.
- `http_port_max` (int) — Maximum HTTP server port. Default: `9000`.

### Output

- `output_directory` (string) — Directory for exported VM. Default: `output-<build_name>`.
- `headless` (bool) — Run without GUI. Default: `false`.
- `skip_compaction` (bool) — Skip VHD compaction. Default: `false`.
- `skip_export` (bool) — Skip VM export. Default: `false`.

### Communicator

- `communicator` (string) — `ssh` or `winrm`. Default: `ssh`.
- `ssh_username` (string) — SSH username.
- `ssh_password` (string) — SSH password.
- `ssh_timeout` (duration) — SSH connection timeout.
- `winrm_username` (string) — WinRM username.
- `winrm_password` (string) — WinRM password.
- `winrm_timeout` (duration) — WinRM connection timeout.
