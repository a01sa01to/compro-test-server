package main

const (
	ModeList = "list"
	ModeRun  = "run"

	// Compiler Names
	CompilerNameCpp = "C++23 (gcc 15)"

	// Run Result
	RunResultSuccess       = "success"
	RunResultCompileError  = "compileError"
	RunResultInternalError = "internalError"
)

var CompilerNameList = []string{
	CompilerNameCpp,
}
