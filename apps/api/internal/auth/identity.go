package auth

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

// CheckIdentity limpa e valida nome e e-mail de uma conta do painel.
func CheckIdentity(name, email string) (string, string, []httpx.FieldError) {
	var errs validate.Errors
	name = validate.CleanLine(name)
	email = normalizeEmail(email)

	if n := utf8.RuneCountInString(name); n < 2 || n > 80 {
		errs.Add("name", validate.CodeInvalid, "O nome precisa ter de 2 a 80 caracteres.")
	}
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email || len(email) > 254 || strings.ContainsAny(email, " <>") {
		errs.Add("email", validate.CodeInvalidEm, "Informe um e-mail válido.")
	}
	return name, email, errs.List()
}

// Invite emite um convite de 72 h (o anterior deixa de valer) e enfileira o
// e-mail na transação recebida.
func (s *Service) Invite(ctx context.Context, tx pgx.Tx, user dbgen.User, meta ClientMeta) error {
	token, err := s.issueToken(ctx, tx, user, TokenInvite, inviteTTL, meta)
	if err != nil {
		return err
	}
	return s.enqueueEmail(ctx, tx, EmailInvite, user.ID, token)
}
