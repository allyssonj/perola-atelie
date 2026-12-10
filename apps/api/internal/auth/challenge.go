package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
)

// Desafio do 2FA: depois de e-mail e senha corretos, o login devolve um id
// aleatório que vale 5 minutos e 5 tentativas. Fica no Valkey: se for perdido,
// a pessoa só digita a senha de novo.
const (
	challengeTTL         = 5 * time.Minute
	challengeMaxAttempts = 5
)

// ErrChallengeInvalid: desafio inexistente, expirado ou sem tentativas.
var ErrChallengeInvalid = errors.New("auth: desafio inválido")

// Challenges guarda os desafios de segundo fator.
type Challenges interface {
	// Create abre um desafio para o usuário e devolve o id.
	Create(ctx context.Context, userID uuid.UUID) (string, error)
	// Attempt registra uma tentativa e devolve o usuário do desafio. Depois de
	// 5 tentativas o desafio some. Sucesso: chame Done para encerrá-lo.
	Attempt(ctx context.Context, id string) (uuid.UUID, error)
	// Done encerra o desafio (login concluído).
	Done(ctx context.Context, id string) error
}

// ValkeyChallenges implementa Challenges no Valkey.
type ValkeyChallenges struct {
	client valkey.Client
	prefix string
}

// NewValkeyChallenges cria o armazenamento. prefix isola o ambiente (ex.: "perola:auth").
func NewValkeyChallenges(client valkey.Client, prefix string) *ValkeyChallenges {
	return &ValkeyChallenges{client: client, prefix: prefix}
}

func (c *ValkeyChallenges) key(id string) string      { return c.prefix + ":2fa:" + id }
func (c *ValkeyChallenges) attempts(id string) string { return c.prefix + ":2fa-attempts:" + id }

// Create implementa Challenges.
func (c *ValkeyChallenges) Create(ctx context.Context, userID uuid.UUID) (string, error) {
	id, _, err := crypto.NewToken()
	if err != nil {
		return "", err
	}
	err = c.client.Do(ctx, c.client.B().Set().Key(c.key(id)).Value(userID.String()).Ex(challengeTTL).Build()).Error()
	if err != nil {
		return "", fmt.Errorf("auth: criar desafio: %w", err)
	}
	return id, nil
}

// Attempt implementa Challenges.
func (c *ValkeyChallenges) Attempt(ctx context.Context, id string) (uuid.UUID, error) {
	if id == "" || len(id) > 128 {
		return uuid.Nil, ErrChallengeInvalid
	}

	// Conta a tentativa ANTES de ler: tentativas em paralelo não furam o limite.
	n, err := c.client.Do(ctx, c.client.B().Incr().Key(c.attempts(id)).Build()).AsInt64()
	if err != nil {
		return uuid.Nil, fmt.Errorf("auth: contar tentativa: %w", err)
	}
	if n == 1 {
		_ = c.client.Do(ctx, c.client.B().Expire().Key(c.attempts(id)).Seconds(int64(challengeTTL/time.Second)).Build()).Error()
	}
	if n > challengeMaxAttempts {
		_ = c.Done(ctx, id)
		return uuid.Nil, ErrChallengeInvalid
	}

	raw, err := c.client.Do(ctx, c.client.B().Get().Key(c.key(id)).Build()).ToString()
	if valkey.IsValkeyNil(err) {
		return uuid.Nil, ErrChallengeInvalid
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("auth: ler desafio: %w", err)
	}
	userID, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, ErrChallengeInvalid
	}
	return userID, nil
}

// Done implementa Challenges.
func (c *ValkeyChallenges) Done(ctx context.Context, id string) error {
	if err := c.client.Do(ctx, c.client.B().Del().Key(c.key(id), c.attempts(id)).Build()).Error(); err != nil {
		return fmt.Errorf("auth: encerrar desafio: %w", err)
	}
	return nil
}
