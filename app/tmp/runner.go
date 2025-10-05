package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func cppRunner(params RunnerParams) (RunnerResult, error) {
	serverTiming := []string{}
	start := time.Now()

	// Create temporary directory
	dir, err := os.MkdirTemp("", "runner-cpp-*")
	if err != nil {
		return RunnerResult{}, err
	}
	defer os.RemoveAll(dir)
	serverTiming = append(serverTiming, "tempdir;dur="+fmt.Sprint(time.Since(start).Milliseconds()))
	start = time.Now()

	// Write source code to file
	sourceFilePath, _ := filepath.Abs(path.Join(dir, "main.cpp"))
	err = os.WriteFile(sourceFilePath, []byte(params.SourceCode), 0644)
	if err != nil {
		return RunnerResult{}, err
	}
	serverTiming = append(serverTiming, "writesource;dur="+fmt.Sprint(time.Since(start).Milliseconds()))
	start = time.Now()

	// Compile
	execFilePath, _ := filepath.Abs(path.Join(dir, "main"))
	compileCmd := exec.Command("g++-12", sourceFilePath, "-o", execFilePath, "-O2", "-std=gnu++2b", "-Wall", "-mtune=native", "-march=native", "-fconstexpr-depth=2147483647", "-fconstexpr-loop-limit=2147483647", "-fconstexpr-ops-limit=2147483647")
	output, err := compileCmd.CombinedOutput()
	if err != nil {
		return RunnerResult{
			Status:   RunResultCompileError,
			ExitCode: -1,
			Stderr:   string(output),
		}, nil
	}
	serverTiming = append(serverTiming, "compile;dur="+fmt.Sprint(time.Since(start).Milliseconds()))
	start = time.Now()

	// Run
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	runCmd := exec.CommandContext(ctx, execFilePath)
	runCmd.Stdin = strings.NewReader(params.Stdin)
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	runCmd.Stdout = stdout
	runCmd.Stderr = stderr

	err = runCmd.Run()

	exitCode := runCmd.ProcessState.ExitCode()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			return RunnerResult{}, err
		}
	}
	serverTiming = append(serverTiming, "run;dur="+fmt.Sprint(time.Since(start).Milliseconds()))

	return RunnerResult{
		Status:       RunResultSuccess,
		ExitCode:     exitCode,
		Time:         int(runCmd.ProcessState.UserTime().Microseconds() / 1000),
		Memory:       0, // Memory measurement is not implemented
		Stdout:       stdout.String(),
		Stderr:       stderr.String(),
		ServerTiming: strings.Join(serverTiming, ","),
	}, nil
}

func rustRunner(params RunnerParams) (RunnerResult, error) {
	serverTiming := []string{}
	start := time.Now()

	// Create temporary directory
	dir, err := os.MkdirTemp("", "runner-rust-*")
	if err != nil {
		return RunnerResult{}, err
	}
	defer os.RemoveAll(dir)
	serverTiming = append(serverTiming, "tempdir;dur="+fmt.Sprint(time.Since(start).Milliseconds()))
	start = time.Now()

	// Copy prebuilt project template
	templateDir, _ := filepath.Abs(path.Join("templates", "rust"))
	// -a をつけないとタイムスタンプが保持されないのかキャッシュが機能しない
	err = exec.Command("cp", "-ra", templateDir+"/.", dir).Run()
	if err != nil {
		return RunnerResult{}, err
	}
	serverTiming = append(serverTiming, "copytemplate;dur="+fmt.Sprint(time.Since(start).Milliseconds()))
	start = time.Now()

	// Write source code to file
	sourceFilePath, _ := filepath.Abs(path.Join(dir, "src", "main.rs"))
	err = os.WriteFile(sourceFilePath, []byte(params.SourceCode), 0644)
	if err != nil {
		return RunnerResult{}, err
	}
	serverTiming = append(serverTiming, "writesource;dur="+fmt.Sprint(time.Since(start).Milliseconds()))
	start = time.Now()

	// Compile
	compileCmd := exec.Command("cargo", "build", "--release", "--quiet", "--offline")
	compileCmd.Dir = dir
	output, err := compileCmd.CombinedOutput()
	if err != nil {
		return RunnerResult{
			Status:   RunResultCompileError,
			ExitCode: -1,
			Stderr:   string(output),
		}, nil
	}
	serverTiming = append(serverTiming, "compile;dur="+fmt.Sprint(time.Since(start).Milliseconds()))
	start = time.Now()

	// Run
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

	exitCode := runCmd.ProcessState.ExitCode()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			return RunnerResult{}, err
		}
	}
	serverTiming = append(serverTiming, "run;dur="+fmt.Sprint(time.Since(start).Milliseconds()))

	return RunnerResult{
		Status:       RunResultSuccess,
		ExitCode:     exitCode,
		Time:         int(runCmd.ProcessState.UserTime().Microseconds() / 1000),
		Memory:       0, // Memory measurement is not implemented
		Stdout:       stdout.String(),
		Stderr:       stderr.String(),
		ServerTiming: strings.Join(serverTiming, ","),
	}, nil
}
