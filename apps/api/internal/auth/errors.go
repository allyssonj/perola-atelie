// Package auth reúne o acesso da equipe ao painel: login, sessão, senha, 2FA,
// convite e recuperação de acesso.
package auth

import (
	"errors"
	"time"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

var (
	// ErrInvalidCredentials: e-mail, senha ou código errados. É a mesma resposta
	// para conta inexistente, inativa ou bloqueada (não revela qual).
	ErrInvalidCredentials = errors.New("auth: credenciais inválidas")
	// ErrUnauthenticated: sessão ausente, expirada ou revogada.
	ErrUnauthenticated = errors.New("auth: sessão inválida")
	// ErrNotFound: o registro não existe (ou não pertence ao usuário).
	ErrNotFound = errors.New("auth: não encontrado")
)

// ValidationError: dados inválidos (422), com os erros por campo.
type ValidationError struct {
	Errors []httpx.FieldError
}

func (e *ValidationError) Error() string { return "auth: dados inválidos" }

func fieldError(field, code, message string) *ValidationError {
	return &ValidationError{Errors: []httpx.FieldError{{Field: field, Code: code, Message: message}}}
}

// ConflictError: a operação não vale no estado atual (409).
type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string { return "auth: " + e.Message }

// RateLimitedError: limite de tentativas estourado (429).
type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string { return "auth: limite de tentativas excedido" }

// httpxFieldError é o erro de campo do formato 422 da API.
type httpxFieldError = httpx.FieldError
