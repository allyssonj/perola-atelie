// Package users cuida da equipe do painel: convite, edição, desativação,
// exclusão e recuperação de acesso. Só o super admin chega aqui.
package users

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
)

// Inviter é o que o Service usa do pacote auth.
type Inviter interface {
	Invite(ctx context.Context, tx pgx.Tx, user dbgen.User, meta auth.ClientMeta) error
}

// Input são os dados de um usuário vindos do painel.
type Input struct {
	Name    string
	Email   string
	RoleIDs []uuid.UUID
	// Active só vale na edição: falso desativa a conta.
	Active bool
}

// Service reúne as regras de usuários.
type Service struct {
	pool    *pgxpool.Pool
	inviter Inviter
}

// NewService cria o Service.
func NewService(pool *pgxpool.Pool, inviter Inviter) *Service {
	return &Service{pool: pool, inviter: inviter}
}

var errSelf = httpx.Conflict("Esta ação não vale para a sua própria conta. Use “Minha conta” ou peça a outro super admin.")

var errLastSuperAdmin = httpx.Conflict("Este é o único super admin ativo. Crie ou ative outro antes.")

func (in Input) clean() (Input, error) {
	name, email, errs := auth.CheckIdentity(in.Name, in.Email)
	in.Name, in.Email = name, email
	slices.SortFunc(in.RoleIDs, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	in.RoleIDs = slices.Compact(in.RoleIDs)
	if len(in.RoleIDs) == 0 {
		errs = append(errs, httpx.FieldError{Field: "roleIds", Code: "required", Message: "Escolha ao menos uma role."})
	}
	if len(errs) > 0 {
		return in, &httpx.Error{Status: 422, Fields: errs}
	}
	return in, nil
}

// checkRoles confere que as roles existem e devolve se `super-admin` está entre elas.
// A trava na role serializa tudo o que mexe no conjunto de super admins.
func checkRoles(ctx context.Context, q *dbgen.Queries, ids []uuid.UUID) (superID uuid.UUID, wantsSuper bool, err error) {
	superID, err = q.LockRoleBySlug(ctx, rbac.SuperAdmin)
	if err != nil {
		return superID, false, fmt.Errorf("users: travar role: %w", err)
	}
	n, err := q.CountRolesByIDs(ctx, ids)
	if err != nil {
		return superID, false, fmt.Errorf("users: conferir roles: %w", err)
	}
	if n != int64(len(ids)) {
		return superID, false, httpx.Invalid("roleIds", "invalid", "Há uma role que não existe mais.")
	}
	wantsSuper = slices.Contains(ids, superID)
	// Defesa em profundidade: só super admin atribui super-admin.
	if p, ok := auth.PrincipalFrom(ctx); wantsSuper && (!ok || !p.Access.IsSuperAdmin) {
		return superID, true, httpx.Forbidden("Só o super admin atribui a role Super admin.")
	}
	return superID, wantsSuper, nil
}

func actorID(ctx context.Context) uuid.UUID {
	p, _ := auth.PrincipalFrom(ctx)
	return p.User.ID
}

func emailError(err error) error {
	if database.IsUniqueViolation(err) {
		return httpx.Taken("email", "Já existe um usuário com este e-mail.")
	}
	return fmt.Errorf("users: gravar usuário: %w", err)
}

func lockUser(ctx context.Context, q *dbgen.Queries, id uuid.UUID) (dbgen.User, error) {
	user, err := q.GetUserForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return user, httpx.NotFound("Usuário não encontrado.")
	}
	if err != nil {
		return user, fmt.Errorf("users: ler usuário: %w", err)
	}
	return user, nil
}

func roleSlugs(ctx context.Context, q *dbgen.Queries, id uuid.UUID) ([]string, error) {
	rows, err := q.ListRolesOfUsers(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, fmt.Errorf("users: ler roles: %w", err)
	}
	slugs := make([]string, 0, len(rows))
	for _, r := range rows {
		slugs = append(slugs, r.Slug)
	}
	slices.Sort(slugs)
	return slugs, nil
}

func snapshot(u dbgen.User, roles []string) map[string]any {
	return map[string]any{"name": u.Name, "email": u.Email, "status": u.Status, "roles": roles}
}

// Create cria a conta pendente e envia o convite, tudo ou nada.
func (s *Service) Create(ctx context.Context, in Input) (uuid.UUID, error) {
	in, err := in.clean()
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		if _, _, err := checkRoles(ctx, q, in.RoleIDs); err != nil {
			return err
		}
		actor := uuid.NullUUID{UUID: actorID(ctx), Valid: actorID(ctx) != uuid.Nil}
		user, err := q.CreateUser(ctx, dbgen.CreateUserParams{Name: in.Name, Email: in.Email, Status: auth.StatusPending, CreatedBy: actor})
		if err != nil {
			return emailError(err)
		}
		id = user.ID
		if err := q.InsertUserRoles(ctx, dbgen.InsertUserRolesParams{UserID: user.ID, RoleIds: in.RoleIDs, AssignedBy: actor}); err != nil {
			return fmt.Errorf("users: atribuir roles: %w", err)
		}
		roles, err := roleSlugs(ctx, q, user.ID)
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{Action: "user.create", EntityType: "user", EntityID: user.ID, Changes: audit.Diff(nil, snapshot(user, roles))}); err != nil {
			return err
		}
		return s.inviter.Invite(ctx, tx, user, auth.ClientMeta{IP: httpx.ClientIP(ctx)})
	})
	return id, err
}

// Update edita nome, e-mail, roles e situação.
func (s *Service) Update(ctx context.Context, id uuid.UUID, in Input) error {
	in, err := in.clean()
	if err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		superID, wantsSuper, err := checkRoles(ctx, q, in.RoleIDs)
		if err != nil {
			return err
		}
		user, err := lockUser(ctx, q, id)
		if err != nil {
			return err
		}
		before, err := roleSlugs(ctx, q, id)
		if err != nil {
			return err
		}
		isSuper := slices.Contains(before, rbac.SuperAdmin)
		self := id == actorID(ctx)
		emailChanged := in.Email != normalized(user.Email)

		if self {
			switch {
			case !in.Active:
				return httpx.Conflict("Você não pode desativar a própria conta.")
			case isSuper && !wantsSuper:
				return httpx.Conflict("Você não pode remover a própria role de super admin.")
			case emailChanged:
				// Trocar o e-mail é trocar o acesso: não vale com uma sessão esquecida aberta.
				return httpx.Conflict("Peça a outro super admin para trocar o seu e-mail.")
			}
		}
		if isSuper && user.Status == auth.StatusActive && (!in.Active || !slices.Contains(in.RoleIDs, superID)) {
			others, err := q.CountOtherActiveSuperAdmins(ctx, id)
			if err != nil {
				return fmt.Errorf("users: contar super admins: %w", err)
			}
			if others == 0 {
				return errLastSuperAdmin
			}
		}

		status := auth.StatusInactive
		if in.Active {
			status = auth.StatusActive
			if user.PasswordHash == nil {
				status = auth.StatusPending
			}
		}
		updated := user
		updated.Name, updated.Email, updated.Status = in.Name, in.Email, status
		if err := q.UpdateUser(ctx, dbgen.UpdateUserParams{ID: id, Name: updated.Name, Email: updated.Email, Status: updated.Status}); err != nil {
			return emailError(err)
		}

		actor := uuid.NullUUID{UUID: actorID(ctx), Valid: actorID(ctx) != uuid.Nil}
		if err := q.DeleteUserRolesNotIn(ctx, dbgen.DeleteUserRolesNotInParams{UserID: id, RoleIds: in.RoleIDs}); err != nil {
			return fmt.Errorf("users: remover roles: %w", err)
		}
		if err := q.InsertUserRoles(ctx, dbgen.InsertUserRolesParams{UserID: id, RoleIds: in.RoleIDs, AssignedBy: actor}); err != nil {
			return fmt.Errorf("users: atribuir roles: %w", err)
		}

		// Desativar ou trocar o e-mail derruba o acesso e os links já enviados.
		if status == auth.StatusInactive || emailChanged {
			if err := q.InvalidateAllUserTokens(ctx, id); err != nil {
				return fmt.Errorf("users: cancelar links: %w", err)
			}
			if err := q.DeleteUserSessions(ctx, id); err != nil {
				return fmt.Errorf("users: encerrar sessões: %w", err)
			}
		}
		if status == auth.StatusPending && (user.Status != auth.StatusPending || emailChanged) {
			if err := s.inviter.Invite(ctx, tx, updated, auth.ClientMeta{IP: httpx.ClientIP(ctx)}); err != nil {
				return err
			}
		}

		after, err := roleSlugs(ctx, q, id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: "user.update", EntityType: "user", EntityID: id,
			Changes: audit.Diff(snapshot(user, before), snapshot(updated, after)),
		})
	})
}

// Delete exclui logicamente e anonimiza (LGPD): sobra o id para a auditoria.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if id == actorID(ctx) {
		return errSelf
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		if _, err := q.LockRoleBySlug(ctx, rbac.SuperAdmin); err != nil {
			return fmt.Errorf("users: travar role: %w", err)
		}
		user, err := lockUser(ctx, q, id)
		if err != nil {
			return err
		}
		roles, err := roleSlugs(ctx, q, id)
		if err != nil {
			return err
		}
		if slices.Contains(roles, rbac.SuperAdmin) && user.Status == auth.StatusActive {
			others, err := q.CountOtherActiveSuperAdmins(ctx, id)
			if err != nil {
				return fmt.Errorf("users: contar super admins: %w", err)
			}
			if others == 0 {
				return errLastSuperAdmin
			}
		}

		for _, step := range []func(context.Context, uuid.UUID) error{
			q.DeleteUserRoles, q.DeleteUserSessions, q.DeleteUserTokens, q.DeleteRecoveryCodes, q.AnonymizeUser,
		} {
			if err := step(ctx, id); err != nil {
				return fmt.Errorf("users: excluir: %w", err)
			}
		}
		if err := q.ScrubAuditPersonalData(ctx, uuid.NullUUID{UUID: id, Valid: true}); err != nil {
			return fmt.Errorf("users: anonimizar auditoria: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "user.delete", EntityType: "user", EntityID: id})
	})
}

// onOther roda uma ação de recuperação de acesso sobre outra pessoa.
func (s *Service) onOther(ctx context.Context, id uuid.UUID, action string, fn func(tx pgx.Tx, q *dbgen.Queries, user dbgen.User) error) error {
	if id == actorID(ctx) {
		return errSelf
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		user, err := lockUser(ctx, q, id)
		if err != nil {
			return err
		}
		if err := fn(tx, q, user); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: action, EntityType: "user", EntityID: id})
	})
}

// ResendInvite manda um convite novo para quem ainda não definiu a senha.
func (s *Service) ResendInvite(ctx context.Context, id uuid.UUID) error {
	return s.onOther(ctx, id, "user.invite_resent", func(tx pgx.Tx, _ *dbgen.Queries, user dbgen.User) error {
		if user.Status != auth.StatusPending {
			return httpx.Conflict("Só contas pendentes recebem convite.")
		}
		return s.inviter.Invite(ctx, tx, user, auth.ClientMeta{IP: httpx.ClientIP(ctx)})
	})
}

// ResetTwoFactor é para quem perdeu o aparelho e os códigos.
func (s *Service) ResetTwoFactor(ctx context.Context, id uuid.UUID) error {
	return s.onOther(ctx, id, "user.2fa_reset", func(_ pgx.Tx, q *dbgen.Queries, user dbgen.User) error {
		if !auth.TwoFactorEnabled(user) {
			return httpx.Conflict("Este usuário não está com o 2FA ligado.")
		}
		for _, step := range []func(context.Context, uuid.UUID) error{q.DisableTOTP, q.DeleteRecoveryCodes, q.DeleteUserSessions} {
			if err := step(ctx, id); err != nil {
				return fmt.Errorf("users: resetar 2FA: %w", err)
			}
		}
		return nil
	})
}

// RevokeSessions encerra todas as sessões de outra pessoa.
func (s *Service) RevokeSessions(ctx context.Context, id uuid.UUID) error {
	return s.onOther(ctx, id, "user.sessions_revoked", func(_ pgx.Tx, q *dbgen.Queries, _ dbgen.User) error {
		if err := q.DeleteUserSessions(ctx, id); err != nil {
			return fmt.Errorf("users: encerrar sessões: %w", err)
		}
		return nil
	})
}
