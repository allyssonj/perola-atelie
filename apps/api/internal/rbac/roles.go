package rbac

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

// StatusActive é o valor de roles.status que concede acesso.
const StatusActive = "active"

// Input são os dados de uma role, como chegam do painel.
type Input struct {
	Label         string
	Slug          string
	Description   string
	Status        string
	Require2FA    bool
	PermissionIDs []uuid.UUID
}

// Service reúne as regras de roles.
type Service struct {
	pool *pgxpool.Pool
}

// NewService cria o Service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func (in Input) clean() (Input, error) {
	var errs validate.Errors

	in.Label = validate.CleanLine(in.Label)
	if n := utf8.RuneCountInString(in.Label); n < 2 || n > 60 {
		errs.Add("label", validate.CodeInvalid, "O nome precisa ter de 2 a 60 caracteres.")
	}
	in.Description = validate.CleanText(in.Description)
	if utf8.RuneCountInString(in.Description) > 300 {
		errs.Add("description", validate.CodeTooLong, "A descrição pode ter até 300 caracteres.")
	}
	if in.Status != StatusActive && in.Status != "inactive" {
		errs.Add("status", validate.CodeInvalid, "Situação inválida.")
	}
	if source := in.Slug; source != "" {
		in.Slug = Slugify(source)
	} else {
		in.Slug = Slugify(in.Label)
	}
	if in.Slug == "" {
		errs.Add("slug", validate.CodeRequired, "Informe um identificador com letras ou números.")
	}
	slices.SortFunc(in.PermissionIDs, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	in.PermissionIDs = slices.Compact(in.PermissionIDs)

	if errs.Any() {
		return in, &httpx.Error{Status: 422, Fields: errs.List()}
	}
	return in, nil
}

// setPermissions troca os vínculos, recusando permission inexistente, obsoleta ou
// exclusiva do super admin. É isso que garante "só o super admin vê" no modelo.
func setPermissions(ctx context.Context, q *dbgen.Queries, roleID uuid.UUID, ids []uuid.UUID) error {
	n, err := q.CountAssignablePermissions(ctx, ids)
	if err != nil {
		return fmt.Errorf("rbac: conferir permissions: %w", err)
	}
	if n != int64(len(ids)) {
		return httpx.Invalid("permissionIds", validate.CodeNotAllow, "Há permissões que não podem ser atribuídas a uma role.")
	}
	if err := q.DeleteRolePermissions(ctx, roleID); err != nil {
		return fmt.Errorf("rbac: limpar permissions: %w", err)
	}
	if err := q.InsertRolePermissions(ctx, dbgen.InsertRolePermissionsParams{RoleID: roleID, PermissionIds: ids}); err != nil {
		return fmt.Errorf("rbac: gravar permissions: %w", err)
	}
	return nil
}

// snapshot é o retrato da role para a auditoria.
func snapshot(ctx context.Context, q *dbgen.Queries, r dbgen.Role) (map[string]any, error) {
	perms, err := q.ListRolePermissions(ctx, r.ID)
	if err != nil {
		return nil, fmt.Errorf("rbac: listar permissions: %w", err)
	}
	slugs := make([]string, 0, len(perms))
	for _, p := range perms {
		slugs = append(slugs, p.Slug)
	}
	return map[string]any{
		"label": r.Label, "slug": r.Slug, "status": r.Status, "description": r.Description,
		"require2fa": r.Require2fa, "permissions": slugs,
	}, nil
}

func slugConflict(err error) error {
	if database.IsUniqueViolation(err) {
		return httpx.Taken("slug", "Já existe uma role com este identificador.")
	}
	return fmt.Errorf("rbac: gravar role: %w", err)
}

// Create cria uma role.
func (s *Service) Create(ctx context.Context, in Input) (uuid.UUID, error) {
	in, err := in.clean()
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		role, err := q.CreateRole(ctx, dbgen.CreateRoleParams{
			Label: in.Label, Slug: in.Slug, Status: in.Status, Description: in.Description, Require2fa: in.Require2FA,
		})
		if err != nil {
			return slugConflict(err)
		}
		id = role.ID
		if err := setPermissions(ctx, q, role.ID, in.PermissionIDs); err != nil {
			return err
		}
		after, err := snapshot(ctx, q, role)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "role.create", EntityType: "role", EntityID: role.ID, Changes: audit.Diff(nil, after)})
	})
	return id, err
}

func lockRole(ctx context.Context, q *dbgen.Queries, id uuid.UUID) (dbgen.Role, error) {
	role, err := q.GetRoleForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return role, httpx.NotFound("Role não encontrada.")
	}
	if err != nil {
		return role, fmt.Errorf("rbac: ler role: %w", err)
	}
	return role, nil
}

// Update edita uma role. A `super-admin` é intocável; a `admin` mantém o identificador.
func (s *Service) Update(ctx context.Context, id uuid.UUID, in Input) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		role, err := lockRole(ctx, q, id)
		if err != nil {
			return err
		}
		if role.Slug == SuperAdmin {
			return httpx.Conflict("A role Super admin não pode ser editada.")
		}
		if role.IsSystem && in.Slug == "" {
			in.Slug = role.Slug
		}
		in, err := in.clean()
		if err != nil {
			return err
		}
		if role.IsSystem && in.Slug != role.Slug {
			return httpx.Conflict("O identificador de uma role de sistema não muda.")
		}

		before, err := snapshot(ctx, q, role)
		if err != nil {
			return err
		}
		role.Label, role.Slug, role.Status, role.Description, role.Require2fa = in.Label, in.Slug, in.Status, in.Description, in.Require2FA
		if err := q.UpdateRole(ctx, dbgen.UpdateRoleParams{
			ID: id, Label: role.Label, Slug: role.Slug, Status: role.Status, Description: role.Description, Require2fa: role.Require2fa,
		}); err != nil {
			return slugConflict(err)
		}
		if err := setPermissions(ctx, q, id, in.PermissionIDs); err != nil {
			return err
		}
		after, err := snapshot(ctx, q, role)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "role.update", EntityType: "role", EntityID: id, Changes: audit.Diff(before, after)})
	})
}

// Delete exclui (logicamente) uma role que não é de sistema e não está em uso.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		role, err := lockRole(ctx, q, id)
		if err != nil {
			return err
		}
		if role.IsSystem {
			return httpx.Conflict("Roles de sistema não podem ser excluídas.")
		}
		users, err := q.CountUsersOfRole(ctx, id)
		if err != nil {
			return fmt.Errorf("rbac: contar usuários: %w", err)
		}
		if users > 0 {
			return httpx.Conflict(fmt.Sprintf("Esta role está em uso por %d usuário(s). Troque a role deles antes de excluir.", users))
		}
		before, err := snapshot(ctx, q, role)
		if err != nil {
			return err
		}
		if err := q.SoftDeleteRole(ctx, id); err != nil {
			return fmt.Errorf("rbac: excluir role: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "role.delete", EntityType: "role", EntityID: id, Changes: audit.Diff(before, nil)})
	})
}
