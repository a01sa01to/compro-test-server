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

type RustRunner struct{}

func (runner *RustRunner) Language() string {
	return "Rust (rustc 1.89.0)"
}

func (runner *RustRunner) CompilerName() string {
	return "rust"
}

func (runner *RustRunner) Label() string {
	return "Rust (rustc 1.89.0)"
}

func (runner *RustRunner) Entrypoint() string {
	return "rust-runner"
}

func (runner *RustRunner) Run(params models.RunnerParams) (models.RunnerResult, error) {
	serverTiming := runners.ServerTiming{}

	// Create temporary directory
	serverTiming.Start("tempdir")
	dir, err := os.MkdirTemp("", "runner-rust-*")
	serverTiming.End("tempdir")

	if err != nil {
		return models.RunnerResult{ServerTiming: serverTiming.String()}, err
	}
	defer os.RemoveAll(dir)

	// Copy prebuilt project template
	serverTiming.Start("copytemplate")
	templateDir := "/templates/rust"
	// 時間短縮のために main 以外はハードリンクを使う
	err = exec.Command("cp", "-al", templateDir+"/.", dir).Run()
	if err != nil {
		return models.RunnerResult{ServerTiming: serverTiming.String()}, err
	}
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(path, "main") {
			err = os.Remove(path)
			if err != nil {
				return err
			}
		}
		return nil
	})
	serverTiming.End("copytemplate")
	if err != nil {
		return models.RunnerResult{ServerTiming: serverTiming.String()}, err
	}

	// Write source code to file
	serverTiming.Start("writesource")
	sourceFilePath, _ := filepath.Abs(path.Join(dir, "src", "main.rs"))
	err = os.WriteFile(sourceFilePath, []byte(params.SourceCode), 0644)
	serverTiming.End("writesource")

	if err != nil {
		return models.RunnerResult{ServerTiming: serverTiming.String()}, err
	}

	// Compile
	serverTiming.Start("compile")
	compileCmd := exec.Command("cargo", "build", "--release", "--quiet", "--offline")
	compileCmd.Dir = dir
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
	execFilePath, _ := filepath.Abs(path.Join(dir, "target", "release", "main"))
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

func main() {
	runners.Start(&RustRunner{})
}
