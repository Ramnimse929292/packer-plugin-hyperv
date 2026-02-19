packer {
  required_plugins {
    hyperv = {
      version = var.plugin_version
      source  = "github.com/${var.plugin_org}/hyperv"
    }
  }
}

source "hyperv-iso" "rhel9" {
  iso_url      = "path/to/rhel-9.3-x86_64-dvd.iso"
  iso_checksum = "sha256:YOUR_RHEL_CHECKSUM_HERE"

  vm_name    = "rhel-9"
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

  shutdown_command = "shutdown -h now"
  shutdown_timeout = var.shutdown_timeout

  output_directory = "output-rhel-9"

  floppy_files = [
    "${var.http_directory}/rhel9-ks.cfg",
  ]
}

build {
  sources = ["source.hyperv-iso.rhel9"]

  provisioner "shell" {
    inline = [
      "dnf update -y",
      "dnf install -y curl wget git",
    ]
  }
}
