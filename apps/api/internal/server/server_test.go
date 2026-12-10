package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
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

// requiredVars devolve as variáveis obrigatórias além das de infraestrutura.
func requiredVars(t *testing.T, mail testenv.MailpitInfo) map[string]string {
	t.Helper()

	return map[string]string{
		"INTERNAL_TOKEN":    token,
		"IP_HASH_SECRET":    "dev-ip-hash-secret-0123456789abcdef0123",
		"ENCRYPTION_KEY":    config.ExampleEncryptionKey,
		"ADMIN_URL":         "http://localhost:3200",
		"ARGON2_MEMORY_KIB": "8192",
		"ARGON2_TIME":       "1",
		"SMTP_HOST":         mail.Host,
		"SMTP_PORT":         strconv.Itoa(mail.SMTPPort),
		"SMTP_TLS":          "none",
		"MAIL_FROM":         "Pérola Ateliê <site@perolaatelie.com.br>",
		"CONTACT_NOTIFY_TO": "contato@perolaatelie.com.br",
	}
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
	mail := testenv.Mailpit(t)
	vars := requiredVars(t, mail)
	vars["APP_ENV"] = "test"
	vars["HTTP_ADDR"] = freeAddr(t)
	vars["DATABASE_URL"] = testenv.Postgres(t)
	vars["VALKEY_URL"] = testenv.Valkey(t)
	vars["SHUTDOWN_TIMEOUT"] = "5s"
	cfg, err := config.LoadFrom(vars)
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

	checkContactFlow(t, base, mail)
	checkAuthWiring(t, base)

	// Desligamento gracioso. O cliente pode ter aberto uma conexão reserva sem uso, que o
	// Shutdown só considera ociosa após 5 s (o mesmo SHUTDOWN_TIMEOUT daqui).
	http.DefaultClient.CloseIdleConnections()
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

// A autenticação está montada de ponta a ponta: sem token interno 401, rota de
// sessão sem sessão 401, login com credenciais desconhecidas 401 genérico.
func checkAuthWiring(t *testing.T, base string) {
	t.Helper()

	do := func(method, path, body string, headers map[string]string) int {
		req, err := http.NewRequestWithContext(t.Context(), method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	internal := map[string]string{"X-Internal-Token": token, "X-Forwarded-For": "198.51.100.88"}
	const login = `{"email":"ninguem@exemplo.com","password":"qualquer-senha-123"}`

	if code := do(http.MethodPost, "/v1/auth/login", login, nil); code != http.StatusUnauthorized {
		t.Errorf("login sem token interno = %d", code)
	}
	if code := do(http.MethodPost, "/v1/auth/login", login, internal); code != http.StatusUnauthorized {
		t.Errorf("login desconhecido = %d", code)
	}
	if code := do(http.MethodGet, "/v1/auth/me", "", internal); code != http.StatusUnauthorized {
		t.Errorf("me sem sessão = %d", code)
	}
	withBadSession := map[string]string{"X-Internal-Token": token, "Authorization": "Bearer nao-existe"}
	if code := do(http.MethodGet, "/v1/auth/me", "", withBadSession); code != http.StatusUnauthorized {
		t.Errorf("me com sessão inválida = %d", code)
	}
}

// Fluxo completo: POST → banco → fila → e-mail no Mailpit.
func checkContactFlow(t *testing.T, base string, mail testenv.MailpitInfo) {
	t.Helper()

	post := func(headers map[string]string, body string) (int, []byte) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/v1/contact-messages", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, out
	}
	const valid = `{"name":"Maria Silva","phone":"(93) 99999-0000","interest":"kit","message":"Quero 4 kits para presente.","consent":true,"consentTextVersion":"2026-12-10"}`

	if code, _ := post(nil, valid); code != http.StatusUnauthorized {
		t.Errorf("POST sem token = %d", code)
	}
	auth := map[string]string{"X-Internal-Token": token, "X-Forwarded-For": "198.51.100.77"}

	code, body := post(auth, `{"name":"M","phone":"1","interest":"kit","message":"x","consent":false,"consentTextVersion":"v1"}`)
	if code != http.StatusUnprocessableEntity {
		t.Errorf("POST inválido = %d %s", code, body)
	}

	code, body = post(auth, valid)
	if code != http.StatusCreated {
		t.Fatalf("POST válido = %d %s", code, body)
	}
	var created apigen.ContactMessageCreated
	if err := json.Unmarshal(body, &created); err != nil || created.Id.String() == "" {
		t.Errorf("resposta = %s (%v)", body, err)
	}

	deadline := time.Now().Add(20 * time.Second)
	for {
		resp, err := http.Get(mail.APIURL + "/api/v1/messages")
		if err == nil {
			data, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if strings.Contains(string(data), "Maria") {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("o e-mail de aviso não chegou ao Mailpit")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestRun_failsFastWithoutDependencies(t *testing.T) {
	t.Parallel()

	vars := requiredVars(t, testenv.MailpitInfo{Host: "127.0.0.1", SMTPPort: 1})
	vars["HTTP_ADDR"] = freeAddr(t)
	vars["DATABASE_URL"] = "postgres://perola:perola@127.0.0.1:1/perola?connect_timeout=1"
	vars["VALKEY_URL"] = "valkey://127.0.0.1:1"
	cfg, err := config.LoadFrom(vars)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if err := server.Run(ctx, cfg, slog.New(slog.DiscardHandler)); err == nil {
		t.Error("esperava erro sem banco")
	}
}
