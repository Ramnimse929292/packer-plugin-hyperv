// ============================================================
// Central Variables File
// All shared configuration values are defined here.
// Override them via CLI: packer build -var "vm_cpus=4" .
// Or via a .pkrvars.hcl file: packer build -var-file="prod.pkrvars.hcl" .
// ============================================================

// --- Plugin Settings ---
variable "plugin_org" {
  type        = string
  default     = "Ramnimse929292"
  description = "GitHub org/user for the plugin source"
}

variable "plugin_version" {
  type        = string
  default     = ">= 0.1.0"
  description = "Minimum plugin version constraint"
}

// --- VM Defaults ---
variable "vm_cpus" {
  type        = number
  default     = 2
  description = "Number of virtual CPUs"
}

variable "vm_memory" {
  type        = number
  default     = 4096
  description = "Memory in MB"
}

variable "vm_disk_size" {
  type        = number
  default     = 51200
  description = "Disk size in MB"
}

variable "vm_generation" {
  type        = number
  default     = 2
  description = "Hyper-V VM generation (1 or 2)"
}

variable "vm_switch_name" {
  type        = string
  default     = "Default Switch"
  description = "Hyper-V virtual switch name"
}

variable "enable_secure_boot" {
  type        = bool
  default     = false
  description = "Enable secure boot (Gen 2 only)"
}

variable "enable_tpm" {
  type        = bool
  default     = false
  description = "Enable TPM (Gen 2 only)"
}

// --- Boot Settings ---
variable "boot_wait" {
  type        = string
  default     = "10s"
  description = "Time to wait before sending boot commands"
}

// --- Shutdown Settings ---
variable "shutdown_timeout" {
  type        = string
  default     = "5m"
  description = "Timeout for graceful shutdown"
}

// --- SSH Defaults (Linux) ---
variable "ssh_username" {
  type        = string
  default     = "packer"
  description = "SSH username for Linux VMs"
}

variable "ssh_password" {
  type        = string
  default     = "packer"
  sensitive   = true
  description = "SSH password for Linux VMs"
}

variable "ssh_timeout" {
  type        = string
  default     = "30m"
  description = "SSH connection timeout"
}

// --- WinRM Defaults (Windows) ---
variable "winrm_username" {
  type        = string
  default     = "Administrator"
  description = "WinRM username for Windows VMs"
}

variable "winrm_password" {
  type        = string
  default     = "Packer@123!"
  sensitive   = true
  description = "WinRM password for Windows VMs"
}

variable "winrm_timeout" {
  type        = string
  default     = "60m"
  description = "WinRM connection timeout"
}

// --- HTTP Server ---
variable "http_directory" {
  type        = string
  default     = "http"
  description = "Directory to serve via HTTP for kickstart/preseed files"
}
