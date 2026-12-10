package config_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
)

const goodToken = "0123456789abcdef0123456789abcdef"

func baseVars() map[string]string {
	return map[string]string{
		"INTERNAL_TOKEN": goodToken,
		"DATABASE_URL":   "postgres://perola:perola@localhost:5432/perola",
		"VALKEY_URL":     "valkey://localhost:6379",
	}
}

func with(overrides map[string]string) map[string]string {
	vars := baseVars()
	for k, v := range overrides {
		vars[k] = v
	}
	return vars
}

func TestLoadFrom_defaults(t *testing.T) {
	t.Parallel()

	cfg, err := config.LoadFrom(baseVars())
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}

	if cfg.Env != config.EnvDevelopment {
		t.Errorf("Env = %q", cfg.Env)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr = %q", cfg.HTTPAddr)
	}
	if cfg.ShutdownTimeout != 20*time.Second {
		t.Errorf("ShutdownTimeout = %v", cfg.ShutdownTimeout)
	}
	if got := cfg.Location().String(); got != "America/Belem" {
		t.Errorf("Location = %q", got)
	}
	if cfg.IsProduction() {
		t.Error("IsProduction = true")
	}
}

func TestLoadFrom_invalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		vars map[string]string
		want string
	}{
		{"sem token", map[string]string{"INTERNAL_TOKEN": ""}, "INTERNAL_TOKEN"},
		{"token curto", map[string]string{"INTERNAL_TOKEN": "curto"}, "ao menos 32"},
		{"ambiente desconhecido", map[string]string{"APP_ENV": "staging"}, "APP_ENV"},
		{"fuso inválido", map[string]string{"APP_TIMEZONE": "Marte/Olympus"}, "APP_TIMEZONE"},
		{"nível de log inválido", map[string]string{"LOG_LEVEL": "barulhento"}, "LOG_LEVEL"},
		{"endereço inválido", map[string]string{"HTTP_ADDR": "sem-porta"}, "HTTP_ADDR"},
		{"timeout inválido", map[string]string{"SHUTDOWN_TIMEOUT": "0s"}, "SHUTDOWN_TIMEOUT"},
		{
			"token de exemplo em produção",
			map[string]string{"APP_ENV": "production", "INTERNAL_TOKEN": "dev-" + strings.Repeat("x", 40)},
			"exemplo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := config.LoadFrom(with(tt.vars))
			if err == nil {
				t.Fatal("esperava erro")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("erro %q não menciona %q", err, tt.want)
			}
		})
	}
}

func TestLoadFrom_missingRequired(t *testing.T) {
	t.Parallel()

	_, err := config.LoadFrom(map[string]string{})
	if err == nil {
		t.Fatal("esperava erro")
	}
	for _, name := range []string{"INTERNAL_TOKEN", "DATABASE_URL", "VALKEY_URL"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("erro %q não menciona %s", err, name)
		}
	}
}

func TestParseLogLevel(t *testing.T) {
	t.Parallel()

	level, err := config.ParseLogLevel("warn")
	if err != nil || level != slog.LevelWarn {
		t.Errorf("ParseLogLevel(warn) = %v, %v", level, err)
	}
	if _, err := config.ParseLogLevel("xyz"); err == nil {
		t.Error("esperava erro para nível inválido")
	}
}
