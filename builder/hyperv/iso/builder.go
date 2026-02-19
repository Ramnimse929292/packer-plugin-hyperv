package iso

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/multistep/commonsteps"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	hypervcommon "github.com/Ramnimse929292/packer-plugin-hyperv/builder/hyperv/common"
)

const BuilderId = "community.hyperv.iso"

type Builder struct {
	config Config
	runner multistep.Runner
}

func (b *Builder) ConfigSpec() hcldec.ObjectSpec {
	return b.config.FlatMapstructure().HCL2Spec()
}

func (b *Builder) Prepare(raws ...interface{}) ([]string, []string, error) {
	warnings, errs := b.config.Prepare(raws...)
	if errs != nil {
		return nil, warnings, errs
	}
	return nil, warnings, nil
}

func (b *Builder) Run(ctx context.Context, ui packer.Ui, hook packer.Hook) (packer.Artifact, error) {
	driver, err := hypervcommon.NewHypervPSDriver()
	if err != nil {
		return nil, fmt.Errorf("failed to create Hyper-V driver: %s", err)
	}

	// Set up the state bag
	state := new(multistep.BasicStateBag)
	state.Put("config", &b.config)
	state.Put("driver", driver)
	state.Put("hook", hook)
	state.Put("ui", ui)

	log.Printf("[INFO] Building Hyper-V VM: %s (Gen %d, %d CPU, %d MB RAM, %d MB disk)",
		b.config.VMName, b.config.Generation, b.config.ProcessorCount,
		b.config.MemorySize, b.config.DiskSize)

	// Build the steps
	steps := []multistep.Step{
		// Phase 1: Preparation
		&hypervcommon.StepCreateTempDir{},
		&commonsteps.StepDownload{
			Checksum:    b.config.ISOChecksum,
			Description: "ISO",
			Extension:   b.config.TargetExtension,
			ResultKey:   "iso_path",
			TargetPath:  b.config.TargetPath,
			Url:         b.config.ISOUrls,
		},
		&hypervcommon.StepHTTPServer{
			HTTPDir:     b.config.HTTPDir,
			HTTPPortMin: b.config.HTTPPortMin,
			HTTPPortMax: b.config.HTTPPortMax,
		},

		// Phase 2: VM Creation
		&hypervcommon.StepCreateSwitch{
			SwitchName: b.config.SwitchName,
		},
		&hypervcommon.StepCreateVM{
			VMName:                         b.config.VMName,
			Generation:                     b.config.Generation,
			ProcessorCount:                 b.config.ProcessorCount,
			MemorySize:                     b.config.MemorySize,
			EnableDynamicMemory:            b.config.EnableDynamicMemory,
			EnableSecureBoot:               b.config.EnableSecureBoot,
			SecureBootTemplate:             b.config.SecureBootTemplate,
			EnableTPM:                      b.config.EnableTPM,
			DiskSize:                       b.config.DiskSize,
			DiskBlockSize:                  b.config.DiskBlockSize,
			SwitchName:                     b.config.SwitchName,
			EnableVirtualizationExtensions: b.config.EnableVirtualizationExtensions,
			EnableMACAddressSpoofing:       b.config.EnableMACAddressSpoofing,
		},
		&hypervcommon.StepMountDVD{},
		&hypervcommon.StepMountFloppyDrive{},

		// Phase 3: Boot & Install
		&hypervcommon.StepStartVM{},
		&hypervcommon.StepBootCommand{
			BootCommand: b.config.BootCommand,
			BootWait:    b.config.BootWait,
			VMName:      b.config.VMName,
			Ctx:         b.config.ctx,
		},
		&hypervcommon.StepWaitForBoot{
			BootWait: 0, // boot wait already handled in StepBootCommand
		},

		// Phase 4: Provisioning
		&communicator.StepConnect{
			Config:    &b.config.Comm,
			Host:      hypervcommon.CommHost(b.config.Comm.Host()),
			SSHConfig: b.config.Comm.SSHConfigFunc(),
		},
		&commonsteps.StepProvision{},

		// Phase 5: Finalize & Export
		&hypervcommon.StepShutdown{
			ShutdownCommand: b.config.ShutdownCommand,
			ShutdownTimeout: b.config.ShutdownTimeout,
		},
		&hypervcommon.StepCompactDisk{
			SkipCompaction: b.config.SkipCompaction,
		},
		&hypervcommon.StepExportVM{
			OutputDir: b.config.OutputDir,
		},
	}

	// Run the steps
	b.runner = commonsteps.NewRunner(steps, b.config.PackerConfig, ui)
	b.runner.Run(ctx, state)

	// If there was an error, return that
	if rawErr, ok := state.GetOk("error"); ok {
		return nil, rawErr.(error)
	}

	// If we were interrupted or cancelled, then just exit
	if _, ok := state.GetOk(multistep.StateCancelled); ok {
		return nil, errors.New("build was cancelled")
	}

	if _, ok := state.GetOk(multistep.StateHalted); ok {
		return nil, errors.New("build was halted")
	}

	generatedData := map[string]interface{}{
		"vm_name":    b.config.VMName,
		"output_dir": b.config.OutputDir,
		"generation":  b.config.Generation,
	}
	if ip, ok := state.GetOk("ip_address"); ok {
		generatedData["ip_address"] = ip.(string)
	}

	log.Printf("[INFO] Build complete. Artifacts in: %s", b.config.OutputDir)
	return hypervcommon.NewArtifact(b.config.OutputDir, generatedData)
}
