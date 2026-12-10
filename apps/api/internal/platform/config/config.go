// Package config lê e valida as variáveis de ambiente da API.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
	// Embute o banco de fusos horários: a imagem de produção não tem /usr/share/zoneinfo.
	_ "time/tzdata"
)

// Ambientes aceitos em APP_ENV.
const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

// MinSecretLength é o tamanho mínimo dos segredos (INTERNAL_TOKEN, IP_HASH_SECRET).
const MinSecretLength = 32

// Modos de TLS do SMTP (SMTP_TLS).
const (
	SMTPTLSNone     = "none"     // sem criptografia: só para o Mailpit local
	SMTPTLSStartTLS = "starttls" // porta 587
	SMTPTLSImplicit = "tls"      // porta 465
)

// Config reúne tudo o que a API lê do ambiente.
type Config struct {
	Env             string        `env:"APP_ENV" envDefault:"development"`
	HTTPAddr        string        `env:"HTTP_ADDR" envDefault:":8080"`
	Timezone        string        `env:"APP_TIMEZONE" envDefault:"America/Belem"`
	LogLevel        string        `env:"LOG_LEVEL" envDefault:"info"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"20s"`

	// InternalToken autentica os servidores do Next (X-Internal-Token).
	InternalToken string `env:"INTERNAL_TOKEN,required,unset"`

	// IPHashSecret é a chave do HMAC que transforma o IP em hash nas mensagens de contato (LGPD).
	IPHashSecret string `env:"IP_HASH_SECRET,required,unset"`

	DatabaseURL string `env:"DATABASE_URL,required"`
	ValkeyURL   string `env:"VALKEY_URL,required"`

	SMTPHost     string `env:"SMTP_HOST,required"`
	SMTPPort     int    `env:"SMTP_PORT" envDefault:"587"`
	SMTPUser     string `env:"SMTP_USER"`
	SMTPPassword string `env:"SMTP_PASSWORD,unset"`
	// SMTPTLS: none, starttls ou tls.
	SMTPTLS string `env:"SMTP_TLS" envDefault:"starttls"`
	// MailFrom é o remetente dos e-mails do sistema (precisa de SPF/DKIM/DMARC em produção).
	MailFrom string `env:"MAIL_FROM,required"`
	// ContactNotifyTo recebe o aviso de cada mensagem do formulário de contato.
	ContactNotifyTo []string `env:"CONTACT_NOTIFY_TO,required" envSeparator:","`

	// EncryptionKey cifra segredos no banco (TOTP) com AES-256-GCM: 64 caracteres hexadecimais.
	// Trocá-la invalida os 2FA já configurados.
	EncryptionKey string `env:"ENCRYPTION_KEY,required,unset"`

	// Argon2id das senhas. Os padrões seguem a recomendação do plano (64 MiB, 3 iterações).
	Argon2MemoryKiB      uint32 `env:"ARGON2_MEMORY_KIB" envDefault:"65536"`
	Argon2Time           uint32 `env:"ARGON2_TIME" envDefault:"3"`
	Argon2Parallelism    uint8  `env:"ARGON2_PARALLELISM" envDefault:"1"`
	Argon2MaxConcurrency int    `env:"ARGON2_MAX_CONCURRENCY" envDefault:"4"`

	// SessionIdleTTL é o prazo sem uso; SessionAbsoluteTTL, a vida máxima da sessão.
	SessionIdleTTL     time.Duration `env:"SESSION_IDLE_TTL" envDefault:"8h"`
	SessionAbsoluteTTL time.Duration `env:"SESSION_ABSOLUTE_TTL" envDefault:"168h"`

	// AdminURL é o endereço público do painel; entra nos links dos e-mails de convite e de redefinição.
	AdminURL string `env:"ADMIN_URL,required"`
	// TOTPIssuer é o nome que o aplicativo autenticador mostra.
	TOTPIssuer string `env:"TOTP_ISSUER" envDefault:"Pérola Ateliê"`

	// StorageDriver: onde ficam as fotos. disk (dev e testes) ou r2.
	StorageDriver   string `env:"STORAGE_DRIVER" envDefault:"disk"`
	StorageDiskPath string `env:"STORAGE_DISK_PATH" envDefault:"var/media"`
	// MediaPublicURL é o endereço público das fotos (domínio ligado ao bucket).
	MediaPublicURL    string `env:"MEDIA_PUBLIC_URL" envDefault:"http://localhost:8080/media"`
	R2AccountID       string `env:"R2_ACCOUNT_ID"`
	R2Bucket          string `env:"R2_BUCKET"`
	R2AccessKeyID     string `env:"R2_ACCESS_KEY_ID,unset"`
	R2SecretAccessKey string `env:"R2_SECRET_ACCESS_KEY,unset"`

	// WebRevalidateURL é o `/api/revalidate` da landing; vazio não avisa.
	WebRevalidateURL   string `env:"WEB_REVALIDATE_URL"`
	WebRevalidateToken string `env:"WEB_REVALIDATE_TOKEN,unset"`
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

	errs = append(errs, c.validateSecret("INTERNAL_TOKEN", c.InternalToken)...)
	errs = append(errs, c.validateSecret("IP_HASH_SECRET", c.IPHashSecret)...)
	errs = append(errs, c.validateMail()...)
	errs = append(errs, c.validateAuth()...)
	errs = append(errs, c.validateCatalog()...)

	return errors.Join(errs...)
}

func (c Config) validateSecret(name, value string) []error {
	var errs []error
	if len(value) < MinSecretLength {
		errs = append(errs, fmt.Errorf("%s deve ter ao menos %d caracteres", name, MinSecretLength))
	}
	if c.IsProduction() && strings.HasPrefix(value, "dev-") {
		errs = append(errs, fmt.Errorf("%s de exemplo não pode ser usado em produção", name))
	}
	return errs
}

func (c Config) validateMail() []error {
	var errs []error

	if c.SMTPPort < 1 || c.SMTPPort > 65535 {
		errs = append(errs, fmt.Errorf("SMTP_PORT inválida: %d", c.SMTPPort))
	}

	switch c.SMTPTLS {
	case SMTPTLSNone:
		if c.IsProduction() {
			errs = append(errs, errors.New("SMTP_TLS=none não é permitido em produção"))
		}
	case SMTPTLSStartTLS, SMTPTLSImplicit:
	default:
		errs = append(errs, fmt.Errorf("SMTP_TLS deve ser %s, %s ou %s (recebido %q)",
			SMTPTLSNone, SMTPTLSStartTLS, SMTPTLSImplicit, c.SMTPTLS))
	}

	if (c.SMTPUser == "") != (c.SMTPPassword == "") {
		errs = append(errs, errors.New("SMTP_USER e SMTP_PASSWORD devem ser informados juntos"))
	}

	if _, err := parseAddress(c.MailFrom); err != nil {
		errs = append(errs, fmt.Errorf("MAIL_FROM inválido: %w", err))
	}
	for _, to := range c.ContactNotifyTo {
		if _, err := parseAddress(to); err != nil {
			errs = append(errs, fmt.Errorf("CONTACT_NOTIFY_TO inválido (%q): %w", to, err))
		}
	}
	return errs
}

// Drivers de STORAGE_DRIVER.
const (
	StorageDisk = "disk"
	StorageR2   = "r2"
)

func (c Config) validateCatalog() []error {
	var errs []error

	switch c.StorageDriver {
	case StorageDisk:
		if c.IsProduction() {
			errs = append(errs, errors.New("STORAGE_DRIVER=disk não é permitido em produção"))
		}
		if c.StorageDiskPath == "" {
			errs = append(errs, errors.New("STORAGE_DISK_PATH não pode ser vazio"))
		}
	case StorageR2:
		if c.R2AccountID == "" || c.R2Bucket == "" || c.R2AccessKeyID == "" || c.R2SecretAccessKey == "" {
			errs = append(errs, errors.New("STORAGE_DRIVER=r2 exige R2_ACCOUNT_ID, R2_BUCKET, R2_ACCESS_KEY_ID e R2_SECRET_ACCESS_KEY"))
		}
	default:
		errs = append(errs, fmt.Errorf("STORAGE_DRIVER deve ser %s ou %s (recebido %q)", StorageDisk, StorageR2, c.StorageDriver))
	}

	media, err := url.Parse(c.MediaPublicURL)
	switch {
	case err != nil || media.Host == "" || (media.Scheme != "http" && media.Scheme != "https"):
		errs = append(errs, errors.New("MEDIA_PUBLIC_URL inválida (use http:// ou https:// com o host)"))
	case c.IsProduction() && media.Scheme != "https":
		errs = append(errs, errors.New("MEDIA_PUBLIC_URL deve usar https em produção"))
	}

	if c.WebRevalidateURL != "" {
		u, err := url.Parse(c.WebRevalidateURL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			errs = append(errs, errors.New("WEB_REVALIDATE_URL inválida"))
		}
		errs = append(errs, c.validateSecret("WEB_REVALIDATE_TOKEN", c.WebRevalidateToken)...)
	}
	return errs
}

// ExampleEncryptionKey é a chave do .env.example: serve para desenvolvimento e é recusada em produção.
const ExampleEncryptionKey = "0000000000000000000000000000000000000000000000000000000000000000"

func (c Config) validateAuth() []error {
	var errs []error

	if _, err := crypto.ParseKey(c.EncryptionKey); err != nil {
		errs = append(errs, fmt.Errorf("ENCRYPTION_KEY inválida: %w", err))
	} else if c.IsProduction() && c.EncryptionKey == ExampleEncryptionKey {
		errs = append(errs, errors.New("ENCRYPTION_KEY de exemplo não pode ser usada em produção"))
	}

	if c.Argon2Parallelism < 1 || c.Argon2Parallelism > 16 {
		errs = append(errs, errors.New("ARGON2_PARALLELISM deve ficar entre 1 e 16"))
	}
	if c.Argon2MaxConcurrency < 1 {
		errs = append(errs, errors.New("ARGON2_MAX_CONCURRENCY deve ser ao menos 1"))
	}
	if c.Argon2MemoryKiB < 8 || c.Argon2Time < 1 {
		errs = append(errs, errors.New("ARGON2_MEMORY_KIB (mín. 8) e ARGON2_TIME (mín. 1) inválidos"))
	}
	if c.IsProduction() && (c.Argon2MemoryKiB < 19456 || c.Argon2Time < 2) {
		errs = append(errs, errors.New("em produção ARGON2_MEMORY_KIB deve ser >= 19456 e ARGON2_TIME >= 2 (mínimo recomendado pela OWASP)"))
	}

	if c.SessionIdleTTL <= 0 || c.SessionAbsoluteTTL <= 0 {
		errs = append(errs, errors.New("SESSION_IDLE_TTL e SESSION_ABSOLUTE_TTL devem ser positivos"))
	} else if c.SessionIdleTTL > c.SessionAbsoluteTTL {
		errs = append(errs, errors.New("SESSION_IDLE_TTL não pode passar de SESSION_ABSOLUTE_TTL"))
	}

	u, err := url.Parse(c.AdminURL)
	switch {
	case err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https"):
		errs = append(errs, errors.New("ADMIN_URL inválida (use http:// ou https:// com o host)"))
	case c.IsProduction() && u.Scheme != "https":
		errs = append(errs, errors.New("ADMIN_URL deve usar https em produção"))
	}
	return errs
}

func parseAddress(s string) (*mail.Address, error) {
	return mail.ParseAddress(strings.TrimSpace(s))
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
