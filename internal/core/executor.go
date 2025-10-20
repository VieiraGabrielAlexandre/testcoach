package core

import (
	"context"
	"errors"
	"github.com/VieiraGabrielAlexandre/testcoach/internal/config"
)

// Options define configurações opcionais para execução (ex: modo CI)
type Options struct {
	CI bool
}

// ExecuteAll roda todos os targets e agrega os resultados
func ExecuteAll(ctx context.Context, targets []config.Target, opt Options) (Report, error) {
	var rep Report
	if len(targets) == 0 {
		return rep, errors.New("nenhum target encontrado")
	}

	for _, t := range targets {
		r := SelectRunner(t.Runner)
		if r == nil {
			return rep, errors.New("runners não suportado: " + t.Runner)
		}

		out, err := r.Execute(ctx, RunInput{Cmd: t.Cmd})
		if err != nil {
			out.Passed = false
			out.Stderr += "\n" + err.Error()
		}
		out.Name = t.Name

		// aplica gate de coverage
		if int(out.Coverage+0.5) < t.CoverageMin {
			out.Passed = false
		}

		rep.Targets = append(rep.Targets, out)
	}

	// considera o relatório como Passed apenas se todos passaram
	rep.Passed = true
	for _, t := range rep.Targets {
		if !t.Passed {
			rep.Passed = false
			break
		}
	}
	return rep, nil
}
