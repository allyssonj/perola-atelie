package auth

import (
	"context"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
)

// Principal é quem fez a requisição: o usuário, a sessão e o que ele pode.
type Principal struct {
	User    dbgen.User
	Session dbgen.Session
	Access  Access
}

// Restricted diz se a sessão só pode configurar o 2FA.
func (p Principal) Restricted() bool { return p.Session.Restricted }

type principalKey struct{}

// WithPrincipal guarda o Principal no contexto da requisição.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom devolve o Principal da requisição. ok é false em rotas sem sessão.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}
