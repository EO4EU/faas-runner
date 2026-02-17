package payload

import (
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/utils"
	"path/filepath"
	"strings"
)

const (
	PYTHON_EXE = "python3"
)

func LocalPipInstall(runner *utils.CommandRunner, filePath string) error {
	return runner.WithoutPrefix().Run(
		PYTHON_EXE, "-m", "pip", "install",
		"--root-user-action", "ignore", "--disable-pip-version-check",
		"--no-deps", filePath)
}

func FormatPythonPackageFile(fileName string) string {
	packageName, _, _ := strings.Cut(filepath.Base(fileName), "-")
	return packageName
}

func NewCommandRunnerFromConfig(cfg *config.Config) *utils.CommandRunner {
	result := utils.NewConsoleRunner(
		cfg.Static.RunDir,
		utils.InheritEnv([]string{"PATH", "LANG", "PYTHON_VERSION"}...),
		[]string{},
		cfg.Logger,
	)

	if cfg.Static.UserName != "" {
		return result.AsUser(cfg.Static.UserName)
	} else {
		return result
	}
}
