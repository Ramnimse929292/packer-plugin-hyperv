// Production overrides — use with: packer build -var-file="prod.pkrvars.hcl" .
vm_cpus         = 4
vm_memory       = 8192
vm_disk_size    = 102400
vm_switch_name  = "Production Switch"
ssh_timeout     = "60m"
shutdown_timeout = "10m"
