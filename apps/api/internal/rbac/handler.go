package rbac

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/listing"
)

// Handler implementa as operações de roles e permissions.
type Handler struct {
	svc *Service
	q   *dbgen.Queries
}

// NewHandler cria o Handler.
func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{svc: NewService(pool), q: dbgen.New(pool)}
}

func toPermission(p dbgen.Permission) apigen.Permission {
	return apigen.Permission{
		Id: p.ID, Slug: p.Slug, Label: p.Label, Module: p.Module,
		Description: p.Description, SuperAdminOnly: p.SuperAdminOnly,
	}
}

// ListRoles: GET /v1/admin/roles.
func (h *Handler) ListRoles(ctx context.Context, req apigen.ListRolesRequestObject) (apigen.ListRolesResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "label", "label", "createdAt")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListRolesParams{Status: listing.Optional(in.Status), Q: listing.Pattern(in.Q), Sort: sort}

	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListRolesRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return h.q.ListRoles(ctx, params)
	}, func(r dbgen.ListRolesRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("rbac: listar roles: %w", err)
	}

	out := apigen.ListRoles200JSONResponse{Data: make([]apigen.RoleSummary, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.RoleSummary{
			Id: r.ID, Label: r.Label, Slug: r.Slug, Status: apigen.RoleStatus(r.Status), Description: r.Description,
			IsSystem: r.IsSystem, Require2fa: r.Require2fa, UserCount: r.UserCount, PermissionCount: r.PermissionCount,
		})
	}
	return out, nil
}

func (h *Handler) detail(ctx context.Context, id uuid.UUID) (apigen.RoleDetail, error) {
	var out apigen.RoleDetail
	r, err := h.q.GetRole(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, httpx.NotFound("Role não encontrada.")
	}
	if err != nil {
		return out, fmt.Errorf("rbac: ler role: %w", err)
	}
	perms, err := h.q.ListRolePermissions(ctx, id)
	if err != nil {
		return out, fmt.Errorf("rbac: listar permissions: %w", err)
	}
	users, err := h.q.CountUsersOfRole(ctx, id)
	if err != nil {
		return out, fmt.Errorf("rbac: contar usuários: %w", err)
	}
	out = apigen.RoleDetail{
		Id: r.ID, Label: r.Label, Slug: r.Slug, Status: apigen.RoleStatus(r.Status), Description: r.Description,
		IsSystem: r.IsSystem, Require2fa: r.Require2fa, UserCount: users,
		Permissions: make([]apigen.Permission, 0, len(perms)),
	}
	for _, p := range perms {
		out.Permissions = append(out.Permissions, toPermission(p))
	}
	return out, nil
}

// GetRole: GET /v1/admin/roles/{id}.
func (h *Handler) GetRole(ctx context.Context, req apigen.GetRoleRequestObject) (apigen.GetRoleResponseObject, error) {
	out, err := h.detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.GetRole200JSONResponse(out), nil
}

func toInput(in apigen.RoleInput) Input {
	out := Input{Label: in.Label, Status: string(in.Status), Require2FA: in.Require2fa, PermissionIDs: in.PermissionIds}
	if in.Slug != nil {
		out.Slug = *in.Slug
	}
	if in.Description != nil {
		out.Description = *in.Description
	}
	return out
}

// CreateRole: POST /v1/admin/roles.
func (h *Handler) CreateRole(ctx context.Context, req apigen.CreateRoleRequestObject) (apigen.CreateRoleResponseObject, error) {
	id, err := h.svc.Create(ctx, toInput(*req.Body))
	if err != nil {
		return nil, err
	}
	out, err := h.detail(ctx, id)
	if err != nil {
		return nil, err
	}
	return apigen.CreateRole201JSONResponse(out), nil
}

// UpdateRole: PUT /v1/admin/roles/{id}.
func (h *Handler) UpdateRole(ctx context.Context, req apigen.UpdateRoleRequestObject) (apigen.UpdateRoleResponseObject, error) {
	if err := h.svc.Update(ctx, req.Id, toInput(*req.Body)); err != nil {
		return nil, err
	}
	out, err := h.detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateRole200JSONResponse(out), nil
}

// DeleteRole: DELETE /v1/admin/roles/{id}.
func (h *Handler) DeleteRole(ctx context.Context, req apigen.DeleteRoleRequestObject) (apigen.DeleteRoleResponseObject, error) {
	if err := h.svc.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return apigen.DeleteRole204Response{}, nil
}

// ListPermissions: GET /v1/admin/permissions.
func (h *Handler) ListPermissions(ctx context.Context, req apigen.ListPermissionsRequestObject) (apigen.ListPermissionsResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "module", "module", "label", "slug")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListPermissionsParams{Module: listing.Optional(in.Module), Q: listing.Pattern(in.Q), Sort: sort}

	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListPermissionsRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return h.q.ListPermissions(ctx, params)
	}, func(r dbgen.ListPermissionsRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("rbac: listar permissions: %w", err)
	}

	out := apigen.ListPermissions200JSONResponse{Data: make([]apigen.Permission, 0, len(rows)), Meta: meta}
	for _, p := range rows {
		out.Data = append(out.Data, apigen.Permission{
			Id: p.ID, Slug: p.Slug, Label: p.Label, Module: p.Module,
			Description: p.Description, SuperAdminOnly: p.SuperAdminOnly,
		})
	}
	return out, nil
}

// GetPermission: GET /v1/admin/permissions/{id}.
func (h *Handler) GetPermission(ctx context.Context, req apigen.GetPermissionRequestObject) (apigen.GetPermissionResponseObject, error) {
	p, err := h.q.GetPermission(ctx, req.Id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.NotFound("Permissão não encontrada.")
	}
	if err != nil {
		return nil, fmt.Errorf("rbac: ler permission: %w", err)
	}
	roles, err := h.q.ListRolesWithPermission(ctx, p.ID)
	if err != nil {
		return nil, fmt.Errorf("rbac: listar roles: %w", err)
	}
	out := apigen.GetPermission200JSONResponse{
		Id: p.ID, Slug: p.Slug, Label: p.Label, Module: p.Module, Description: p.Description,
		SuperAdminOnly: p.SuperAdminOnly, Roles: make([]apigen.RoleRef, 0, len(roles)),
	}
	for _, r := range roles {
		out.Roles = append(out.Roles, apigen.RoleRef{Id: r.ID, Label: r.Label, Slug: r.Slug, Status: apigen.RoleStatus(r.Status)})
	}
	return out, nil
}
