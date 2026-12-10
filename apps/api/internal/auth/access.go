package auth

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
)

// Access é o que um usuário pode fazer: a união das suas roles ativas.
type Access struct {
	Roles        []dbgen.Role
	Permissions  []string
	IsSuperAdmin bool
	// Require2FA: alguma role ativa exige 2FA.
	Require2FA bool
}

// CanSignIn: sem nenhuma role ativa a pessoa não entra.
func (a Access) CanSignIn() bool { return len(a.Roles) > 0 }

// Can diz se o acesso inclui a permission. O super admin passa em tudo.
func (a Access) Can(permission string) bool {
	return a.IsSuperAdmin || slices.Contains(a.Permissions, permission)
}

// LoadAccess lê do banco, a cada requisição: mudar role ou permission vale na hora.
func LoadAccess(ctx context.Context, q *dbgen.Queries, userID uuid.UUID) (Access, error) {
	var a Access
	roles, err := q.ListActiveRolesOfUser(ctx, userID)
	if err != nil {
		return a, fmt.Errorf("auth: ler roles: %w", err)
	}
	a.Roles = roles
	for _, r := range roles {
		a.Require2FA = a.Require2FA || r.Require2fa
		a.IsSuperAdmin = a.IsSuperAdmin || r.Slug == rbac.SuperAdmin
	}
	if a.IsSuperAdmin {
		a.Permissions, err = q.ListPermissionSlugs(ctx)
	} else {
		a.Permissions, err = q.ListEffectivePermissions(ctx, userID)
	}
	if err != nil {
		return a, fmt.Errorf("auth: ler permissions: %w", err)
	}
	return a, nil
}
