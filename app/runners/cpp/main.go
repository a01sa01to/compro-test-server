package main

import (
	"context"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/a01sa01to/compro-test-server/common"
	"github.com/a01sa01to/compro-test-server/models"
	"github.com/a01sa01to/compro-test-server/runners"
)

type CppRunner struct{}

func (runner *CppRunner) Language() string {
	return "C++23 (gcc 12)"
}

func (runner *CppRunner) CompilerName() string {
	return "cpp"
}

func (runner *CppRunner) Label() string {
	return "C++23"
}

func (runner *CppRunner) Entrypoint() string {
	return "cpp-runner"
}

func (runner *CppRunner) Run(params models.RunnerParams) (models.RunnerResult, error) {
	serverTiming := runners.ServerTiming{}

	// Create temporary directory
	serverTiming.Start("tempdir")
	dir, err := os.MkdirTemp("", "runner-cpp-*")
	serverTiming.End("tempdir")

	if err != nil {
		return models.RunnerResult{ServerTiming: serverTiming.String()}, err
	}
	defer os.RemoveAll(dir)

	// Write source code to file
	serverTiming.Start("writesource")
	sourceFilePath, _ := filepath.Abs(path.Join(dir, "main.cpp"))
	err = os.WriteFile(sourceFilePath, []byte(params.SourceCode), 0644)
	serverTiming.End("writesource")

	if err != nil {
		return models.RunnerResult{ServerTiming: serverTiming.String()}, err
	}

	// Compile
	serverTiming.Start("compile")
	execFilePath, _ := filepath.Abs(path.Join(dir, "main"))
	compileCmd := exec.Command("g++-12", sourceFilePath, "-o", execFilePath, "-O2", "-std=gnu++2b", "-Wall", "-mtune=native", "-march=native", "-fconstexpr-depth=2147483647", "-fconstexpr-loop-limit=2147483647", "-fconstexpr-ops-limit=2147483647")
	output, err := compileCmd.CombinedOutput()
	serverTiming.End("compile")

	if err != nil {
		return models.RunnerResult{
			RunResponse: models.RunResponse{
				Status:   common.RunResultCompileError,
				ExitCode: -1,
				Stderr:   string(output),
			},
			ServerTiming: serverTiming.String(),
		}, nil
	}

	// Run
	serverTiming.Start("run")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	runCmd := exec.CommandContext(ctx, execFilePath)
	runCmd.Stdin = strings.NewReader(params.Stdin)
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	runCmd.Stdout = stdout
	runCmd.Stderr = stderr
	err = runCmd.Run()
	serverTiming.End("run")

	exitCode := runCmd.ProcessState.ExitCode()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			return models.RunnerResult{ServerTiming: serverTiming.String()}, err
		}
	}

	usedTime := runCmd.ProcessState.UserTime() + runCmd.ProcessState.SystemTime()

	return models.RunnerResult{
		RunResponse: models.RunResponse{
			Status:   common.RunResultSuccess,
			ExitCode: exitCode,
			Time:     float64(usedTime) / float64(time.Millisecond),
			Memory:   0, // Memory measurement is not implemented
			Stdout:   stdout.String(),
			Stderr:   stderr.String(),
		},
		ServerTiming: serverTiming.String(),
	}, nil

}

// for Codeforces
type GnuRunner struct{ CppRunner }

func (runner *GnuRunner) Language() string {
	return "GNU C++23 (gcc 12)"
}

func main() {
	runners.Register(&GnuRunner{})

	runners.Start(&CppRunner{})
}
