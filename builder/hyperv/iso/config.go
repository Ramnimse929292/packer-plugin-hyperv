package iso

import (
	"fmt"
	"os"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/bootcommand"
	"github.com/hashicorp/packer-plugin-sdk/common"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep/commonsteps"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	"github.com/hashicorp/packer-plugin-sdk/template/interpolate"

	hypervcommon "github.com/Ramnimse929292/packer-plugin-hyperv/builder/hyperv/common"
)

type Config struct {
	common.PackerConfig            `mapstructure:",squash"`
	commonsteps.ISOConfig          `mapstructure:",squash"`
	bootcommand.BootConfig         `mapstructure:",squash"`
	communicator.SSH               `mapstructure:",squash"`
	Comm                           communicator.Config `mapstructure:",squash"`

	// VM Settings
	VMName                         string        `mapstructure:"vm_name" required:"false"`
	Generation                     int           `mapstructure:"generation" required:"false"`
	ProcessorCount                 int           `mapstructure:"cpus" required:"false"`
	MemorySize                     int           `mapstructure:"memory" required:"false"`
	EnableDynamicMemory            bool          `mapstructure:"enable_dynamic_memory" required:"false"`
	EnableSecureBoot               bool          `mapstructure:"enable_secure_boot" required:"false"`
	SecureBootTemplate             string        `mapstructure:"secure_boot_template" required:"false"`
	EnableTPM                      bool          `mapstructure:"enable_tpm" required:"false"`

	// Disk Settings
	DiskSize                       int           `mapstructure:"disk_size" required:"false"`
	DiskBlockSize                  int           `mapstructure:"disk_block_size" required:"false"`
	DiskAdditionalSize             []int         `mapstructure:"disk_additional_size" required:"false"`

	// Network Settings
	SwitchName                     string        `mapstructure:"switch_name" required:"false"`
	VlanID                         string        `mapstructure:"vlan_id" required:"false"`
	MACAddress                     string        `mapstructure:"mac_address" required:"false"`
	EnableMACAddressSpoofing       bool          `mapstructure:"enable_mac_address_spoofing" required:"false"`
	EnableVirtualizationExtensions bool          `mapstructure:"enable_virtualization_extensions" required:"false"`

	// Boot Settings
	BootWait                       time.Duration `mapstructure:"boot_wait" required:"false"`
	SecondaryISOImages             []string      `mapstructure:"secondary_iso_images" required:"false"`
	FloppyFiles                    []string      `mapstructure:"floppy_files" required:"false"`
	FloppyDirs                     []string      `mapstructure:"floppy_dirs" required:"false"`

	// Shutdown Settings
	ShutdownCommand                string        `mapstructure:"shutdown_command" required:"false"`
	ShutdownTimeout                time.Duration `mapstructure:"shutdown_timeout" required:"false"`

	// Output Settings
	OutputDir                      string        `mapstructure:"output_directory" required:"false"`
	Headless                       bool          `mapstructure:"headless" required:"false"`
	SkipCompaction                 bool          `mapstructure:"skip_compaction" required:"false"`
	SkipExport                     bool          `mapstructure:"skip_export" required:"false"`

	// HTTP Settings
	HTTPDir                        string        `mapstructure:"http_directory" required:"false"`
	HTTPPortMin                    int           `mapstructure:"http_port_min" required:"false"`
	HTTPPortMax                    int           `mapstructure:"http_port_max" required:"false"`

	ctx interpolate.Context
}

func (c *Config) Prepare(raws ...interface{}) ([]string, error) {
	err := config.Decode(c, &config.DecodeOpts{
		PluginType:         BuilderId,
		Interpolate:        true,
		InterpolateContext:  &c.ctx,
		InterpolateFilter: &interpolate.RenderFilter{
			Exclude: []string{
				"boot_command",
				"shutdown_command",
			},
		},
	}, raws...)
	if err != nil {
		return nil, err
	}

	var errs *packer.MultiError
	var warnings []string

	// Set defaults
	if c.VMName == "" {
		c.VMName = fmt.Sprintf("packer-%s", c.PackerBuildName)
	}

	if c.Generation == 0 {
		c.Generation = hypervcommon.DefaultGeneration
	}

	if c.ProcessorCount == 0 {
		c.ProcessorCount = hypervcommon.DefaultProcessorCount
	}

	if c.MemorySize == 0 {
		c.MemorySize = hypervcommon.DefaultMemoryMB
	}

	if c.DiskSize == 0 {
		c.DiskSize = hypervcommon.DefaultDiskSizeMB
	}

	if c.DiskBlockSize == 0 {
		c.DiskBlockSize = hypervcommon.DefaultDiskBlockSizeMB
	}

	if c.BootWait == 0 {
		c.BootWait = 10 * time.Second
	}

	if c.ShutdownTimeout == 0 {
		c.ShutdownTimeout = 5 * time.Minute
	}

	if c.OutputDir == "" {
		c.OutputDir = fmt.Sprintf("output-%s", c.PackerBuildName)
	}

	if c.HTTPPortMin == 0 {
		c.HTTPPortMin = hypervcommon.DefaultHTTPPortMin
	}

	if c.HTTPPortMax == 0 {
		c.HTTPPortMax = hypervcommon.DefaultHTTPPortMax
	}

	if c.SwitchName == "" {
		c.SwitchName = hypervcommon.DefaultSwitchName
	}

	// Validate generation
	if c.Generation < 1 || c.Generation > 2 {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("generation must be 1 or 2, got %d", c.Generation))
	}

	// Validate secure boot is only for Gen 2
	if c.EnableSecureBoot && c.Generation != 2 {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("secure boot is only supported for Generation 2 VMs"))
	}

	// Validate TPM is only for Gen 2
	if c.EnableTPM && c.Generation != 2 {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("TPM is only supported for Generation 2 VMs"))
	}

	// Validate memory
	if c.MemorySize < hypervcommon.MinMemoryMB {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("memory must be at least %d MB, got %d", hypervcommon.MinMemoryMB, c.MemorySize))
	}

	// Validate disk size
	if c.DiskSize < hypervcommon.MinDiskSizeMB {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("disk_size must be at least 256 MB, got %d", c.DiskSize))
	}

	// Validate output directory doesn't already exist
	if _, err := os.Stat(c.OutputDir); err == nil {
		if !c.PackerForce {
			errs = packer.MultiErrorAppend(errs, fmt.Errorf("output directory '%s' already exists. Use -force to overwrite.", c.OutputDir))
		}
	}

	// Validate ISO config
	isoWarnings, isoErrs := c.ISOConfig.Prepare(&c.ctx)
	warnings = append(warnings, isoWarnings...)
	errs = packer.MultiErrorAppend(errs, isoErrs...)

	// Validate communicator config
	commErrs := c.Comm.Prepare(&c.ctx)
	errs = packer.MultiErrorAppend(errs, commErrs...)

	if errs != nil && len(errs.Errors) > 0 {
		return warnings, errs
	}

	return warnings, nil
}
