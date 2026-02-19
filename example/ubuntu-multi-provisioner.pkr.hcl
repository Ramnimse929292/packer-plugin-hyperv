packer {
  required_plugins {
    hyperv = {
      version = ">= 0.1.0"
      source  = "github.com/Ramnimse929292/hyperv"
    }
    ansible = {
      version = ">= 1.1.0"
      source  = "github.com/hashicorp/ansible"
    }
  }
}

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

  boot_wait = "5s"

  shutdown_command = "echo 'ubuntu' | sudo -S shutdown -P now"
  shutdown_timeout = "5m"

  output_directory = "output-ubuntu-2204"
}

build {
  sources = ["source.hyperv-iso.ubuntu"]

  # 1. Upload configuration files
  provisioner "file" {
    source      = "configs/sshd_config"
    destination = "/tmp/sshd_config"
  }

  # 2. Base system setup with shell
  provisioner "shell" {
    inline = [
      "sudo apt-get update",
      "sudo apt-get upgrade -y",
      "sudo apt-get install -y curl wget git python3 python3-pip",
      "sudo mv /tmp/sshd_config /etc/ssh/sshd_config",
      "sudo systemctl restart sshd",
    ]
  }

  # 3. Application setup with shell script
  provisioner "shell" {
    script = "scripts/setup-app.sh"
    environment_vars = [
      "APP_ENV=production",
      "APP_VERSION=1.0.0",
    ]
  }

  # 4. Configuration management with Ansible
  provisioner "ansible" {
    playbook_file = "ansible/playbook.yml"
    extra_arguments = [
      "--extra-vars", "env=production",
    ]
  }

  # 5. Compliance testing with InSpec
  provisioner "inspec" {
    profile = "compliance/linux-baseline"
  }

  # 6. Final cleanup
  provisioner "shell" {
    inline = [
      "sudo apt-get clean",
      "sudo rm -rf /var/lib/apt/lists/*",
      "sudo rm -rf /tmp/*",
      "sudo truncate -s 0 /var/log/*.log",
      "history -c",
    ]
  }
}
