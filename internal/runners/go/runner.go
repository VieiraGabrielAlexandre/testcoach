package _go

import (
	"bytes"
	"context"
	"github.com/VieiraGabrielAlexandre/testcoach/internal/core"
	"os/exec"
)

// Register this runner on package init
func init() {
	core.RegisterRunner(GoRunner{})
}

// internal/runners/go/runners.go
type GoRunner struct{}

func (GoRunner) Name() string            { return "go" }
func (GoRunner) Supports(id string) bool { return id == "go" }

func (GoRunner) Execute(ctx context.Context, in core.RunInput) (core.RunOutput, error) {
	cmd := exec.CommandContext(ctx, in.Cmd[0], in.Cmd[1:]...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	coverage := core.ParseGoCover("coverage.out") // retorna 0 se não existir
	return core.RunOutput{
		Passed:   err == nil,
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Coverage: coverage,
	}, nil
}
