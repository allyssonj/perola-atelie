package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/listing"
)

// Handler implementa a consulta da auditoria (somente leitura).
type Handler struct {
	q   *dbgen.Queries
	loc *time.Location
}

// NewHandler cria o Handler. loc é o fuso do ateliê, usado no filtro por período.
func NewHandler(pool *pgxpool.Pool, loc *time.Location) *Handler {
	return &Handler{q: dbgen.New(pool), loc: loc}
}

func uuidPtr(id uuid.NullUUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	return &id.UUID
}

// ListAuditLogs: GET /v1/admin/audit-logs.
func (h *Handler) ListAuditLogs(ctx context.Context, req apigen.ListAuditLogsRequestObject) (apigen.ListAuditLogsResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "-createdAt", "createdAt")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListAuditLogsParams{
		Action:     listing.Optional(in.Action),
		EntityType: listing.Optional(in.EntityType),
		Q:          listing.Pattern(in.Q),
		Sort:       sort,
	}
	if in.ActorId != nil {
		params.ActorUserID = nullUUID(*in.ActorId)
	}
	if in.EntityId != nil {
		params.EntityID = nullUUID(*in.EntityId)
	}
	params.FromTime, params.ToTime = listing.Period(in.From, in.To, h.loc)

	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListAuditLogsRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return h.q.ListAuditLogs(ctx, params)
	}, func(r dbgen.ListAuditLogsRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("audit: listar: %w", err)
	}

	out := apigen.ListAuditLogs200JSONResponse{Data: make([]apigen.AuditLog, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.AuditLog{
			Id: r.ID, CreatedAt: r.CreatedAt.UTC(), Action: r.Action, EntityType: r.EntityType,
			EntityId: uuidPtr(r.EntityID), ActorId: uuidPtr(r.ActorUserID), ActorName: r.ActorName,
		})
	}
	return out, nil
}

// GetAuditLog: GET /v1/admin/audit-logs/{id}.
func (h *Handler) GetAuditLog(ctx context.Context, req apigen.GetAuditLogRequestObject) (apigen.GetAuditLogResponseObject, error) {
	r, err := h.q.GetAuditLog(ctx, req.Id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.NotFound("Registro de auditoria não encontrado.")
	}
	if err != nil {
		return nil, fmt.Errorf("audit: ler: %w", err)
	}
	out := apigen.GetAuditLog200JSONResponse{
		Id: r.ID, CreatedAt: r.CreatedAt.UTC(), Action: r.Action, EntityType: r.EntityType,
		EntityId: uuidPtr(r.EntityID), ActorId: uuidPtr(r.ActorUserID), ActorName: r.ActorName,
		UserAgent: r.UserAgent, RequestId: r.RequestID,
	}
	if r.Ip != nil {
		ip := r.Ip.String()
		out.Ip = &ip
	}
	if len(r.Changes) > 0 {
		var changes map[string]any
		if err := json.Unmarshal(r.Changes, &changes); err != nil {
			return nil, fmt.Errorf("audit: ler mudanças: %w", err)
		}
		out.Changes = &changes
	}
	return out, nil
}
