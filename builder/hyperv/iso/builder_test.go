package iso

import (
	"testing"
)

func TestBuilderPrepare_Defaults(t *testing.T) {
	var b Builder
	_, warnings, err := b.Prepare(map[string]interface{}{
		"iso_url":      "http://example.com/test.iso",
		"iso_checksum": "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		"ssh_username": "testuser",
	})
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	_ = warnings

	if b.config.VMName == "" {
		t.Fatal("VMName should have a default")
	}
	if b.config.Generation != 1 {
		t.Fatalf("expected default generation 1, got %d", b.config.Generation)
	}
	if b.config.ProcessorCount != 1 {
		t.Fatalf("expected default cpus 1, got %d", b.config.ProcessorCount)
	}
	if b.config.MemorySize != 1024 {
		t.Fatalf("expected default memory 1024, got %d", b.config.MemorySize)
	}
	if b.config.DiskSize != 40960 {
		t.Fatalf("expected default disk_size 40960, got %d", b.config.DiskSize)
	}
	if b.config.SwitchName != "Default Switch" {
		t.Fatalf("expected default switch_name 'Default Switch', got '%s'", b.config.SwitchName)
	}
}

func TestBuilderPrepare_InvalidGeneration(t *testing.T) {
	var b Builder
	_, _, err := b.Prepare(map[string]interface{}{
		"iso_url":      "http://example.com/test.iso",
		"iso_checksum": "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		"ssh_username": "testuser",
		"generation":   3,
	})
	if err == nil {
		t.Fatal("expected error for invalid generation")
	}
}

func TestBuilderPrepare_SecureBootGen1(t *testing.T) {
	var b Builder
	_, _, err := b.Prepare(map[string]interface{}{
		"iso_url":            "http://example.com/test.iso",
		"iso_checksum":       "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		"ssh_username":       "testuser",
		"generation":         1,
		"enable_secure_boot": true,
	})
	if err == nil {
		t.Fatal("expected error for secure boot on Gen 1")
	}
}

func TestBuilderPrepare_Gen2WithSecureBoot(t *testing.T) {
	var b Builder
	_, _, err := b.Prepare(map[string]interface{}{
		"iso_url":            "http://example.com/test.iso",
		"iso_checksum":       "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		"ssh_username":       "testuser",
		"generation":         2,
		"enable_secure_boot": true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
}

func TestBuilderPrepare_LowMemory(t *testing.T) {
	var b Builder
	_, _, err := b.Prepare(map[string]interface{}{
		"iso_url":      "http://example.com/test.iso",
		"iso_checksum": "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		"ssh_username": "testuser",
		"memory":       10,
	})
	if err == nil {
		t.Fatal("expected error for memory < 32")
	}
}
