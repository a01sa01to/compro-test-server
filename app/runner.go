package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func cppRunner(params RunnerParams) (RunResponse, error) {
	// Create temporary directory
	dir, err := os.MkdirTemp("", "runner-cpp-*")
	if err != nil {
		return RunResponse{}, err
	}
	defer os.RemoveAll(dir)

	// Write source code to file
	sourceFilePath, _ := filepath.Abs(path.Join(dir, "main.cpp"))
	err = os.WriteFile(sourceFilePath, []byte(params.SourceCode), 0644)
	if err != nil {
		return RunResponse{}, err
	}

	// Compile
	execFilePath, _ := filepath.Abs(path.Join(dir, "main"))
	compileCmd := exec.Command("g++-12", sourceFilePath, "-o", execFilePath, "-O2", "-std=gnu++2b", "-Wall", "-mtune=native", "-march=native", "-fconstexpr-depth=2147483647", "-fconstexpr-loop-limit=2147483647", "-fconstexpr-ops-limit=2147483647")
	output, err := compileCmd.CombinedOutput()
	if err != nil {
		return RunResponse{
			Status:   RunResultCompileError,
			ExitCode: -1,
			Stderr:   string(output),
		}, nil
	}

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
			return RunResponse{}, err
		}
	}

	return RunResponse{
		Status:   RunResultSuccess,
		ExitCode: exitCode,
		Time:     int(runCmd.ProcessState.UserTime().Microseconds() / 1000),
		Memory:   0, // Memory measurement is not implemented
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
	}, nil
}

func rustRunner(params RunnerParams) (RunResponse, error) {
	// Create temporary directory
	dir, err := os.MkdirTemp("", "runner-rust-*")
	if err != nil {
		return RunResponse{}, err
	}
	defer os.RemoveAll(dir)

	// Copy prebuilt project template
	templateDir, _ := filepath.Abs(path.Join("templates", "rust"))
	// -a をつけないとタイムスタンプが保持されないのかキャッシュが機能しない
	err = exec.Command("cp", "-ra", templateDir+"/.", dir).Run()
	if err != nil {
		return RunResponse{}, err
	}
	log.Println("Template copied to:", dir)

	// Write source code to file
	sourceFilePath, _ := filepath.Abs(path.Join(dir, "src", "main.rs"))
	err = os.WriteFile(sourceFilePath, []byte(params.SourceCode), 0644)
	if err != nil {
		return RunResponse{}, err
	}

	// Compile
	compileCmd := exec.Command("cargo", "build", "--release", "--quiet", "--offline")
	compileCmd.Dir = dir
	output, err := compileCmd.CombinedOutput()
	if err != nil {
		return RunResponse{
			Status:   RunResultCompileError,
			ExitCode: -1,
			Stderr:   string(output),
		}, nil
	}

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
			return RunResponse{}, err
		}
	}

	return RunResponse{
		Status:   RunResultSuccess,
		ExitCode: exitCode,
		Time:     int(runCmd.ProcessState.UserTime().Microseconds() / 1000),
		Memory:   0, // Memory measurement is not implemented
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
	}, nil
}
