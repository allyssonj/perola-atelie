package contact

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/listing"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

const maxNotes = 2000

// AdminHandler implementa o tratamento das mensagens no painel.
type AdminHandler struct {
	pool *pgxpool.Pool
	q    *dbgen.Queries
	loc  *time.Location
}

// NewAdminHandler cria o AdminHandler. loc é o fuso do ateliê (filtro por período).
func NewAdminHandler(pool *pgxpool.Pool, loc *time.Location) *AdminHandler {
	return &AdminHandler{pool: pool, q: dbgen.New(pool), loc: loc}
}

var errMessageNotFound = httpx.NotFound("Mensagem não encontrada.")

// ListContactMessages: GET /v1/admin/contact-messages.
func (h *AdminHandler) ListContactMessages(ctx context.Context, req apigen.ListContactMessagesRequestObject) (apigen.ListContactMessagesResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "-createdAt", "createdAt", "name", "status")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListContactMessagesParams{
		Status: listing.Optional(in.Status), Interest: listing.Optional(in.Interest),
		Q: listing.Pattern(in.Q), Sort: sort,
	}
	params.FromTime, params.ToTime = listing.Period(in.From, in.To, h.loc)

	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListContactMessagesRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return h.q.ListContactMessages(ctx, params)
	}, func(r dbgen.ListContactMessagesRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("contact: listar: %w", err)
	}

	out := apigen.ListContactMessages200JSONResponse{Data: make([]apigen.ContactMessage, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.ContactMessage{
			Id: r.ID, Name: r.Name, Phone: r.Phone, Email: r.Email, Interest: apigen.ContactInterest(r.Interest),
			Status: apigen.ContactMessageStatus(r.Status), Source: r.Source, CreatedAt: r.CreatedAt.UTC(),
		})
	}
	return out, nil
}

func (h *AdminHandler) detail(ctx context.Context, id uuid.UUID) (apigen.ContactMessageDetail, error) {
	r, err := h.q.GetContactMessageDetail(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return apigen.ContactMessageDetail{}, errMessageNotFound
	}
	if err != nil {
		return apigen.ContactMessageDetail{}, fmt.Errorf("contact: ler: %w", err)
	}
	out := apigen.ContactMessageDetail{
		Id: r.ID, Name: r.Name, Phone: r.Phone, Email: r.Email, Interest: apigen.ContactInterest(r.Interest),
		Status: apigen.ContactMessageStatus(r.Status), Source: r.Source, CreatedAt: r.CreatedAt.UTC(),
		Message: r.Message, Notes: r.Notes, ConsentAt: r.ConsentAt.UTC(), ConsentTextVersion: r.ConsentTextVersion,
		HandledByName: r.HandledByName,
	}
	if r.HandledAt != nil {
		t := r.HandledAt.UTC()
		out.HandledAt = &t
	}
	return out, nil
}

// GetContactMessage: GET /v1/admin/contact-messages/{id}.
func (h *AdminHandler) GetContactMessage(ctx context.Context, req apigen.GetContactMessageRequestObject) (apigen.GetContactMessageResponseObject, error) {
	out, err := h.detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.GetContactMessage200JSONResponse(out), nil
}

// UpdateContactMessage: PUT /v1/admin/contact-messages/{id}.
func (h *AdminHandler) UpdateContactMessage(ctx context.Context, req apigen.UpdateContactMessageRequestObject) (apigen.UpdateContactMessageResponseObject, error) {
	status := string(req.Body.Status)
	if !req.Body.Status.Valid() {
		return nil, httpx.Invalid("status", validate.CodeInvalid, "Situação inválida.")
	}
	var notes *string
	if req.Body.Notes != nil {
		clean := validate.CleanText(*req.Body.Notes)
		if utf8.RuneCountInString(clean) > maxNotes {
			return nil, httpx.Invalid("notes", validate.CodeTooLong, "A anotação pode ter até 2000 caracteres.")
		}
		notes = &clean
	}
	principal, _ := auth.PrincipalFrom(ctx)

	err := database.InTx(ctx, h.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		current, err := q.GetContactMessageForUpdate(ctx, req.Id)
		if errors.Is(err, pgx.ErrNoRows) {
			return errMessageNotFound
		}
		if err != nil {
			return fmt.Errorf("contact: ler: %w", err)
		}

		next := current.Notes
		if notes != nil {
			next = notes
			if *notes == "" {
				next = nil
			}
		}
		now := time.Now().UTC()
		if err := q.UpdateContactMessage(ctx, dbgen.UpdateContactMessageParams{
			ID: req.Id, Status: status, Notes: next,
			HandledBy: uuid.NullUUID{UUID: principal.User.ID, Valid: principal.User.ID != uuid.Nil}, HandledAt: &now,
		}); err != nil {
			return fmt.Errorf("contact: gravar: %w", err)
		}

		changes := audit.Diff(map[string]any{"status": current.Status}, map[string]any{"status": status})
		if deref(next) != deref(current.Notes) {
			// A anotação pode citar dados da pessoa: registra só que mudou.
			changes["notes"] = audit.Change{To: "alterada"}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "contact_message.update", EntityType: "contact_message", EntityID: req.Id, Changes: changes})
	})
	if err != nil {
		return nil, err
	}

	out, err := h.detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateContactMessage200JSONResponse(out), nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// DeleteContactMessage: DELETE /v1/admin/contact-messages/{id}. Definitiva (LGPD).
func (h *AdminHandler) DeleteContactMessage(ctx context.Context, req apigen.DeleteContactMessageRequestObject) (apigen.DeleteContactMessageResponseObject, error) {
	err := database.InTx(ctx, h.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		if _, err := q.GetContactMessageForUpdate(ctx, req.Id); errors.Is(err, pgx.ErrNoRows) {
			return errMessageNotFound
		} else if err != nil {
			return fmt.Errorf("contact: ler: %w", err)
		}
		if err := q.DeleteContactMessage(ctx, req.Id); err != nil {
			return fmt.Errorf("contact: excluir: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "contact_message.delete", EntityType: "contact_message", EntityID: req.Id})
	})
	if err != nil {
		return nil, err
	}
	return apigen.DeleteContactMessage204Response{}, nil
}
