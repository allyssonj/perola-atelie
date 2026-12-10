package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
	"github.com/allyssonj/perola-atelie/apps/api/internal/server"
)

func freeAddr(t *testing.T) string {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	return addr
}

func get(t *testing.T, url string, headers map[string]string) (int, []byte) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body
}

// Sobe a API de verdade (PostgreSQL e Valkey reais), confere as rotas e o
// desligamento gracioso.
func TestRun_endToEnd(t *testing.T) {
	cfg, err := config.LoadFrom(map[string]string{
		"APP_ENV":          "test",
		"HTTP_ADDR":        freeAddr(t),
		"INTERNAL_TOKEN":   token,
		"DATABASE_URL":     testenv.Postgres(t),
		"VALKEY_URL":       testenv.Valkey(t),
		"SHUTDOWN_TIMEOUT": "5s",
	})
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + cfg.HTTPAddr

	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.Run(ctx, cfg, slog.New(slog.DiscardHandler)) }()

	// Espera ficar pronto.
	deadline := time.Now().Add(20 * time.Second)
	for {
		if time.Now().After(deadline) {
			t.Fatal("a API não ficou pronta a tempo")
		}
		if conn, err := net.DialTimeout("tcp", cfg.HTTPAddr, 200*time.Millisecond); err == nil {
			_ = conn.Close()
			break
		}
		select {
		case err := <-done:
			t.Fatalf("Run terminou antes da hora: %v", err)
		case <-time.After(50 * time.Millisecond):
		}
	}

	code, body := get(t, base+"/readyz", nil)
	if code != http.StatusOK {
		t.Fatalf("/readyz = %d %s", code, body)
	}
	var ready apigen.Readiness
	if err := json.Unmarshal(body, &ready); err != nil || ready.Status != apigen.ReadinessStatusOk {
		t.Errorf("readyz = %+v, %v", ready, err)
	}

	if code, _ := get(t, base+"/healthz", nil); code != http.StatusOK {
		t.Errorf("/healthz = %d", code)
	}

	if code, _ := get(t, base+"/v1/status", nil); code != http.StatusUnauthorized {
		t.Errorf("/v1/status sem token = %d", code)
	}
	code, body = get(t, base+"/v1/status", map[string]string{
		"X-Internal-Token": token,
		"X-Forwarded-For":  "203.0.113.9",
	})
	if code != http.StatusOK {
		t.Fatalf("/v1/status = %d %s", code, body)
	}
	var status apigen.Status
	if err := json.Unmarshal(body, &status); err != nil {
		t.Fatal(err)
	}
	if status.Environment != "test" || time.Since(status.ServerTime) > time.Minute {
		t.Errorf("status = %+v", status)
	}

	// Desligamento gracioso.
	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run devolveu %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a API não desligou")
	}
	if conn, err := net.DialTimeout("tcp", cfg.HTTPAddr, 200*time.Millisecond); err == nil {
		_ = conn.Close()
		t.Error("a porta continua aberta depois do desligamento")
	}
}

func TestRun_failsFastWithoutDependencies(t *testing.T) {
	t.Parallel()

	cfg, err := config.LoadFrom(map[string]string{
		"HTTP_ADDR":      freeAddr(t),
		"INTERNAL_TOKEN": token,
		"DATABASE_URL":   "postgres://perola:perola@127.0.0.1:1/perola?connect_timeout=1",
		"VALKEY_URL":     "valkey://127.0.0.1:1",
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if err := server.Run(ctx, cfg, slog.New(slog.DiscardHandler)); err == nil {
		t.Error("esperava erro sem banco")
	}
}
