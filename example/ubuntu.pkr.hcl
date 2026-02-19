packer {
  required_plugins {
    hyperv = {
      version = var.plugin_version
      source  = "github.com/${var.plugin_org}/hyperv"
    }
  }
}

source "hyperv-iso" "ubuntu" {
  iso_url      = "https://releases.ubuntu.com/22.04/ubuntu-22.04.3-live-server-amd64.iso"
  iso_checksum = "sha256:a4acfda10b18da50e2ec50ccaf860d7f20b389df8765611142305c0e911d16fd"

  vm_name    = "ubuntu-22.04"
  generation = var.vm_generation
  cpus       = var.vm_cpus
  memory     = var.vm_memory
  disk_size  = var.vm_disk_size

  switch_name        = var.vm_switch_name
  enable_secure_boot = var.enable_secure_boot

  ssh_username = var.ssh_username
  ssh_password = var.ssh_password
  ssh_timeout  = var.ssh_timeout

  boot_wait = var.boot_wait

  shutdown_command = "echo '${var.ssh_password}' | sudo -S shutdown -P now"
  shutdown_timeout = var.shutdown_timeout

  output_directory = "output-ubuntu-2204"
}

build {
  sources = ["source.hyperv-iso.ubuntu"]

  provisioner "shell" {
    inline = [
      "sudo apt-get update",
      "sudo apt-get upgrade -y",
      "sudo apt-get install -y curl wget git",
    ]
  }
}
