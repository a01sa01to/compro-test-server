package models

type RunnerRegisterRequest struct {
	ListResponseItem
	Entrypoint string `json:"entrypoint"`
	Secret     string `json:"secret"`
}

type RunnerParams struct {
	SourceCode string
	Stdin      string
}

type RunnerResult struct {
	RunResponse
	ServerTiming string
}

type Runner interface {
	Language() string
	CompilerName() string
	Label() string
	Entrypoint() string

	Run(params RunnerParams) (RunnerResult, error)
}
