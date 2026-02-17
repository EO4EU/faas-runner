//go:build jupyter
// +build jupyter

package payload

import (
	"bytes"
	_ "embed"
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/utils"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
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

func (wrapper *Wrapper) WriteNotebook() (string, error) {
	runDir := wrapper.Config.Static.RunDir
	notebookDir := filepath.Join(runDir, "notebooks")
	if _, err := os.Stat(notebookDir); err != nil {
		// We ignore this error, will probably fail later because of it
		os.MkdirAll(notebookDir, 0750)
	}

	notebookPath := filepath.Join(
		notebookDir,
		fmt.Sprintf(
			"result_%s.ipynb",
			wrapper.Config.Event.BatchNum))

	notebookFile, err := os.Create(notebookPath)
	if err != nil {
		return notebookPath, err
	}
	defer notebookFile.Close()

	buffer := bytes.NewBuffer(wrapper.Config.Event.Payload.Function)
	if _, err := io.Copy(notebookFile, buffer); err != nil {
		return notebookPath, err
	}

	return notebookPath, nil
}

func (wrapper *Wrapper) Exec(input []config.PathSpec) ([]config.PathSpec, error) {
	notebookPath, err := wrapper.WriteNotebook()
	if err != nil {
		return make([]config.PathSpec, 0), err
	}

	outFiles := make([]config.PathSpec, 1, 2*(len(wrapper.Config.Event.Files)+1))
	// We always add the notebook to the output files; if the execution fails,
	// we still want to upload it
	outFiles[0] = config.PathSpec{
		Path: notebookPath,
		Meta: nil,
	}

	args := []string{
		"jupyter", "execute", notebookPath,
		"--inplace",
		"--startup_timeout=600",
	}
	if err := wrapper.Runner.Run(args...); err != nil {
		return outFiles, errors.New(fmt.Sprintf(
			"Failed to execute notebook: %s\n", err.Error()))
	}

	dataOutPaths, err := utils.Glob(wrapper.Config.Event.Payload.OutDir, "*")
	if err != nil {
		return outFiles, errors.New(fmt.Sprintf(
			"Failed to list files in output dir: %s\n", err.Error()))
	}
	dataOutFiles := TryFillMeta(input, dataOutPaths)
	outFiles = append(outFiles, dataOutFiles...)
	return outFiles, nil
}
