package users

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/listing"
)

// Handler implementa as operações de usuários.
type Handler struct {
	svc *Service
	q   *dbgen.Queries
}

// NewHandler cria o Handler.
func NewHandler(pool *pgxpool.Pool, inviter Inviter) *Handler {
	return &Handler{svc: NewService(pool, inviter), q: dbgen.New(pool)}
}

func normalized(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func (h *Handler) rolesOf(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]apigen.RoleRef, error) {
	rows, err := h.q.ListRolesOfUsers(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("users: ler roles: %w", err)
	}
	out := map[uuid.UUID][]apigen.RoleRef{}
	for _, id := range ids {
		out[id] = []apigen.RoleRef{}
	}
	for _, r := range rows {
		out[r.UserID] = append(out[r.UserID], apigen.RoleRef{Id: r.ID, Label: r.Label, Slug: r.Slug, Status: apigen.RoleStatus(r.Status)})
	}
	return out, nil
}

// ListUsers: GET /v1/admin/users.
func (h *Handler) ListUsers(ctx context.Context, req apigen.ListUsersRequestObject) (apigen.ListUsersResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "name", "name", "email", "createdAt", "lastLoginAt")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListUsersParams{Status: listing.Optional(in.Status), Q: listing.Pattern(in.Q), Sort: sort}
	if in.RoleId != nil {
		params.RoleID = uuid.NullUUID{UUID: *in.RoleId, Valid: true}
	}
	if in.TwoFactor != nil {
		params.TwoFactor = pgtype.Bool{Bool: *in.TwoFactor, Valid: true}
	}

	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListUsersRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return h.q.ListUsers(ctx, params)
	}, func(r dbgen.ListUsersRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("users: listar: %w", err)
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	roles, err := h.rolesOf(ctx, ids)
	if err != nil {
		return nil, err
	}

	out := apigen.ListUsers200JSONResponse{Data: make([]apigen.UserSummary, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.UserSummary{
			Id: r.ID, Name: r.Name, Email: r.Email, Status: apigen.UserStatus(r.Status),
			TwoFactorEnabled: r.TotpEnabledAt != nil, LastLoginAt: utcPtr(r.LastLoginAt),
			CreatedAt: r.CreatedAt.UTC(), Roles: roles[r.ID],
		})
	}
	return out, nil
}

func (h *Handler) detail(ctx context.Context, id uuid.UUID) (apigen.UserDetail, error) {
	var out apigen.UserDetail
	u, err := h.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, httpx.NotFound("Usuário não encontrado.")
	}
	if err != nil {
		return out, fmt.Errorf("users: ler: %w", err)
	}
	roles, err := h.rolesOf(ctx, []uuid.UUID{id})
	if err != nil {
		return out, err
	}
	active, err := h.q.ListActiveRolesOfUser(ctx, id)
	if err != nil {
		return out, fmt.Errorf("users: ler roles ativas: %w", err)
	}
	sessions, err := h.q.ListActiveSessions(ctx, dbgen.ListActiveSessionsParams{UserID: id, Now: time.Now().UTC()})
	if err != nil {
		return out, fmt.Errorf("users: ler sessões: %w", err)
	}

	out = apigen.UserDetail{
		Id: u.ID, Name: u.Name, Email: u.Email, Status: apigen.UserStatus(u.Status),
		TwoFactorEnabled: u.TotpEnabledAt != nil, LastLoginAt: utcPtr(u.LastLoginAt),
		CreatedAt: u.CreatedAt.UTC(), Roles: roles[id], ActiveSessions: len(sessions),
	}
	for _, r := range active {
		out.TwoFactorRequired = out.TwoFactorRequired || r.Require2fa
	}
	if u.CreatedBy.Valid {
		creator, err := h.q.GetUserByID(ctx, u.CreatedBy.UUID)
		switch {
		case err == nil:
			out.CreatedByName = &creator.Name
		case !errors.Is(err, pgx.ErrNoRows):
			return out, fmt.Errorf("users: ler quem criou: %w", err)
		}
	}
	return out, nil
}

// GetUser: GET /v1/admin/users/{id}.
func (h *Handler) GetUser(ctx context.Context, req apigen.GetUserRequestObject) (apigen.GetUserResponseObject, error) {
	out, err := h.detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.GetUser200JSONResponse(out), nil
}

// CreateUser: POST /v1/admin/users.
func (h *Handler) CreateUser(ctx context.Context, req apigen.CreateUserRequestObject) (apigen.CreateUserResponseObject, error) {
	id, err := h.svc.Create(ctx, Input{Name: req.Body.Name, Email: req.Body.Email, RoleIDs: req.Body.RoleIds})
	if err != nil {
		return nil, err
	}
	out, err := h.detail(ctx, id)
	if err != nil {
		return nil, err
	}
	return apigen.CreateUser201JSONResponse(out), nil
}

// UpdateUser: PUT /v1/admin/users/{id}.
func (h *Handler) UpdateUser(ctx context.Context, req apigen.UpdateUserRequestObject) (apigen.UpdateUserResponseObject, error) {
	b := req.Body
	if err := h.svc.Update(ctx, req.Id, Input{Name: b.Name, Email: b.Email, RoleIDs: b.RoleIds, Active: b.Active}); err != nil {
		return nil, err
	}
	out, err := h.detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateUser200JSONResponse(out), nil
}

// DeleteUser: DELETE /v1/admin/users/{id}.
func (h *Handler) DeleteUser(ctx context.Context, req apigen.DeleteUserRequestObject) (apigen.DeleteUserResponseObject, error) {
	if err := h.svc.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return apigen.DeleteUser204Response{}, nil
}

// ResendUserInvite: POST /v1/admin/users/{id}/invite.
func (h *Handler) ResendUserInvite(ctx context.Context, req apigen.ResendUserInviteRequestObject) (apigen.ResendUserInviteResponseObject, error) {
	if err := h.svc.ResendInvite(ctx, req.Id); err != nil {
		return nil, err
	}
	return apigen.ResendUserInvite204Response{}, nil
}

// ResetUserTwoFactor: POST /v1/admin/users/{id}/reset-2fa.
func (h *Handler) ResetUserTwoFactor(ctx context.Context, req apigen.ResetUserTwoFactorRequestObject) (apigen.ResetUserTwoFactorResponseObject, error) {
	if err := h.svc.ResetTwoFactor(ctx, req.Id); err != nil {
		return nil, err
	}
	return apigen.ResetUserTwoFactor204Response{}, nil
}

// RevokeUserSessions: DELETE /v1/admin/users/{id}/sessions.
func (h *Handler) RevokeUserSessions(ctx context.Context, req apigen.RevokeUserSessionsRequestObject) (apigen.RevokeUserSessionsResponseObject, error) {
	if err := h.svc.RevokeSessions(ctx, req.Id); err != nil {
		return nil, err
	}
	return apigen.RevokeUserSessions204Response{}, nil
}
