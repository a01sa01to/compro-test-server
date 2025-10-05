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
	Status       string
	ExitCode     int
	Time         int
	Memory       int
	Stdout       string
	Stderr       string
	ServerTiming string
}
