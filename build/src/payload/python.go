//go:build python
// +build python

package payload

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/utils"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

//go:embed wrapper.py
var wrapperCode string

const (
	EXECUTABLE = "python3"
)

type Wrapper struct {
	Runner *utils.CommandRunner
	Config *config.Config
}

func NewWrapperFromConfig(cfg *config.Config) *Wrapper {
	return &Wrapper{
		Runner: NewCommandRunnerFromConfig(cfg),
		Config: cfg,
	}
}

func (wrapper *Wrapper) Install(filePath string) error {
	return LocalPipInstall(wrapper.Runner, filePath)
}

func (wrapper *Wrapper) Format(fileName string) string {
	return FormatPythonPackageFile(fileName)
}

func (wrapper *Wrapper) WriteScript() error {
	runDir := wrapper.Config.Static.RunDir
	scriptPath := filepath.Join(runDir, "payload.py")
	scriptFile, err := os.Create(scriptPath)
	if err != nil {
		return err
	}
	defer scriptFile.Close()

	buffer := bytes.NewBuffer(wrapper.Config.Event.Payload.Function)
	if _, err := io.Copy(scriptFile, buffer); err != nil {
		return err
	}

	return nil
}

func (wrapper *Wrapper) Exec(input []config.PathSpec) ([]config.PathSpec, error) {
	if err := wrapper.WriteScript(); err != nil {
		return []config.PathSpec{}, errors.New(fmt.Sprintf(
			"Failed to write function to file: %s", err.Error()))
	}

	paths := make([]string, len(input))
	for idx, pathSpec := range input {
		paths[idx] = pathSpec.Path
	}

	stdinBytes, err := json.Marshal(paths)
	if err != nil {
		return []config.PathSpec{}, errors.New(fmt.Sprintf(
			"Failed to format input files: %s", err.Error()))
	}
	stdinBytes = append(stdinBytes, '\n')

	stdoutBytes, err := wrapper.Runner.OutputWithStdin(
		stdinBytes, EXECUTABLE, "-c", wrapperCode)
	if err != nil {
		return []config.PathSpec{}, errors.New(fmt.Sprintf(
			"Failed to execute Python script: %s\n", err.Error()))
	}

	outPaths := make([]string, 0, len(input))
	if err := json.Unmarshal(stdoutBytes, &outPaths); err != nil {
		return []config.PathSpec{}, errors.New(fmt.Sprintf(
			"Failed to format output files: %s\n", err.Error()))
	}

	// The code runs with a different working directory, so if the user
	// gives relative paths we have to fix them
	for idx, outPath := range outPaths {
		if !filepath.IsAbs(outPath) {
			outPaths[idx] = filepath.Join(
				wrapper.Config.Static.RunDir, outPath)
		}
	}
	output := TryFillMeta(input, outPaths)
	return output, nil
}
