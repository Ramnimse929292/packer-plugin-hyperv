packer {
  required_plugins {
    hyperv = {
      version = var.plugin_version
      source  = "github.com/${var.plugin_org}/hyperv"
    }
  }
}

source "hyperv-iso" "windows" {
  iso_url      = "path/to/windows-server-2022.iso"
  iso_checksum = "sha256:YOUR_CHECKSUM_HERE"

  vm_name    = "windows-server-2022"
  generation = var.vm_generation
  cpus       = var.vm_cpus
  memory     = var.vm_memory
  disk_size  = 102400

  switch_name        = var.vm_switch_name
  enable_secure_boot = true
  enable_tpm         = var.enable_tpm

  communicator   = "winrm"
  winrm_username = var.winrm_username
  winrm_password = var.winrm_password
  winrm_timeout  = var.winrm_timeout

  boot_wait = var.boot_wait

  shutdown_command = "shutdown /s /t 10 /f /d p:4:1 /c \"Packer Shutdown\""
  shutdown_timeout = var.shutdown_timeout

  output_directory = "output-windows-2022"

  floppy_files = [
    "answer_files/autounattend.xml",
  ]
}

build {
  sources = ["source.hyperv-iso.windows"]

  provisioner "powershell" {
    inline = [
      "Install-WindowsFeature -Name Web-Server -IncludeManagementTools",
      "Write-Host 'Windows Server provisioning complete'",
    ]
  }
}
