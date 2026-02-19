# Hyper-V Plugin

The Hyper-V plugin allows Packer to create virtual machine images using Microsoft Hyper-V.

## Installation

To install this plugin, add the following to your Packer template and run `packer init`:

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

## Components

### Builders

- [hyperv-iso](/packer/integrations/Ramnimse929292/hyperv/latest/components/builder/iso) — Creates a Hyper-V VM from an ISO file, runs provisioners, and exports the result.

## Requirements

- Windows 10/11 Pro, Enterprise, or Education (or Windows Server 2016+)
- Hyper-V enabled
- PowerShell with the Hyper-V module
- Administrator privileges
