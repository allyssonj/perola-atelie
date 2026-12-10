package contact

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/jobs"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/ratelimit"
)

// Limites do formulário, por IP. Mensagem legítima é rara: 5 em 10 minutos já
// cobre quem erra e reenvia; 20 por dia barra quem insiste.
var rateRules = []ratelimit.Rule{
	{Name: "contact:10m", Limit: 5, Window: 10 * time.Minute},
	{Name: "contact:24h", Limit: 20, Window: 24 * time.Hour},
}

// RateLimitedError: muitas mensagens do mesmo IP (429).
type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string { return "contact: limite de mensagens excedido" }

// Limiter é o que o Service usa do limitador de taxa.
type Limiter interface {
	Allow(ctx context.Context, key string, rules ...ratelimit.Rule) (ratelimit.Decision, error)
}

// Created é o resultado de uma mensagem recebida.
type Created struct {
	ID        uuid.UUID
	CreatedAt time.Time
}

// ServiceOptions reúne as dependências do Service.
type ServiceOptions struct {
	Pool    *pgxpool.Pool
	Store   *Store
	Limiter Limiter
	Jobs    jobs.Enqueuer
	// IPHashKey é a chave do HMAC que anonimiza o IP (LGPD).
	IPHashKey []byte
	Logger    *slog.Logger
	// Now é injetável nos testes.
	Now func() time.Time
}

// Service reúne as regras de negócio do formulário de contato.
type Service struct {
	opts ServiceOptions
}

// NewService cria o Service.
func NewService(opts ServiceOptions) *Service {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Service{opts: opts}
}

// Create aplica o limite por IP, valida, grava e enfileira o aviso por e-mail
// (gravação e fila na mesma transação). Devolve *ValidationError ou *RateLimitedError
// quando a mensagem não pode ser aceita.
func (s *Service) Create(ctx context.Context, in Input, ip string) (Created, error) {
	// O limite vem antes da validação: tentativas inválidas também contam.
	if ip != "" {
		decision, err := s.opts.Limiter.Allow(ctx, ip, rateRules...)
		switch {
		case err != nil:
			// Sem Valkey a mensagem de um cliente não pode se perder: segue sem limite e avisa.
			s.opts.Logger.WarnContext(ctx, "limite de taxa indisponível, seguindo sem limite", "error", err)
		case !decision.Allowed:
			return Created{}, &RateLimitedError{RetryAfter: decision.RetryAfter}
		}
	}

	clean, err := in.Validate()
	if err != nil {
		return Created{}, err
	}

	var created Created
	err = database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		now := s.opts.Now().UTC()
		row, err := s.opts.Store.insert(ctx, tx, insertParams{
			Clean:     clean,
			ConsentAt: now,
			IPHash:    s.hashIP(ip),
		})
		if err != nil {
			return err
		}

		if _, err := s.opts.Jobs.InsertTx(ctx, tx, NotifyArgs{MessageID: row.ID}, nil); err != nil {
			return fmt.Errorf("contact: enfileirar aviso: %w", err)
		}
		created = Created{ID: row.ID, CreatedAt: row.CreatedAt}
		return nil
	})
	if err != nil {
		return Created{}, err
	}
	return created, nil
}

// hashIP devolve o HMAC-SHA256 do IP (nunca o IP), ou nil sem IP.
func (s *Service) hashIP(ip string) []byte {
	if ip == "" || len(s.opts.IPHashKey) == 0 {
		return nil
	}
	mac := hmac.New(sha256.New, s.opts.IPHashKey)
	mac.Write([]byte(ip))
	return mac.Sum(nil)
}

// IsClientError diz se o erro é culpa de quem enviou (validação ou limite).
func IsClientError(err error) bool {
	var v *ValidationError
	var r *RateLimitedError
	return errors.As(err, &v) || errors.As(err, &r)
}
