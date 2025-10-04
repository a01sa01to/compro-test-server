package main

const (
	ModeList = "list"
	ModeRun  = "run"

	// Compiler Names
	CompilerNameCpp  = "C++23"
	CompilerNamePy   = "Python3"
	CompilerNameRust = "Rust"
	CompilerNameDc   = "dc"

	// Run Result
	RunResultSuccess       = "success"
	RunResultCompileError  = "compileError"
	RunResultInternalError = "internalError"
)

var CompilerNameList = []string{
	CompilerNameCpp,
	CompilerNamePy,
	CompilerNameRust,
	CompilerNameDc,
}
