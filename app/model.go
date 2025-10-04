// ref: https://github.com/magurofly/atcoder-easy-test/blob/main/v2/docs/LocalRunner.md

package main

// Compiler List Query
type ListQueryRequest struct {
	// mode: list
}

// Run Query
type RunQueryRequest struct {
	// mode: run
	CompilerName string `json:"compilerName"`
	SourceCode   string `json:"sourceCode"`
	Stdin        string `json:"stdin"`
}

// Query
type Query struct {
	Mode string `json:"mode"` // "list" or "run"
	ListQueryRequest
	RunQueryRequest
}

// List Response
type ListResponseItem struct {
	Language     string `json:"language"`
	CompilerName string `json:"compilerName"`
	Label        string `json:"label"`
}

type ListResponse []ListResponseItem

// Run Response
type RunResponse struct {
	Status   string `json:"status"` // "success", "compileError", "internalError"
	ExitCode int    `json:"exitCode,omitempty"`
	Time     int    `json:"time,omitempty"`   // ms
	Memory   int    `json:"memory,omitempty"` // KB
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
}
