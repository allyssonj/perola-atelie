package httpx

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// HeaderRequestID é o cabeçalho que carrega o identificador da requisição.
const HeaderRequestID = "X-Request-ID"

type ctxKey int

const (
	requestIDKey ctxKey = iota
	clientIPKey
	trustedKey
	userAgentKey
)

// RequestIDMiddleware garante um request_id em toda requisição. Aproveita o que
// veio de um chamador interno confiável (se bem formado); senão gera um UUID v7.
// Precisa rodar depois de TrustedProxy.
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := ""
		if IsTrusted(r.Context()) {
			id = sanitizeRequestID(r.Header.Get(HeaderRequestID))
		}
		if id == "" {
			id = newRequestID()
		}

		w.Header().Set(HeaderRequestID, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

// RequestID devolve o identificador da requisição ("" fora de uma requisição).
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

func newRequestID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}

// sanitizeRequestID aceita só letras, dígitos, hífen e sublinhado (até 64):
// o valor vai para logs e respostas, então nada de quebra de linha ou aspas.
func sanitizeRequestID(s string) string {
	if s == "" || len(s) > 64 {
		return ""
	}
	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return ""
		}
	}
	return s
}
