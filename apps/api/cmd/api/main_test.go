package main

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
)

func runCmd(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()

	var out, errb bytes.Buffer
	code = run(t.Context(), args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestRun_usage(t *testing.T) {
	t.Parallel()

	if code, _, stderr := runCmd(t); code != 2 || !strings.Contains(stderr, "Uso: api") {
		t.Errorf("sem argumentos: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr := runCmd(t, "voar"); code != 2 || !strings.Contains(stderr, "desconhecido") {
		t.Errorf("comando desconhecido: code=%d stderr=%q", code, stderr)
	}
	if code, stdout, _ := runCmd(t, "help"); code != 0 || !strings.Contains(stdout, "migrate") {
		t.Errorf("help: code=%d stdout=%q", code, stdout)
	}
	if code, stdout, _ := runCmd(t, "version"); code != 0 || strings.TrimSpace(stdout) != "dev" {
		t.Errorf("version: code=%d stdout=%q", code, stdout)
	}
}

func TestMigrate_withoutDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	code, _, stderr := runCmd(t, "migrate")
	if code != 1 || !strings.Contains(stderr, "DATABASE_URL") {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
}

func TestMigrate_commands(t *testing.T) {
	// Banco vazio de verdade: o modelo já vem migrado, então usamos o Down/Up para exercitar.
	t.Setenv("DATABASE_URL", testenv.Postgres(t))

	if code, stdout, stderr := runCmd(t, "migrate", "status"); code != 0 || !strings.Contains(stdout, "00001_foundation.sql") || !strings.Contains(stdout, "aplicada em") {
		t.Fatalf("status: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if code, stdout, _ := runCmd(t, "migrate"); code != 0 || !strings.Contains(stdout, "já está atualizado") {
		t.Fatalf("up sem pendências: code=%d stdout=%q", code, stdout)
	}
	if code, stdout, _ := runCmd(t, "migrate", "down"); code != 0 || !strings.Contains(stdout, "desfeita") {
		t.Fatalf("down: code=%d stdout=%q", code, stdout)
	}
	if code, stdout, _ := runCmd(t, "migrate", "up"); code != 0 || !strings.Contains(stdout, "aplicadas") {
		t.Fatalf("up: code=%d stdout=%q", code, stdout)
	}
	if code, _, stderr := runCmd(t, "migrate", "sideways"); code != 1 || !strings.Contains(stderr, "desconhecida") {
		t.Fatalf("ação inválida: code=%d stderr=%q", code, stderr)
	}
}

func TestServe_invalidConfig(t *testing.T) {
	t.Setenv("INTERNAL_TOKEN", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("VALKEY_URL", "")
	t.Setenv("IP_HASH_SECRET", "dev-ip-hash-secret-0123456789abcdef0123")
	t.Setenv("ENCRYPTION_KEY", config.ExampleEncryptionKey)
	t.Setenv("ADMIN_URL", "http://localhost:3200")
	t.Setenv("SMTP_HOST", "127.0.0.1")
	t.Setenv("MAIL_FROM", "site@perolaatelie.com.br")
	t.Setenv("CONTACT_NOTIFY_TO", "contato@perolaatelie.com.br")

	code, _, stderr := runCmd(t, "serve")
	if code != 1 || !strings.Contains(stderr, "INTERNAL_TOKEN") {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
}

func TestHealthcheck(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv.Listener = l
	srv.Start()
	t.Cleanup(srv.Close)

	t.Setenv("HTTP_ADDR", l.Addr().String())
	if code, _, stderr := runCmd(t, "healthcheck"); code != 0 {
		t.Errorf("servidor saudável: code=%d stderr=%q", code, stderr)
	}

	srv.Close()
	if code, _, _ := runCmd(t, "healthcheck"); code != 1 {
		t.Errorf("servidor fora do ar: code=%d", code)
	}
}

func TestSeed_requiresNameAndEmail(t *testing.T) {
	t.Setenv("SEED_SUPER_ADMIN_NAME", "")
	t.Setenv("SEED_SUPER_ADMIN_EMAIL", "")

	code, _, stderr := runCmd(t, "seed")
	if code != 1 || !strings.Contains(stderr, "SEED_SUPER_ADMIN_EMAIL") {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
}

func TestAdminCommand_usage(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{{"admin"}, {"admin", "voar"}, {"admin", "reset-access"}, {"admin", "reset-access", "a@b.com", "extra"}} {
		if code, _, stderr := runCmd(t, args...); code != 1 || !strings.Contains(stderr, "uso: api admin reset-access") {
			t.Errorf("%v: code=%d stderr=%q", args, code, stderr)
		}
	}
}

// seed e reset-access ponta a ponta contra um banco real.
func TestSeedAndResetAccess_endToEnd(t *testing.T) {
	mail := testenv.Mailpit(t)
	vars := map[string]string{
		"INTERNAL_TOKEN":         "token-interno-de-teste-0123456789abcdef",
		"DATABASE_URL":           testenv.Postgres(t),
		"VALKEY_URL":             testenv.Valkey(t),
		"IP_HASH_SECRET":         "dev-ip-hash-secret-0123456789abcdef0123",
		"ENCRYPTION_KEY":         config.ExampleEncryptionKey,
		"ADMIN_URL":              "http://localhost:3200",
		"SMTP_HOST":              mail.Host,
		"SMTP_PORT":              strconv.Itoa(mail.SMTPPort),
		"SMTP_TLS":               "none",
		"MAIL_FROM":              "site@perolaatelie.com.br",
		"CONTACT_NOTIFY_TO":      "contato@perolaatelie.com.br",
		"ARGON2_MEMORY_KIB":      "8192",
		"ARGON2_TIME":            "1",
		"SEED_SUPER_ADMIN_NAME":  "Dona Pérola",
		"SEED_SUPER_ADMIN_EMAIL": "dona@perolaatelie.com.br",
	}
	// As variáveis secretas são removidas do ambiente depois de lidas (`unset`),
	// então cada execução do comando as recoloca, como um processo novo.
	run := func(args ...string) (int, string, string) {
		for k, v := range vars {
			t.Setenv(k, v)
		}
		return runCmd(t, args...)
	}

	code, stdout, stderr := run("seed")
	if code != 0 || !strings.Contains(stdout, "criado para dona@perolaatelie.com.br") || !strings.Contains(stdout, "http://localhost:3200/convite?token=") {
		t.Fatalf("seed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Reexecutar é seguro: conta pendente recebe um novo convite.
	code, stdout, stderr = run("seed")
	if code != 0 || !strings.Contains(stdout, "reenviado para") {
		t.Errorf("seed repetido: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = run("admin", "reset-access", "dona@perolaatelie.com.br")
	if code != 0 || !strings.Contains(stdout, "2FA desligado") || !strings.Contains(stdout, "/convite?token=") {
		t.Errorf("reset-access (pendente): code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if code, _, stderr := run("admin", "reset-access", "ninguem@exemplo.com"); code != 1 || stderr == "" {
		t.Errorf("reset-access desconhecido: code=%d stderr=%q", code, stderr)
	}
}
