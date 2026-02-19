package common

import (
	"fmt"
	"os"
	"path/filepath"
)

// Artifact is the result of a Hyper-V build.
type Artifact struct {
	dir           string
	files         []string
	generatedData map[string]interface{}
	stateData     map[string]interface{}
}

// NewArtifact creates a new Artifact from the given output directory.
func NewArtifact(dir string, generatedData map[string]interface{}) (*Artifact, error) {
	files := make([]string, 0)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &Artifact{
		dir:           dir,
		files:         files,
		generatedData: generatedData,
		stateData:     make(map[string]interface{}),
	}, nil
}

func (a *Artifact) BuilderId() string {
	return "community.hyperv.iso"
}

func (a *Artifact) Files() []string {
	return a.files
}

func (a *Artifact) Id() string {
	return ""
}

func (a *Artifact) String() string {
	return fmt.Sprintf("VM files in directory: %s", a.dir)
}

func (a *Artifact) State(name string) interface{} {
	if value, ok := a.stateData[name]; ok {
		return value
	}
	if name == "generated_data" {
		return a.generatedData
	}
	return nil
}

func (a *Artifact) Destroy() error {
	return os.RemoveAll(a.dir)
}
