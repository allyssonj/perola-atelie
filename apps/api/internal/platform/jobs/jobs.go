// Package jobs configura a fila de tarefas em segundo plano (River), que usa o
// próprio PostgreSQL. A vantagem sobre uma fila em Valkey: a tarefa entra na
// MESMA transação do dado que a originou ("gravou a mensagem" e "vai avisar o
// ateliê" acontecem juntos ou não acontecem).
package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
)

// Client é o cliente do River sobre pgx.
type Client = river.Client[pgx.Tx]

// Enqueuer é o que os módulos precisam para enfileirar dentro de uma transação.
type Enqueuer interface {
	InsertTx(ctx context.Context, tx pgx.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
}

// Options ajusta o cliente. Zero usa o padrão.
type Options struct {
	// MaxWorkers é a quantidade de tarefas simultâneas na fila padrão (padrão 5).
	MaxWorkers int
	// JobTimeout limita cada execução (padrão 1 minuto).
	JobTimeout time.Duration
	// Periodic são as tarefas agendadas.
	Periodic []*river.PeriodicJob
}

// New cria o cliente com os workers registrados. Chame Start para processar.
func New(pool *pgxpool.Pool, workers *river.Workers, logger *slog.Logger, opts Options) (*Client, error) {
	if opts.MaxWorkers <= 0 {
		opts.MaxWorkers = 5
	}
	if opts.JobTimeout <= 0 {
		opts.JobTimeout = time.Minute
	}

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger:       logger,
		Workers:      workers,
		JobTimeout:   opts.JobTimeout,
		PeriodicJobs: opts.Periodic,
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: opts.MaxWorkers},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("jobs: criar cliente: %w", err)
	}
	return client, nil
}

// NewInsertOnly cria um cliente que só enfileira (sem processar). Serve aos
// comandos de terminal (`api seed`): as tarefas ficam na fila e o servidor, ao
// subir, as executa.
func NewInsertOnly(pool *pgxpool.Pool) (*Client, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return nil, fmt.Errorf("jobs: criar cliente: %w", err)
	}
	return client, nil
}
