// Package retention apaga ou anonimiza os dados pessoais que passaram do prazo.
package retention

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
)

// Prazos. O das mensagens está na política de privacidade do site; o dos acessos
// da equipe, na tela Minha conta.
const (
	messageMonths = 12
	accessDays    = 30
)

// Args é a tarefa diária de retenção.
type Args struct{}

// Kind identifica a tarefa na fila.
func (Args) Kind() string { return "retention" }

// Worker aplica os prazos.
type Worker struct {
	river.WorkerDefaults[Args]
	DB     dbgen.DBTX
	Logger *slog.Logger
}

// Work anonimiza as mensagens arquivadas antigas e apaga sessões e tokens vencidos.
func (w *Worker) Work(ctx context.Context, _ *river.Job[Args]) error {
	q := dbgen.New(w.DB)
	now := time.Now()

	messages, err := q.AnonymizeArchivedContactMessages(ctx, now.AddDate(0, -messageMonths, 0))
	if err != nil {
		return fmt.Errorf("retention: anonimizar mensagens: %w", err)
	}
	old := now.AddDate(0, 0, -accessDays)
	sessions, err := q.DeleteStaleSessions(ctx, old)
	if err != nil {
		return fmt.Errorf("retention: apagar sessões: %w", err)
	}
	tokens, err := q.DeleteStaleUserTokens(ctx, old)
	if err != nil {
		return fmt.Errorf("retention: apagar tokens: %w", err)
	}
	w.Logger.InfoContext(ctx, "retenção aplicada", "messages", messages, "sessions", sessions, "tokens", tokens)
	return nil
}

// PeriodicJobs agenda a retenção uma vez por dia e na subida da API.
func PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour),
			func() (river.JobArgs, *river.InsertOpts) { return Args{}, nil },
			&river.PeriodicJobOpts{RunOnStart: true}),
	}
}
