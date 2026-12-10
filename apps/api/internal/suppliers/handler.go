package suppliers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/listing"
)

// Handler implementa as operações de fornecedores.
type Handler struct{ pool *pgxpool.Pool }

// NewHandler cria o Handler.
func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func documentType(s *string) *apigen.DocumentType {
	if s == nil {
		return nil
	}
	t := apigen.DocumentType(*s)
	return &t
}

func detail(s dbgen.Supplier) apigen.SupplierDetail {
	return apigen.SupplierDetail{
		Id: s.ID, LegalName: s.LegalName, TradeName: s.TradeName, DocumentType: documentType(s.DocumentType),
		Document: value(s.Document), ContactName: s.ContactName, Phone: s.Phone, Email: s.Email, Zip: s.Zip,
		Street: s.Street, Number: s.Number, Complement: s.Complement, District: s.District, City: s.City,
		State: s.State, Notes: s.Notes, Status: apigen.RecordStatus(s.Status),
		CreatedAt: s.CreatedAt.UTC(), UpdatedAt: s.UpdatedAt.UTC(),
	}
}

// ListSuppliers: GET /v1/admin/suppliers.
func (h *Handler) ListSuppliers(ctx context.Context, req apigen.ListSuppliersRequestObject) (apigen.ListSuppliersResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "legalName", "legalName", "createdAt")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListSuppliersParams{
		Status: listing.Optional(in.Status), State: listing.Optional(in.State),
		DocumentType: listing.Optional(in.DocumentType), Q: listing.Pattern(in.Q), Sort: sort,
	}
	// A busca por documento ignora a máscara.
	if in.Q != nil {
		plain := strings.NewReplacer(".", "", "-", "", "/", "").Replace(*in.Q)
		params.DocumentQ = listing.Pattern(&plain)
	}
	q := dbgen.New(h.pool)
	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListSuppliersRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return q.ListSuppliers(ctx, params)
	}, func(r dbgen.ListSuppliersRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("suppliers: listar: %w", err)
	}
	out := apigen.ListSuppliers200JSONResponse{Data: make([]apigen.SupplierSummary, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.SupplierSummary{
			Id: r.ID, LegalName: r.LegalName, TradeName: r.TradeName, DocumentType: documentType(r.DocumentType),
			Document: value(r.Document), ContactName: r.ContactName, Phone: r.Phone, City: r.City, State: r.State,
			Status: apigen.RecordStatus(r.Status), CreatedAt: r.CreatedAt.UTC(),
		})
	}
	return out, nil
}

// GetSupplier: GET /v1/admin/suppliers/{id}.
func (h *Handler) GetSupplier(ctx context.Context, req apigen.GetSupplierRequestObject) (apigen.GetSupplierResponseObject, error) {
	s, err := dbgen.New(h.pool).GetSupplier(ctx, req.Id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.NotFound("Fornecedor não encontrado.")
	}
	if err != nil {
		return nil, fmt.Errorf("suppliers: ler: %w", err)
	}
	return apigen.GetSupplier200JSONResponse(detail(s)), nil
}

func input(in apigen.SupplierInput) Input {
	return Input{
		LegalName: in.LegalName, TradeName: in.TradeName, Document: in.Document, ContactName: in.ContactName,
		Phone: in.Phone, Email: in.Email, Zip: in.Zip, Street: in.Street, Number: in.Number,
		Complement: in.Complement, District: in.District, City: in.City, State: in.State,
		Notes: in.Notes, Status: string(in.Status),
	}
}

// CreateSupplier: POST /v1/admin/suppliers.
func (h *Handler) CreateSupplier(ctx context.Context, req apigen.CreateSupplierRequestObject) (apigen.CreateSupplierResponseObject, error) {
	s, err := h.create(ctx, input(*req.Body))
	if err != nil {
		return nil, err
	}
	return apigen.CreateSupplier201JSONResponse(detail(s)), nil
}

// UpdateSupplier: PUT /v1/admin/suppliers/{id}.
func (h *Handler) UpdateSupplier(ctx context.Context, req apigen.UpdateSupplierRequestObject) (apigen.UpdateSupplierResponseObject, error) {
	s, err := h.update(ctx, req.Id, input(*req.Body))
	if err != nil {
		return nil, err
	}
	return apigen.UpdateSupplier200JSONResponse(detail(s)), nil
}

// DeleteSupplier: DELETE /v1/admin/suppliers/{id}.
func (h *Handler) DeleteSupplier(ctx context.Context, req apigen.DeleteSupplierRequestObject) (apigen.DeleteSupplierResponseObject, error) {
	if err := h.delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return apigen.DeleteSupplier204Response{}, nil
}
