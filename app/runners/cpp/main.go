package main

import (
	"github.com/a01sa01to/compro-test-server/common"
	"github.com/a01sa01to/compro-test-server/models"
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
	println("C++ Runner: Run")
	return models.RunnerResult{}, nil
}

func main() {
	common.Start(&CppRunner{})
}
