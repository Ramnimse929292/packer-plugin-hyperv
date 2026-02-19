packer {
  required_plugins {
    hyperv = {
      version = var.plugin_version
      source  = "github.com/${var.plugin_org}/hyperv"
    }
  }
}

source "hyperv-iso" "oracle-linux9" {
  iso_url      = "https://yum.oracle.com/ISOS/OracleLinux/OL9/u3/x86_64/OracleLinux-R9-U3-x86_64-dvd.iso"
  iso_checksum = "sha256:YOUR_OL_CHECKSUM_HERE"

  vm_name    = "oracle-linux-9"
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

  output_directory = "output-oracle-linux-9"

  floppy_files = [
    "${var.http_directory}/ol9-ks.cfg",
  ]
}

build {
  sources = ["source.hyperv-iso.oracle-linux9"]

  provisioner "shell" {
    inline = [
      "dnf update -y",
      "dnf install -y oracle-database-preinstall-21c",
      "dnf install -y curl wget git",
    ]
  }
}
