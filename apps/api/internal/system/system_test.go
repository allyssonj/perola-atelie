package system_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/system"
)

type pinger struct {
	err   error
	block bool
}

func (p pinger) Ping(ctx context.Context) error {
	if p.block {
		<-ctx.Done()
		return ctx.Err()
	}
	return p.err
}

type clock struct {
	at  time.Time
	err error
}

func (c clock) ServerTime(context.Context) (time.Time, error) { return c.at, c.err }

func newHandler(db, cache system.Pinger, c system.Clock) *system.Handler {
	return system.New(system.Options{
		Environment: "test",
		Version:     "9.9.9",
		Database:    db,
		Cache:       cache,
		Clock:       c,
		Logger:      slog.New(slog.DiscardHandler),
	})
}

func TestGetHealthz(t *testing.T) {
	t.Parallel()

	// Não depende de ninguém: nem as dependências nem o relógio são consultados.
	h := newHandler(pinger{err: errors.New("fora")}, pinger{err: errors.New("fora")}, clock{})

	resp, err := h.GetHealthz(t.Context(), apigen.GetHealthzRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := resp.(apigen.GetHealthz200JSONResponse); !ok || got.Status != apigen.HealthStatusOk {
		t.Errorf("resposta = %#v", resp)
	}
}

func TestGetReadyz(t *testing.T) {
	t.Parallel()

	down := errors.New("conexão recusada")

	tests := []struct {
		name       string
		db, cache  pinger
		wantOK     bool
		wantStatus apigen.ReadinessStatus
		wantDB     apigen.CheckResult
		wantCache  apigen.CheckResult
	}{
		{"tudo no ar", pinger{}, pinger{}, true, apigen.ReadinessStatusOk, apigen.CheckResultOk, apigen.CheckResultOk},
		{"banco fora", pinger{err: down}, pinger{}, false, apigen.ReadinessStatusUnavailable, apigen.CheckResultFail, apigen.CheckResultOk},
		{"cache fora", pinger{}, pinger{err: down}, false, apigen.ReadinessStatusUnavailable, apigen.CheckResultOk, apigen.CheckResultFail},
		{"os dois fora", pinger{err: down}, pinger{err: down}, false, apigen.ReadinessStatusUnavailable, apigen.CheckResultFail, apigen.CheckResultFail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := newHandler(tt.db, tt.cache, clock{})
			resp, err := h.GetReadyz(t.Context(), apigen.GetReadyzRequestObject{})
			if err != nil {
				t.Fatal(err)
			}

			var got apigen.Readiness
			switch r := resp.(type) {
			case apigen.GetReadyz200JSONResponse:
				if !tt.wantOK {
					t.Fatal("esperava 503")
				}
				got = apigen.Readiness(r)
			case apigen.GetReadyz503JSONResponse:
				if tt.wantOK {
					t.Fatal("esperava 200")
				}
				got = apigen.Readiness(r)
			default:
				t.Fatalf("tipo inesperado %T", resp)
			}

			if got.Status != tt.wantStatus || got.Checks.Database != tt.wantDB || got.Checks.Cache != tt.wantCache {
				t.Errorf("resposta = %+v", got)
			}
		})
	}
}

func TestGetReadyz_timeout(t *testing.T) {
	t.Parallel()

	h := newHandler(pinger{block: true}, pinger{}, clock{})

	start := time.Now()
	resp, err := h.GetReadyz(t.Context(), apigen.GetReadyzRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Errorf("demorou %v: a verificação deveria ter limite de ~2s", elapsed)
	}
	if got, ok := resp.(apigen.GetReadyz503JSONResponse); !ok || got.Checks.Database != apigen.CheckResultFail {
		t.Errorf("resposta = %#v", resp)
	}
}

func TestGetReadyz_shuttingDown(t *testing.T) {
	t.Parallel()

	h := newHandler(pinger{}, pinger{}, clock{})
	h.BeginShutdown()

	resp, err := h.GetReadyz(t.Context(), apigen.GetReadyzRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	got, ok := resp.(apigen.GetReadyz503JSONResponse)
	if !ok || got.Status != apigen.ReadinessStatusShuttingDown {
		t.Fatalf("resposta = %#v", resp)
	}
	if got.Checks.Database != apigen.CheckResultSkipped || got.Checks.Cache != apigen.CheckResultSkipped {
		t.Errorf("checks = %+v", got.Checks)
	}
}

func TestGetStatus(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 12, 10, 9, 30, 0, 0, time.FixedZone("BRT", -3*3600))

	t.Run("sucesso em UTC", func(t *testing.T) {
		t.Parallel()

		h := newHandler(pinger{}, pinger{}, clock{at: at})
		resp, err := h.GetStatus(t.Context(), apigen.GetStatusRequestObject{})
		if err != nil {
			t.Fatal(err)
		}
		got, ok := resp.(apigen.GetStatus200JSONResponse)
		if !ok {
			t.Fatalf("tipo %T", resp)
		}
		if got.Environment != "test" || got.Version != "9.9.9" || got.Status != apigen.StatusStatusOk {
			t.Errorf("resposta = %+v", got)
		}
		if !got.ServerTime.Equal(at) || got.ServerTime.Location() != time.UTC {
			t.Errorf("serverTime = %v", got.ServerTime)
		}
	})

	t.Run("erro do banco sobe para a borda", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("banco caiu")
		h := newHandler(pinger{}, pinger{}, clock{err: boom})
		if _, err := h.GetStatus(t.Context(), apigen.GetStatusRequestObject{}); !errors.Is(err, boom) {
			t.Errorf("err = %v", err)
		}
	})
}
