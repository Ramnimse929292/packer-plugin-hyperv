packer {
  required_plugins {
    hyperv = {
      version = ">= 0.1.0"
      source  = "github.com/Ramnimse929292/hyperv"
    }
  }
}

source "hyperv-iso" "windows" {
  iso_url      = "path/to/windows-server-2022.iso"
  iso_checksum = "sha256:YOUR_CHECKSUM_HERE"

  vm_name    = "windows-server-2022"
  generation = 2
  cpus       = 4
  memory     = 8192
  disk_size  = 102400

  switch_name        = "Default Switch"
  enable_secure_boot = true
  enable_tpm         = true

  communicator   = "winrm"
  winrm_username = "Administrator"
  winrm_password = "YourPassword123!"
  winrm_timeout  = "60m"

  boot_wait = "10s"

  shutdown_command = "shutdown /s /t 10 /f /d p:4:1 /c \"Packer Shutdown\""
  shutdown_timeout = "10m"

  output_directory = "output-windows-2022"

  floppy_files = [
    "answer_files/autounattend.xml",
  ]
}

build {
  sources = ["source.hyperv-iso.windows"]

  # 1. Upload configuration files
  provisioner "file" {
    source      = "configs/web.config"
    destination = "C:\\inetpub\\wwwroot\\web.config"
  }

  # 2. Install Windows features with PowerShell
  provisioner "powershell" {
    inline = [
      "Install-WindowsFeature -Name Web-Server -IncludeManagementTools",
      "Install-WindowsFeature -Name NET-Framework-45-Core",
      "Install-WindowsFeature -Name Containers",
    ]
  }

  # 3. Reboot after feature installation
  provisioner "windows-restart" {
    restart_timeout = "15m"
  }

  # 4. Install software with PowerShell script
  provisioner "powershell" {
    script = "scripts/install-software.ps1"
    environment_vars = [
      "CHOCO_VERSION=2.0.0",
    ]
  }

  # 5. Run Windows shell commands
  provisioner "windows-shell" {
    inline = [
      "netsh advfirewall set allprofiles state on",
      "sc config wuauserv start=disabled",
    ]
  }

  # 6. Configuration management with Ansible (via WinRM)
  provisioner "ansible" {
    playbook_file = "ansible/windows-playbook.yml"
    use_proxy     = false
    extra_arguments = [
      "--connection", "winrm",
      "-e", "ansible_winrm_server_cert_validation=ignore",
    ]
  }

  # 7. Security hardening
  provisioner "powershell" {
    script = "scripts/harden-windows.ps1"
  }

  # 8. Cleanup before export
  provisioner "powershell" {
    inline = [
      "Remove-Item -Path $env:TEMP\\* -Recurse -Force -ErrorAction SilentlyContinue",
      "Clear-EventLog -LogName Application, System, Security -ErrorAction SilentlyContinue",
      "Optimize-Volume -DriveLetter C -Defrag -ReTrim",
      "Write-Host 'Windows Server image build complete'",
    ]
  }
}
