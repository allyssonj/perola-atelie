package auth

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
)

// SeedResult é o resultado de `api seed`.
type SeedResult struct {
	// Created é true quando a conta foi criada agora.
	Created bool
	// InviteURL é o link do convite (72 h). Vazio se a conta já estava ativa.
	InviteURL string
	User      dbgen.User
}

// Seed garante o super admin. A conta nasce como convite pendente: ninguém
// digita (nem vê) uma senha inicial. Roda quantas vezes quiser:
//   - conta nova → cria e emite o convite;
//   - conta pendente → emite um convite novo (o anterior deixa de valer);
//   - conta ativa → não faz nada.
//
// O convite também vai por e-mail (pela fila, enviado quando o servidor está no ar)
// e o link é devolvido para o terminal.
func (s *Service) Seed(ctx context.Context, name, email, adminURL string) (SeedResult, error) {
	name, email, invalid := CheckIdentity(name, email)
	if len(invalid) > 0 {
		return SeedResult{}, fmt.Errorf("super admin inválido (%s): %s", invalid[0].Field, invalid[0].Message)
	}

	var result SeedResult
	err := database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		roleID, err := q.LockRoleBySlug(ctx, rbac.SuperAdmin)
		if err != nil {
			return fmt.Errorf("buscar a role super-admin (rode `api migrate up`): %w", err)
		}

		user, err := q.GetUserByEmailForUpdate(ctx, email)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			user, err = q.CreateUser(ctx, dbgen.CreateUserParams{Name: name, Email: email, Status: StatusPending})
			if err != nil {
				return fmt.Errorf("criar super admin: %w", err)
			}
			if err := q.InsertUserRoles(ctx, dbgen.InsertUserRolesParams{UserID: user.ID, RoleIds: []uuid.UUID{roleID}}); err != nil {
				return fmt.Errorf("atribuir a role: %w", err)
			}
			result.Created = true
			if err := audit.Record(ctx, tx, audit.Entry{Action: "admin.seed", EntityType: "user", EntityID: user.ID}); err != nil {
				return err
			}
		case err != nil:
			return fmt.Errorf("buscar usuário: %w", err)
		default:
			access, err := LoadAccess(ctx, q, user.ID)
			if err != nil {
				return err
			}
			if !access.IsSuperAdmin {
				return fmt.Errorf("já existe um usuário %q que não é super admin", email)
			}
			if user.Status == StatusActive {
				result.User = user
				return nil
			}
		}

		token, err := s.issueToken(ctx, tx, user, TokenInvite, inviteTTL, ClientMeta{})
		if err != nil {
			return err
		}
		if err := s.enqueueEmail(ctx, tx, EmailInvite, user.ID, token); err != nil {
			return err
		}
		result.User = user
		result.InviteURL = tokenURL(adminURL, "/convite", token)
		return nil
	})
	return result, err
}

// ResetAccessResult é o resultado de `api admin reset-access`.
type ResetAccessResult struct {
	User dbgen.User
	// LinkURL define a senha: convite (conta pendente) ou redefinição (30 min).
	LinkURL string
	// Invite diz que o link é um convite.
	Invite bool
	// IsSuperAdmin: o 2FA será exigido de novo no próximo login.
	IsSuperAdmin bool
}

// ResetAccess é a saída de emergência do super admin: quem tem acesso ao
// terminal do servidor recupera a conta mesmo sem e-mail ou 2FA. Desliga o 2FA
// (será exigido de novo no próximo login), apaga os códigos de recuperação,
// limpa o bloqueio, encerra todas as sessões e imprime um link de nova senha.
// Nada vai por e-mail.
func (s *Service) ResetAccess(ctx context.Context, email, adminURL string) (ResetAccessResult, error) {
	email = normalizeEmail(email)

	var result ResetAccessResult
	err := database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		now := s.now()

		user, err := q.GetUserByEmailForUpdate(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("não existe usuário com o e-mail %q", email)
		}
		if err != nil {
			return fmt.Errorf("buscar usuário: %w", err)
		}
		if user.Status == StatusInactive {
			return errors.New("a conta está inativa; reative-a antes de recuperar o acesso")
		}

		access, err := LoadAccess(ctx, q, user.ID)
		if err != nil {
			return err
		}
		if err := q.DisableTOTP(ctx, user.ID); err != nil {
			return fmt.Errorf("desligar 2FA: %w", err)
		}
		if err := q.DeleteRecoveryCodes(ctx, user.ID); err != nil {
			return fmt.Errorf("apagar códigos de recuperação: %w", err)
		}
		if err := q.RegisterLoginSuccess(ctx, dbgen.RegisterLoginSuccessParams{ID: user.ID, Now: user.LastLoginAt}); err != nil {
			return fmt.Errorf("limpar bloqueio: %w", err)
		}
		if err := q.RevokeUserSessions(ctx, dbgen.RevokeUserSessionsParams{UserID: user.ID, Now: &now}); err != nil {
			return fmt.Errorf("encerrar sessões: %w", err)
		}

		kind, ttl, path := TokenPasswordReset, passwordResetTTL, "/redefinir-senha"
		if user.Status == StatusPending {
			kind, ttl, path = TokenInvite, inviteTTL, "/convite"
			result.Invite = true
		}
		token, err := s.issueToken(ctx, tx, user, kind, ttl, ClientMeta{})
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{Action: "admin.reset_access", EntityType: "user", EntityID: user.ID}); err != nil {
			return err
		}
		result.User = user
		result.IsSuperAdmin = access.IsSuperAdmin
		result.LinkURL = tokenURL(adminURL, path, token)
		return nil
	})
	return result, err
}

func tokenURL(adminURL, path, token string) string {
	return strings.TrimRight(adminURL, "/") + path + "?token=" + url.QueryEscape(token)
}
