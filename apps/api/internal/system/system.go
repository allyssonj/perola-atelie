// Package system implementa as rotas de sonda e de estado do serviço.
package system

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
)

// checkTimeout limita cada verificação de dependência.
const checkTimeout = 2 * time.Second

// Pinger é qualquer dependência que sabe dizer se está viva (pgxpool, Valkey).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Clock devolve a hora do banco de dados (consulta sqlc `ServerTime`).
type Clock interface {
	ServerTime(ctx context.Context) (time.Time, error)
}

// Options reúne as dependências do Handler.
type Options struct {
	Environment string
	Version     string
	Database    Pinger
	Cache       Pinger
	Clock       Clock
	Logger      *slog.Logger
}

// Handler implementa getHealthz, getReadyz e getStatus.
type Handler struct {
	opts         Options
	shuttingDown atomic.Bool
}

// New cria o Handler.
func New(opts Options) *Handler {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Handler{opts: opts}
}

// BeginShutdown faz /readyz passar a responder 503, para que quem roteia o
// tráfego pare de enviar requisições antes de o servidor fechar.
func (h *Handler) BeginShutdown() { h.shuttingDown.Store(true) }

// GetHealthz: o processo está de pé. Não consulta dependências.
func (h *Handler) GetHealthz(context.Context, apigen.GetHealthzRequestObject) (apigen.GetHealthzResponseObject, error) {
	return apigen.GetHealthz200JSONResponse{Status: apigen.HealthStatusOk}, nil
}

// GetReadyz confirma PostgreSQL e Valkey em paralelo.
func (h *Handler) GetReadyz(ctx context.Context, _ apigen.GetReadyzRequestObject) (apigen.GetReadyzResponseObject, error) {
	if h.shuttingDown.Load() {
		return apigen.GetReadyz503JSONResponse{
			Status: apigen.ReadinessStatusShuttingDown,
			Checks: apigen.ReadinessChecks{
				Database: apigen.CheckResultSkipped,
				Cache:    apigen.CheckResultSkipped,
			},
		}, nil
	}

	var (
		wg        sync.WaitGroup
		db, cache apigen.CheckResult
	)
	run := func(name string, p Pinger, out *apigen.CheckResult) {
		defer wg.Done()
		*out = h.check(ctx, name, p)
	}
	wg.Add(2)
	go run("database", h.opts.Database, &db)
	go run("cache", h.opts.Cache, &cache)
	wg.Wait()

	checks := apigen.ReadinessChecks{Database: db, Cache: cache}
	if db == apigen.CheckResultOk && cache == apigen.CheckResultOk {
		return apigen.GetReadyz200JSONResponse{Status: apigen.ReadinessStatusOk, Checks: checks}, nil
	}
	return apigen.GetReadyz503JSONResponse{Status: apigen.ReadinessStatusUnavailable, Checks: checks}, nil
}

func (h *Handler) check(ctx context.Context, name string, p Pinger) apigen.CheckResult {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	if err := p.Ping(ctx); err != nil {
		// O motivo fica só no log: a resposta é pública e não deve revelar a infraestrutura.
		h.opts.Logger.WarnContext(ctx, "dependência indisponível", "dependency", name, "error", err)
		return apigen.CheckResultFail
	}
	return apigen.CheckResultOk
}

// GetStatus confirma credencial interna (exigida pela borda) e banco.
func (h *Handler) GetStatus(ctx context.Context, _ apigen.GetStatusRequestObject) (apigen.GetStatusResponseObject, error) {
	now, err := h.opts.Clock.ServerTime(ctx)
	if err != nil {
		return nil, err
	}
	return apigen.GetStatus200JSONResponse{
		Status:      apigen.StatusStatusOk,
		Environment: h.opts.Environment,
		Version:     h.opts.Version,
		ServerTime:  now.UTC(),
	}, nil
}

var _ apigen.StrictServerInterface = (*Handler)(nil)
