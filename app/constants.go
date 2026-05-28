package main

const (
	ModeList = "list"
	ModeRun  = "run"

	// Compiler Names
	CompilerNameCpp  = "C++23 (gcc 15)"
	CompilerNameRust = "Rust (rustc 1.89.0)"
	CompilerNamePy   = "Python3"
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
