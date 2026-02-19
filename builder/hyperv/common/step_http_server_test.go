package common

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepHTTPServer_NoDir(t *testing.T) {
	state := testState(t)
	step := &StepHTTPServer{
		HTTPDir:     "",
		HTTPPortMin: 8000,
		HTTPPortMax: 9000,
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue when no HTTP dir specified")
	}

	port := state.Get("http_port").(int)
	if port != 0 {
		t.Fatalf("expected port 0 when no HTTP dir, got %d", port)
	}
}

func TestStepHTTPServer_ServesFiles(t *testing.T) {
	// Create a temp dir with a test file
	dir := t.TempDir()
	testContent := "kickstart-test-content"
	err := os.WriteFile(filepath.Join(dir, "ks.cfg"), []byte(testContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	state := testState(t)
	step := &StepHTTPServer{
		HTTPDir:     dir,
		HTTPPortMin: 10200,
		HTTPPortMax: 10300,
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionContinue {
		t.Fatal("expected ActionContinue")
	}
	defer step.Cleanup(state)

	port := state.Get("http_port").(int)
	if port < 10200 || port > 10300 {
		t.Fatalf("expected port in range 10200-10300, got %d", port)
	}

	// Verify the file is served
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/ks.cfg", port))
	if err != nil {
		t.Fatalf("HTTP GET failed: %s", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if string(body) != testContent {
		t.Fatalf("expected body '%s', got '%s'", testContent, string(body))
	}
}

func TestStepHTTPServer_InvalidDir(t *testing.T) {
	state := testState(t)
	step := &StepHTTPServer{
		HTTPDir:     "/nonexistent/path/that/does/not/exist",
		HTTPPortMin: 8000,
		HTTPPortMax: 9000,
	}

	action := step.Run(context.Background(), state)
	if action != multistep.ActionHalt {
		t.Fatal("expected ActionHalt for nonexistent HTTP dir")
	}
}
