package core

import (
	"context"
)

// Runner is the interface implemented by all test runners.
type Runner interface {
	Name() string
	Supports(id string) bool
	Execute(ctx context.Context, in RunInput) (RunOutput, error)
}

// RunInput represents the command to be executed by a runner.
type RunInput struct {
	Cmd []string
}

// RunOutput contains the result of a runner execution.
type RunOutput struct {
	Name     string  `json:"name"`
	Passed   bool    `json:"passed"`
	Stdout   string  `json:"stdout"`
	Stderr   string  `json:"stderr"`
	Coverage float64 `json:"coverage"`
}

var registeredRunners []Runner

// RegisterRunner registers a Runner implementation. Typically called from an init() in the runner package.
func RegisterRunner(r Runner) {
	registeredRunners = append(registeredRunners, r)
}

// RegisteredRunners returns the currently registered runners.
func RegisteredRunners() []Runner {
	return registeredRunners
}
