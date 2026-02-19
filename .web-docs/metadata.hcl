// This file configures the Packer integration pipeline for this plugin.
// For more information, refer to:
// https://developer.hashicorp.com/packer/docs/plugins/creation#registering-plugins

integration {
  name        = "Hyper-V"
  description = "A community plugin for building virtual machine images using Microsoft Hyper-V."
  identifier  = "packer/Ramnimse929292/hyperv"
  flags       = ["community"]

  docs {
    process_docs = true
    readme_files = [".web-docs/README.md"]
    external_url = "https://github.com/Ramnimse929292/packer-plugin-hyperv"
  }

  license {
    type = "MPL-2.0"
    url  = "https://github.com/Ramnimse929292/packer-plugin-hyperv/blob/main/LICENSE"
  }

  component {
    type = "builder"
    name = "hyperv-iso"
    slug = "iso"
  }
}
