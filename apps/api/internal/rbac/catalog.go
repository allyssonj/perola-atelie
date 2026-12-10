// Package rbac cuida das roles e permissions: o catálogo (que vem do OpenAPI),
// a sincronização com o banco e o CRUD de roles do painel.
package rbac

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
)

// Slugs das roles de sistema (criadas pela migração).
const (
	SuperAdmin = "super-admin"
	Admin      = "admin"
)

// catalogExtension é a lista de permissions declarada no topo do openapi.yaml.
const catalogExtension = "x-permission-catalog"

// Permission é um item do catálogo.
type Permission struct {
	Slug           string `json:"slug"`
	Label          string `json:"label"`
	Module         string `json:"module"`
	Description    string `json:"description"`
	SuperAdminOnly bool   `json:"superAdminOnly"`
}

// Catalog lê o catálogo do contrato.
func Catalog(spec *openapi3.T) ([]Permission, error) {
	raw, err := json.Marshal(spec.Extensions[catalogExtension])
	if err != nil {
		return nil, fmt.Errorf("rbac: ler %s: %w", catalogExtension, err)
	}
	var list []Permission
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("rbac: ler %s: %w", catalogExtension, err)
	}
	if len(list) == 0 {
		return nil, errors.New("rbac: o OpenAPI não declara " + catalogExtension)
	}
	seen := map[string]bool{}
	for _, p := range list {
		if p.Slug == "" || p.Label == "" || p.Module == "" || seen[p.Slug] {
			return nil, fmt.Errorf("rbac: permission %q incompleta ou repetida", p.Slug)
		}
		seen[p.Slug] = true
	}
	return list, nil
}

// Sync espelha o catálogo na tabela `permissions`. Permission nova (que não seja
// exclusiva do super admin) entra na role `admin`; o que o super admin ajustar
// depois fica como está. A que sai do catálogo vira obsoleta e não concede nada.
func Sync(ctx context.Context, pool *pgxpool.Pool, catalog []Permission) error {
	return database.InTx(ctx, pool, func(tx pgx.Tx) error {
		// Duas instâncias subindo juntas não disputam as mesmas linhas.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext('perola.permissions'))"); err != nil {
			return fmt.Errorf("rbac: travar catálogo: %w", err)
		}
		q := dbgen.New(tx)
		slugs := make([]string, 0, len(catalog))
		for _, p := range catalog {
			slugs = append(slugs, p.Slug)
			row, err := q.UpsertPermission(ctx, dbgen.UpsertPermissionParams{
				Slug: p.Slug, Label: p.Label, Module: p.Module, Description: p.Description, SuperAdminOnly: p.SuperAdminOnly,
			})
			if err != nil {
				return fmt.Errorf("rbac: sincronizar %s: %w", p.Slug, err)
			}
			if row.Created && !p.SuperAdminOnly {
				if err := q.GrantPermissionToRoleSlug(ctx, dbgen.GrantPermissionToRoleSlugParams{PermissionID: row.ID, RoleSlug: Admin}); err != nil {
					return fmt.Errorf("rbac: conceder %s: %w", p.Slug, err)
				}
			}
		}
		if err := q.DeprecatePermissionsNotIn(ctx, slugs); err != nil {
			return fmt.Errorf("rbac: marcar obsoletas: %w", err)
		}
		return nil
	})
}
