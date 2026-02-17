package utils

import (
	// "bytes"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func InheritEnv(variables ...string) map[string]string {
	result := make(map[string]string)
	for _, key := range variables {
		if val, ok := os.LookupEnv(key); ok {
			result[key] = val
		}
	}
	return result
}

func SprintArgs(args []string) string {
	fmtArgs := make([]string, len(args))
	for i, arg := range args {
		if strings.Contains(arg, "\n") {
			fmtArgs[i] = fmt.Sprintf("%#v", arg)
		} else {
			fmtArgs[i] = arg
		}
	}
	return strings.Join(fmtArgs, " ")
}

type CommandRunner struct {
	Dir    string
	Env    map[string]string
	Path   []string
	Prefix []string
	Stdout io.Writer
	Stderr io.Writer
	Logger *Logger
}

func NewRunner(
	dir string,
	env map[string]string,
	prefix []string,
	stdout io.Writer,
	stderr io.Writer,
	logger *Logger,
) *CommandRunner {
	path := make([]string, 0)
	if pathStr, ok := env["PATH"]; ok {
		path = strings.Split(pathStr, ":")
	}

	return &CommandRunner{
		Dir:    dir,
		Env:    env,
		Path:   path,
		Prefix: prefix,
		Stdout: stdout,
		Stderr: stderr,
		Logger: logger,
	}
}

func (runner *CommandRunner) Copy() *CommandRunner {
	envCopy := make(map[string]string)
	for key, val := range runner.Env {
		envCopy[key] = val
	}
	pathCopy := make([]string, len(runner.Path))
	for idx, element := range runner.Path {
		pathCopy[idx] = element
	}
	prefixCopy := make([]string, len(runner.Prefix))
	for idx, element := range runner.Prefix {
		prefixCopy[idx] = element
	}

	return &CommandRunner{
		Dir:    runner.Dir,
		Env:    envCopy,
		Path:   pathCopy,
		Prefix: prefixCopy,
		Stdout: runner.Stdout,
		Stderr: runner.Stderr,
		Logger: runner.Logger,
	}
}

func NewConsoleRunner(dir string, env map[string]string, prefix []string, logger *Logger) *CommandRunner {
	return NewRunner(dir, env, prefix, os.Stdout, os.Stderr, logger)
}

// func NewDebugRunner(dir string, env map[string]string, logger *Logger) *CommandRunner {
// 	debugWriter := logger.AsWriter(0, "DBUG")
// 	return NewRunner(dir, env, debugWriter, debugWriter, logger)
// }

func (runner *CommandRunner) LookupPath(name string) (string, error) {
	if filepath.IsAbs(name) {
		return name, nil
	}

	for _, dir := range runner.Path {
		paths, err := Glob(dir, "*")
		if err != nil {
			continue
		}

		for _, path := range paths {
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			if !info.Mode().IsRegular() {
				continue
			}
			if filepath.Base(path) == name {
				return path, nil
			}
		}
	}
	return name, errors.New(fmt.Sprintf(
		"Failed to find executable \"%s\" in Path %v", name, runner.Path))
}

func (runner *CommandRunner) GetEnv() []string {
	runner.Env["PWD"] = runner.Dir
	result := make([]string, len(runner.Env))
	i := 0
	for key, val := range runner.Env {
		result[i] = fmt.Sprintf("%s=%s", key, val)
		i += 1
	}
	return result
}

func (runner *CommandRunner) PrependToPath(paths ...string) *CommandRunner {
	runner.Path = append(paths, runner.Path...)

	pathsString := strings.Join(paths, ":")
	if path, ok := runner.Env["PATH"]; ok {
		runner.Env["PATH"] = fmt.Sprintf("%s:%s", pathsString, path)
	} else {
		runner.Env["PATH"] = pathsString
	}
	return runner
}

func (runner *CommandRunner) Cd(paths ...string) *CommandRunner {
	result := runner.Copy()

	if len(paths) == 1 && filepath.IsAbs(paths[0]) {
		result.Dir = paths[0]
	} else {
		dirPaths := make([]string, 1, len(paths)+1)
		dirPaths[0] = runner.Dir
		dirPaths = append(dirPaths, paths...)
		result.Dir = filepath.Join(dirPaths...)
	}

	return result
}

func (runner *CommandRunner) AsUser(username string) *CommandRunner {
	result := runner.Copy()
	result.Prefix = append([]string{"doas", "-u", username}, result.Prefix...)
	return result
}

func (runner *CommandRunner) WithoutPrefix() *CommandRunner {
	result := runner.Copy()
	result.Prefix = make([]string, 0)
	return result
}

func (runner *CommandRunner) RunWithPipes(
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
	givenArgs ...string,
) error {
	if len(givenArgs) <= 0 {
		return errors.New("No args provided")
	}

	var path string
	args := make([]string, len(givenArgs)+len(runner.Prefix)-1)
	if len(runner.Prefix) > 0 {
		path = runner.Prefix[0]
		for idx, prefixArg := range runner.Prefix[1:] {
			args[idx] = prefixArg
		}
		for idx, givenArg := range givenArgs {
			args[idx+len(runner.Prefix)-1] = givenArg
		}
	} else {
		path = givenArgs[0]
		for idx, givenArg := range givenArgs[1:] {
			args[idx] = givenArg
		}
	}

	if resolvedPath, err := runner.LookupPath(path); err == nil {
		path = resolvedPath
	} else {
		runner.Logger.Warn("Failed to resolve executable %s in path %v\n", path, runner.Path)
	}

	cmd := exec.Command(path, args...)
	cmd.Dir = runner.Dir
	cmd.Env = runner.GetEnv()

	hasStdin := stdin != nil
	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		runner.Logger.Warn("Failed to create stdin pipe: %s\n", err.Error())
		hasStdin = false
	} else {
		defer stdinPipe.Close()
	}

	hasStdout := stdout != nil
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		runner.Logger.Warn("Failed to create stdout pipe: %s\n", err.Error())
		hasStdout = false
	} else {
		defer stdoutPipe.Close()
	}

	hasStderr := stderr != nil
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		runner.Logger.Warn("Failed to create stderr pipe: %s\n", err.Error())
		hasStderr = false
	} else {
		defer stderrPipe.Close()
	}

	runner.Logger.Info("%s %s\n", path, SprintArgs(args))
	if err := cmd.Start(); err != nil {
		runner.Logger.Warn("Failed to start command: %s\n", err.Error())
	}

	if hasStdin {
		go io.Copy(stdinPipe, stdin)
	}
	if hasStdout {
		go io.Copy(stdout, stdoutPipe)
	}
	if hasStderr {
		go io.Copy(stderr, stderrPipe)
	}

	return cmd.Wait()
}

func (runner *CommandRunner) Run(args ...string) error {
	return runner.RunWithPipes(nil, runner.Stdout, runner.Stderr, args...)
}

func (runner *CommandRunner) Output(args ...string) ([]byte, error) {
	result := bytes.NewBuffer(make([]byte, 0, 1024))
	err := runner.RunWithPipes(nil, result, runner.Stderr, args...)
	return result.Bytes(), err
}

func (runner *CommandRunner) RunWithStdin(stdinBytes []byte, args ...string) error {
	stdin := bytes.NewBuffer(stdinBytes)
	return runner.RunWithPipes(stdin, runner.Stdout, runner.Stderr, args...)
}

func (runner *CommandRunner) OutputWithStdin(stdinBytes []byte, args ...string) ([]byte, error) {
	stdin := bytes.NewBuffer(stdinBytes)
	result := bytes.NewBuffer(make([]byte, 0, 1024))
	err := runner.RunWithPipes(stdin, result, runner.Stderr, args...)
	return result.Bytes(), err
}
