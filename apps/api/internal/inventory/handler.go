package inventory

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/listing"
)

// Handler implementa as operações de estoque.
type Handler struct{ svc *Service }

// NewHandler cria o Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) queries() *dbgen.Queries { return dbgen.New(h.svc.pool) }

func int8Ptr(v pgtype.Int4) *int64 {
	if !v.Valid {
		return nil
	}
	n := int64(v.Int32)
	return &n
}

func numberPtr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

func optionalBool(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}

func optionalID(v *uuid.UUID) uuid.NullUUID {
	if v == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *v, Valid: true}
}

func stockItem(r dbgen.ListStockRow) apigen.StockItem {
	value := int64(0)
	if r.AvgCostCents.Valid {
		value = int64(r.StockQuantity) * int64(r.AvgCostCents.Int32)
	}
	return apigen.StockItem{
		VariantId: r.VariantID, ProductId: r.ProductID, ProductName: r.ProductName, VariantName: r.VariantName,
		Sku: r.Sku, Quantity: int(r.StockQuantity), MinStock: int(r.MinStock), AvgCostCents: int8Ptr(r.AvgCostCents),
		ValueCents: value, BelowMin: r.StockQuantity < r.MinStock, Status: apigen.RecordStatus(r.Status),
	}
}

// ListStock: GET /v1/admin/stock.
func (h *Handler) ListStock(ctx context.Context, req apigen.ListStockRequestObject) (apigen.ListStockResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "product", "product", "quantity", "value")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListStockParams{
		ProductID: optionalID(in.ProductId), BelowMin: optionalBool(in.BelowMin),
		OutOfStock: optionalBool(in.OutOfStock), Q: listing.Pattern(in.Q), Sort: sort,
	}
	var total int64
	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListStockRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		rows, err := h.queries().ListStock(ctx, params)
		if len(rows) > 0 {
			total = rows[0].TotalValue
		}
		return rows, err
	}, func(r dbgen.ListStockRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("inventory: listar posição: %w", err)
	}
	out := apigen.ListStock200JSONResponse{Data: make([]apigen.StockItem, 0, len(rows)), Meta: meta, TotalValueCents: total}
	for _, r := range rows {
		out.Data = append(out.Data, stockItem(r))
	}
	return out, nil
}

// GetStockVariant: GET /v1/admin/stock/{id} (extrato).
func (h *Handler) GetStockVariant(ctx context.Context, req apigen.GetStockVariantRequestObject) (apigen.GetStockVariantResponseObject, error) {
	page, err := listing.NewPage(req.Params.Page, req.Params.PerPage)
	if err != nil {
		return nil, err
	}
	q := h.queries()
	found, err := q.ListStock(ctx, dbgen.ListStockParams{
		VariantID: uuid.NullUUID{UUID: req.Id, Valid: true}, Sort: "product", PageLimit: 1,
	})
	if err != nil {
		return nil, fmt.Errorf("inventory: ler variação: %w", err)
	}
	if len(found) == 0 {
		return nil, httpx.NotFound("Variação não encontrada ou sem controle de estoque.")
	}
	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListStockStatementRow, error) {
		return q.ListStockStatement(ctx, dbgen.ListStockStatementParams{VariantID: req.Id, PageLimit: limit, PageOffset: offset})
	}, func(r dbgen.ListStockStatementRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("inventory: listar extrato: %w", err)
	}
	out := apigen.GetStockVariant200JSONResponse{Item: stockItem(found[0]), Data: make([]apigen.StockStatementEntry, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.StockStatementEntry{
			MovementId: r.MovementID, Number: r.Number, Type: apigen.MovementType(r.Type), Reason: apigen.MovementReason(r.Reason),
			OccurredAt: r.OccurredAt.UTC(), Delta: int(r.Delta), BalanceAfter: int(r.BalanceAfter),
			IsReversal: r.IsReversal, Reversed: r.Reversed,
		})
	}
	return out, nil
}

// ListStockMovements: GET /v1/admin/stock-movements.
func (h *Handler) ListStockMovements(ctx context.Context, req apigen.ListStockMovementsRequestObject) (apigen.ListStockMovementsResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "-number", "number", "occurredAt")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListStockMovementsParams{
		Type: listing.Optional(in.Type), Reason: listing.Optional(in.Reason), Status: listing.Optional(in.Status),
		SupplierID: optionalID(in.SupplierId), ProductID: optionalID(in.ProductId), Q: listing.Pattern(in.Q), Sort: sort,
	}
	params.FromTime, params.ToTime = listing.Period(in.From, in.To, h.svc.loc)
	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListStockMovementsRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return h.queries().ListStockMovements(ctx, params)
	}, func(r dbgen.ListStockMovementsRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("inventory: listar movimentações: %w", err)
	}
	out := apigen.ListStockMovements200JSONResponse{Data: make([]apigen.MovementSummary, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.MovementSummary{
			Id: r.ID, Number: r.Number, Type: apigen.MovementType(r.Type), Reason: apigen.MovementReason(r.Reason),
			Status: apigen.MovementStatus(r.Status), OccurredAt: r.OccurredAt.UTC(), SupplierName: r.SupplierName,
			ItemCount: r.ItemCount, TotalQuantity: r.TotalQuantity, CreatedByName: r.CreatedByName,
			ReversesNumber: numberPtr(r.ReversesNumber),
		})
	}
	return out, nil
}

// GetStockMovementOptions: GET /v1/admin/stock-movements/options.
// shortcut: manda todas as variações com controle de estoque; passando de umas
// mil, vira busca com paginação.
func (h *Handler) GetStockMovementOptions(ctx context.Context, _ apigen.GetStockMovementOptionsRequestObject) (apigen.GetStockMovementOptionsResponseObject, error) {
	q := h.queries()
	stock, err := q.ListStock(ctx, dbgen.ListStockParams{Sort: "product", PageLimit: 2000})
	if err != nil {
		return nil, fmt.Errorf("inventory: listar variações: %w", err)
	}
	suppliers, err := q.ListSupplierOptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("inventory: listar fornecedores: %w", err)
	}
	out := apigen.GetStockMovementOptions200JSONResponse{
		Variants:  make([]apigen.StockVariantOption, 0, len(stock)),
		Suppliers: make([]apigen.NamedOption, 0, len(suppliers)),
	}
	for _, v := range stock {
		out.Variants = append(out.Variants, apigen.StockVariantOption{
			VariantId: v.VariantID, ProductId: v.ProductID, ProductName: v.ProductName, VariantName: v.VariantName, Sku: v.Sku, Quantity: int(v.StockQuantity),
		})
	}
	for _, s := range suppliers {
		out.Suppliers = append(out.Suppliers, apigen.NamedOption{Id: s.ID, Name: s.LegalName})
	}
	return out, nil
}

func (h *Handler) movement(ctx context.Context, id uuid.UUID) (apigen.MovementDetail, error) {
	var out apigen.MovementDetail
	q := h.queries()
	m, err := q.GetStockMovement(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, httpx.NotFound("Movimentação não encontrada.")
	}
	if err != nil {
		return out, fmt.Errorf("inventory: ler movimentação: %w", err)
	}
	items, err := q.ListStockMovementItems(ctx, id)
	if err != nil {
		return out, fmt.Errorf("inventory: listar itens: %w", err)
	}
	out = apigen.MovementDetail{
		Id: m.ID, Number: m.Number, Type: apigen.MovementType(m.Type), Reason: apigen.MovementReason(m.Reason),
		Status: apigen.MovementStatus(m.Status), OccurredAt: m.OccurredAt.UTC(), CreatedAt: m.CreatedAt.UTC(),
		SupplierName: m.SupplierName, DocumentNumber: m.DocumentNumber, Notes: m.Notes,
		CreatedByName: m.CreatedByName, Items: make([]apigen.MovementItem, 0, len(items)),
	}
	if m.SupplierID.Valid {
		out.SupplierId = &m.SupplierID.UUID
	}
	if m.ReversesMovementID.Valid && m.ReversesNumber.Valid {
		out.Reverses = &apigen.MovementRef{Id: m.ReversesMovementID.UUID, Number: m.ReversesNumber.Int64}
	}
	if m.ReversedByMovementID.Valid && m.ReversedByNumber.Valid {
		out.ReversedBy = &apigen.MovementRef{Id: m.ReversedByMovementID.UUID, Number: m.ReversedByNumber.Int64}
	}
	for _, i := range items {
		out.Items = append(out.Items, apigen.MovementItem{
			VariantId: i.VariantID, ProductId: i.ProductID, ProductName: i.ProductName, VariantName: i.VariantName,
			Sku: i.Sku, Quantity: int(i.Quantity), Delta: int(i.Delta), UnitCostCents: int8Ptr(i.UnitCostCents),
			BalanceAfter: int(i.BalanceAfter),
		})
	}
	return out, nil
}

// GetStockMovement: GET /v1/admin/stock-movements/{id}.
func (h *Handler) GetStockMovement(ctx context.Context, req apigen.GetStockMovementRequestObject) (apigen.GetStockMovementResponseObject, error) {
	out, err := h.movement(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.GetStockMovement200JSONResponse(out), nil
}

func (h *Handler) create(ctx context.Context, kind string, in apigen.MovementInput) (apigen.MovementDetail, error) {
	input := Input{
		Type: kind, SupplierID: optionalID(in.SupplierId), OccurredOn: in.OccurredOn.Time,
		Items: make([]ItemInput, 0, len(in.Items)),
	}
	if in.Reason != nil {
		input.Reason = string(*in.Reason)
	}
	if in.DocumentNumber != nil {
		input.DocumentNumber = *in.DocumentNumber
	}
	if in.Notes != nil {
		input.Notes = *in.Notes
	}
	for _, i := range in.Items {
		input.Items = append(input.Items, ItemInput{VariantID: i.VariantId, Quantity: i.Quantity, UnitCostCents: i.UnitCostCents})
	}
	principal, _ := auth.PrincipalFrom(ctx)
	id, err := h.svc.Create(ctx, principal.User.ID, input)
	if err != nil {
		return apigen.MovementDetail{}, err
	}
	return h.movement(ctx, id)
}

// CreateStockEntry: POST /v1/admin/stock-movements/entries.
func (h *Handler) CreateStockEntry(ctx context.Context, req apigen.CreateStockEntryRequestObject) (apigen.CreateStockEntryResponseObject, error) {
	out, err := h.create(ctx, typeIn, *req.Body)
	if err != nil {
		return nil, err
	}
	return apigen.CreateStockEntry201JSONResponse(out), nil
}

// CreateStockExit: POST /v1/admin/stock-movements/exits.
func (h *Handler) CreateStockExit(ctx context.Context, req apigen.CreateStockExitRequestObject) (apigen.CreateStockExitResponseObject, error) {
	out, err := h.create(ctx, typeOut, *req.Body)
	if err != nil {
		return nil, err
	}
	return apigen.CreateStockExit201JSONResponse(out), nil
}

// CreateStockAdjustment: POST /v1/admin/stock-movements/adjustments.
func (h *Handler) CreateStockAdjustment(ctx context.Context, req apigen.CreateStockAdjustmentRequestObject) (apigen.CreateStockAdjustmentResponseObject, error) {
	out, err := h.create(ctx, typeAdjustment, *req.Body)
	if err != nil {
		return nil, err
	}
	return apigen.CreateStockAdjustment201JSONResponse(out), nil
}

// ReverseStockMovement: POST /v1/admin/stock-movements/{id}/reversal.
func (h *Handler) ReverseStockMovement(ctx context.Context, req apigen.ReverseStockMovementRequestObject) (apigen.ReverseStockMovementResponseObject, error) {
	principal, _ := auth.PrincipalFrom(ctx)
	id, err := h.svc.Reverse(ctx, principal.User.ID, req.Id)
	if err != nil {
		return nil, err
	}
	out, err := h.movement(ctx, id)
	if err != nil {
		return nil, err
	}
	return apigen.ReverseStockMovement201JSONResponse(out), nil
}

// UpdateStockMovementNotes: PATCH /v1/admin/stock-movements/{id}.
func (h *Handler) UpdateStockMovementNotes(ctx context.Context, req apigen.UpdateStockMovementNotesRequestObject) (apigen.UpdateStockMovementNotesResponseObject, error) {
	if err := h.svc.UpdateNotes(ctx, req.Id, req.Body.Notes); err != nil {
		return nil, err
	}
	out, err := h.movement(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateStockMovementNotes200JSONResponse(out), nil
}
