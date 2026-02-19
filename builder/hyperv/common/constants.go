package common

// Central constants for the Hyper-V plugin.
// Change these values in one place to update across the entire plugin.
const (
	// PluginOrg is the GitHub organization/user that owns this plugin.
	PluginOrg = "Ramnimse929292"

	// PluginName is the name of the plugin binary.
	PluginName = "packer-plugin-hyperv"

	// PluginFQN is the fully qualified plugin name used for registration.
	PluginFQN = "github.com/" + PluginOrg + "/" + PluginName

	// BuilderIdISO is the unique builder ID for the ISO builder.
	BuilderIdISO = "community.hyperv.iso"

	// DefaultSwitchName is the default Hyper-V virtual switch.
	DefaultSwitchName = "Default Switch"

	// DefaultGeneration is the default VM generation.
	DefaultGeneration = 1

	// DefaultProcessorCount is the default number of virtual CPUs.
	DefaultProcessorCount = 1

	// DefaultMemoryMB is the default memory in MB.
	DefaultMemoryMB = 1024

	// DefaultDiskSizeMB is the default disk size in MB.
	DefaultDiskSizeMB = 40960

	// DefaultDiskBlockSizeMB is the default VHD block size in MB.
	DefaultDiskBlockSizeMB = 32

	// DefaultHTTPPortMin is the default minimum HTTP server port.
	DefaultHTTPPortMin = 8000

	// DefaultHTTPPortMax is the default maximum HTTP server port.
	DefaultHTTPPortMax = 9000

	// MinMemoryMB is the minimum allowed memory in MB.
	MinMemoryMB = 32

	// MinDiskSizeMB is the minimum allowed disk size in MB.
	MinDiskSizeMB = 256
)
