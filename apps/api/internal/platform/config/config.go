// Package config lê e valida as variáveis de ambiente da API.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	// Embute o banco de fusos horários: a imagem de produção não tem /usr/share/zoneinfo.
	_ "time/tzdata"
)

// Ambientes aceitos em APP_ENV.
const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

// MinInternalTokenLength é o tamanho mínimo do segredo compartilhado com os apps Next.
const MinInternalTokenLength = 32

// Config reúne tudo o que a API lê do ambiente.
type Config struct {
	Env             string        `env:"APP_ENV" envDefault:"development"`
	HTTPAddr        string        `env:"HTTP_ADDR" envDefault:":8080"`
	Timezone        string        `env:"APP_TIMEZONE" envDefault:"America/Belem"`
	LogLevel        string        `env:"LOG_LEVEL" envDefault:"info"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"20s"`

	// InternalToken autentica os servidores do Next (X-Internal-Token).
	InternalToken string `env:"INTERNAL_TOKEN,required,unset"`

	DatabaseURL string `env:"DATABASE_URL,required"`
	ValkeyURL   string `env:"VALKEY_URL,required"`
}

// Load lê o ambiente do processo. Erros de todas as variáveis vêm juntos.
func Load() (Config, error) {
	return parse(env.Options{})
}

// LoadFrom lê de um mapa, para os testes.
func LoadFrom(vars map[string]string) (Config, error) {
	return parse(env.Options{Environment: vars})
}

func parse(opts env.Options) (Config, error) {
	var cfg Config
	if err := env.ParseWithOptions(&cfg, opts); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

func (c Config) validate() error {
	var errs []error

	switch c.Env {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		errs = append(errs, fmt.Errorf("APP_ENV deve ser %s, %s ou %s (recebido %q)",
			EnvDevelopment, EnvTest, EnvProduction, c.Env))
	}

	if _, err := net.ResolveTCPAddr("tcp", c.HTTPAddr); err != nil {
		errs = append(errs, fmt.Errorf("HTTP_ADDR inválido: %w", err))
	}

	if _, err := time.LoadLocation(c.Timezone); err != nil {
		errs = append(errs, fmt.Errorf("APP_TIMEZONE inválido: %w", err))
	}

	if _, err := ParseLogLevel(c.LogLevel); err != nil {
		errs = append(errs, err)
	}

	if c.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("SHUTDOWN_TIMEOUT deve ser positivo"))
	}

	if len(c.InternalToken) < MinInternalTokenLength {
		errs = append(errs, fmt.Errorf("INTERNAL_TOKEN deve ter ao menos %d caracteres", MinInternalTokenLength))
	}
	if c.IsProduction() && strings.HasPrefix(c.InternalToken, "dev-") {
		errs = append(errs, errors.New("INTERNAL_TOKEN de exemplo não pode ser usado em produção"))
	}

	return errors.Join(errs...)
}

// IsProduction diz se a API roda em produção.
func (c Config) IsProduction() bool { return c.Env == EnvProduction }

// Location devolve o fuso do ateliê (já validado em Load).
func (c Config) Location() *time.Location {
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// ParseLogLevel converte "debug", "info", "warn" ou "error".
func ParseLogLevel(s string) (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(s)); err != nil {
		return 0, fmt.Errorf("LOG_LEVEL inválido %q (use debug, info, warn ou error)", s)
	}
	return level, nil
}
