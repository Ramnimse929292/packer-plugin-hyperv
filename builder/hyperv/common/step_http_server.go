package common

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// StepHTTPServer starts an HTTP server to serve files (kickstart, preseed, etc.)
// during the OS installation process.
type StepHTTPServer struct {
	HTTPDir     string
	HTTPPortMin int
	HTTPPortMax int

	server   *http.Server
	listener net.Listener
}

func (s *StepHTTPServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)

	if s.HTTPDir == "" {
		state.Put("http_port", 0)
		ui.Message("No HTTP directory specified, skipping HTTP server...")
		return multistep.ActionContinue
	}

	// Verify the directory exists
	if _, err := os.Stat(s.HTTPDir); os.IsNotExist(err) {
		err = fmt.Errorf("HTTP directory '%s' does not exist", s.HTTPDir)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say(fmt.Sprintf("Starting HTTP server to serve '%s'...", s.HTTPDir))

	// Find an available port
	var port int
	var listener net.Listener
	for p := s.HTTPPortMin; p <= s.HTTPPortMax; p++ {
		addr := fmt.Sprintf("0.0.0.0:%d", p)
		l, err := net.Listen("tcp", addr)
		if err == nil {
			listener = l
			port = p
			break
		}
	}

	if listener == nil {
		err := fmt.Errorf("no available port found in range %d-%d for HTTP server", s.HTTPPortMin, s.HTTPPortMax)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	s.listener = listener

	// Create file server
	fileServer := http.FileServer(http.Dir(s.HTTPDir))
	mux := http.NewServeMux()
	mux.Handle("/", fileServer)

	s.server = &http.Server{
		Handler: mux,
	}

	// Start serving in background
	go func() {
		if err := s.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			ui.Error(fmt.Sprintf("HTTP server error: %s", err))
		}
	}()

	state.Put("http_port", port)
	ui.Message(fmt.Sprintf("HTTP server started on port %d", port))

	return multistep.ActionContinue
}

func (s *StepHTTPServer) Cleanup(state multistep.StateBag) {
	if s.server != nil {
		ui := state.Get("ui").(packer.Ui)
		ui.Say("Shutting down HTTP server...")
		s.server.Close()
		s.server = nil
	}
}
