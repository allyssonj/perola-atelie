// Package inventory cuida do estoque: movimentações (entrada, saída, ajuste e
// estorno), posição e extrato. O razão (stock_movement_items) só cresce; o saldo
// da variação muda na mesma transação.
package inventory

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

// Tipos de movimentação.
const (
	typeIn         = "in"
	typeOut        = "out"
	typeAdjustment = "adjustment"
)

const (
	maxQuantity = 1_000_000
	maxBalance  = 1_000_000_000
	maxCost     = 100_000_000
	maxItems    = 200
)

var reasons = map[string][]string{
	typeIn:         {"purchase", "production", "return"},
	typeOut:        {"sale", "gift", "loss", "internal_use"},
	typeAdjustment: {"inventory_count"},
}

// Catalog é avisado quando o saldo muda: a disponibilidade no site depende dele.
type Catalog interface {
	Changed(ctx context.Context, tx pgx.Tx) error
	Refresh(ctx context.Context)
}

// Service reúne as regras do estoque.
type Service struct {
	pool    *pgxpool.Pool
	catalog Catalog
	loc     *time.Location
}

// NewService cria o Service.
func NewService(pool *pgxpool.Pool, catalog Catalog, loc *time.Location) *Service {
	return &Service{pool: pool, catalog: catalog, loc: loc}
}

// ItemInput é uma linha da movimentação. No ajuste, Quantity é o que foi contado.
type ItemInput struct {
	VariantID     uuid.UUID
	Quantity      int
	UnitCostCents *int64
}

// Input é uma movimentação a registrar.
type Input struct {
	Type, Reason, DocumentNumber, Notes string
	SupplierID                          uuid.NullUUID
	// OccurredOn é o dia (no fuso do ateliê) em que aconteceu.
	OccurredOn time.Time
	Items      []ItemInput
}

// clean valida a movimentação e resolve o instante em que ela aconteceu.
func (s *Service) clean(in Input, now time.Time) (Input, time.Time, error) {
	var errs validate.Errors
	if in.Type == typeAdjustment {
		in.Reason = "inventory_count"
	}
	if !slices.Contains(reasons[in.Type], in.Reason) {
		errs.Add("reason", validate.CodeInvalid, "Escolha o motivo.")
	}
	in.DocumentNumber = validate.CleanLine(in.DocumentNumber)
	errs.Length("documentNumber", "O número do documento", in.DocumentNumber, 0, 60)
	in.Notes = validate.CleanText(in.Notes)
	if utf8.RuneCountInString(in.Notes) > 2000 {
		errs.Add("notes", validate.CodeTooLong, "As observações podem ter até 2000 caracteres.")
	}
	if in.Type != typeIn {
		in.SupplierID, in.DocumentNumber = uuid.NullUUID{}, ""
	}
	if in.Reason == "purchase" && !in.SupplierID.Valid {
		errs.Add("supplierId", validate.CodeRequired, "Compra precisa de um fornecedor.")
	}

	// Hoje vira "agora"; outro dia fica ao meio-dia, longe das viradas de fuso.
	local := now.In(s.loc)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, s.loc)
	day := time.Date(in.OccurredOn.Year(), in.OccurredOn.Month(), in.OccurredOn.Day(), 0, 0, 0, 0, s.loc)
	occurred := day.Add(12 * time.Hour)
	switch {
	case day.After(today):
		errs.Add("occurredOn", validate.CodeInvalid, "A data não pode estar no futuro.")
	case day.Equal(today):
		occurred = now
	case day.Year() < 2000:
		errs.Add("occurredOn", validate.CodeInvalid, "Data inválida.")
	}

	if len(in.Items) == 0 || len(in.Items) > maxItems {
		errs.Add("items", validate.CodeInvalid, "Informe de 1 a 200 itens.")
	}
	seen := map[uuid.UUID]bool{}
	for i, item := range in.Items {
		field := "items." + strconv.Itoa(i) + "."
		if seen[item.VariantID] {
			errs.Add(field+"variantId", validate.CodeInvalid, "Item repetido.")
		}
		seen[item.VariantID] = true
		minimum := 1
		if in.Type == typeAdjustment {
			minimum = 0
		}
		if item.Quantity < minimum || item.Quantity > maxQuantity {
			errs.Add(field+"quantity", validate.CodeInvalid, "Quantidade inválida.")
		}
		switch cost := item.UnitCostCents; {
		case cost != nil && in.Type != typeIn:
			errs.Add(field+"unitCostCents", validate.CodeNotAllow, "Só entrada tem custo.")
		case cost != nil && (*cost < 1 || *cost > maxCost):
			errs.Add(field+"unitCostCents", validate.CodeInvalid, "Custo inválido.")
		case cost == nil && in.Reason == "purchase":
			errs.Add(field+"unitCostCents", validate.CodeRequired, "Informe o custo unitário.")
		}
	}
	if errs.Any() {
		return in, occurred, &httpx.Error{Status: 422, Fields: errs.List()}
	}
	return in, occurred, nil
}

// averageCost recalcula o custo médio ponderado quando entram (qty > 0) ou saem
// por estorno (qty < 0) unidades com custo conhecido. Nulo = custo desconhecido.
func averageCost(balance int, average pgtype.Int4, qty int, cost int64) pgtype.Int4 {
	total := int64(balance + qty)
	// Sem saldo anterior (ou sem custo conhecido), vale o custo que entrou.
	if qty > 0 && (balance == 0 || !average.Valid) {
		return pgtype.Int4{Int32: int32(cost), Valid: true} //nolint:gosec // limitado a maxCost
	}
	if total <= 0 || !average.Valid {
		return average
	}
	value := int64(balance)*int64(average.Int32) + int64(qty)*cost
	if value <= 0 {
		return average
	}
	return pgtype.Int4{Int32: int32(min((value+total/2)/total, maxCost)), Valid: true} //nolint:gosec // limitado
}

type variants map[uuid.UUID]*dbgen.LockStockVariantsRow

// lockVariants trava as variações dos itens, na ordem dos ids.
func lockVariants(ctx context.Context, q *dbgen.Queries, ids []uuid.UUID) (variants, error) {
	rows, err := q.LockStockVariants(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("inventory: travar variações: %w", err)
	}
	out := variants{}
	for i := range rows {
		out[rows[i].ID] = &rows[i]
	}
	return out, nil
}

// line é o item já calculado.
type line struct {
	variant *dbgen.LockStockVariantsRow
	delta   int
	cost    pgtype.Int4
}

// post grava a movimentação, o razão e os novos saldos.
func post(ctx context.Context, q *dbgen.Queries, m dbgen.CreateStockMovementParams, lines []line) (dbgen.StockMovement, []string, error) {
	// Confere antes de gravar: recusa não gasta número da sequência.
	for _, l := range lines {
		v := l.variant
		switch balance := int(v.StockQuantity) + l.delta; {
		case balance < 0:
			return dbgen.StockMovement{}, nil, httpx.Conflict(fmt.Sprintf("Estoque insuficiente de %s (%s): há %d.", v.ProductName, v.Sku, v.StockQuantity))
		case balance > maxBalance:
			return dbgen.StockMovement{}, nil, httpx.Conflict(fmt.Sprintf("O saldo de %s passaria do limite.", v.Sku))
		}
	}
	movement, err := q.CreateStockMovement(ctx, m)
	if err != nil {
		return movement, nil, fmt.Errorf("inventory: gravar movimentação: %w", err)
	}
	summary := make([]string, 0, len(lines))
	for _, l := range lines {
		v := l.variant
		balance := int(v.StockQuantity) + l.delta
		if err := q.CreateStockMovementItem(ctx, dbgen.CreateStockMovementItemParams{
			MovementID: movement.ID, VariantID: v.ID, Quantity: int32(max(l.delta, -l.delta)), //nolint:gosec // limitado
			Delta: int32(l.delta), UnitCostCents: l.cost, BalanceAfter: int32(balance), //nolint:gosec // limitado
		}); err != nil {
			return movement, nil, fmt.Errorf("inventory: gravar item: %w", err)
		}
		if err := q.SetVariantStock(ctx, dbgen.SetVariantStockParams{
			ID: v.ID, StockQuantity: int32(balance), AvgCostCents: v.AvgCostCents, //nolint:gosec // limitado
		}); err != nil {
			return movement, nil, fmt.Errorf("inventory: atualizar saldo: %w", err)
		}
		summary = append(summary, fmt.Sprintf("%s %+d", v.Sku, l.delta))
	}
	return movement, summary, nil
}

// write roda fn numa transação e avisa o catálogo.
func (s *Service) write(ctx context.Context, fn func(tx pgx.Tx, q *dbgen.Queries) error) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := fn(tx, dbgen.New(tx)); err != nil {
			return err
		}
		return s.catalog.Changed(ctx, tx)
	})
	if err == nil {
		s.catalog.Refresh(ctx)
	}
	return err
}

// Create registra uma entrada, saída ou ajuste.
func (s *Service) Create(ctx context.Context, actor uuid.UUID, in Input) (uuid.UUID, error) {
	in, occurred, err := s.clean(in, time.Now())
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = s.write(ctx, func(tx pgx.Tx, q *dbgen.Queries) error {
		if in.SupplierID.Valid {
			supplier, err := q.GetSupplierForShare(ctx, in.SupplierID.UUID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && supplier.Status != "active") {
				return httpx.Invalid("supplierId", validate.CodeInvalid, "Fornecedor inexistente ou inativo.")
			}
			if err != nil {
				return fmt.Errorf("inventory: ler fornecedor: %w", err)
			}
		}
		ids := make([]uuid.UUID, 0, len(in.Items))
		for _, item := range in.Items {
			ids = append(ids, item.VariantID)
		}
		locked, err := lockVariants(ctx, q, ids)
		if err != nil {
			return err
		}
		lines := make([]line, 0, len(in.Items))
		for i, item := range in.Items {
			field := "items." + strconv.Itoa(i) + ".variantId"
			v, ok := locked[item.VariantID]
			if !ok {
				return httpx.Invalid(field, validate.CodeInvalid, "Produto ou variação não encontrada.")
			}
			if !v.TrackStock {
				return httpx.Invalid(field, validate.CodeNotAllow, v.ProductName+" não controla estoque.")
			}
			l := line{variant: v, delta: item.Quantity}
			switch in.Type {
			case typeOut:
				l.delta = -item.Quantity
			case typeAdjustment:
				l.delta = item.Quantity - int(v.StockQuantity)
			}
			if l.delta == 0 {
				continue
			}
			if item.UnitCostCents != nil {
				l.cost = pgtype.Int4{Int32: int32(*item.UnitCostCents), Valid: true} //nolint:gosec // limitado a maxCost
				v.AvgCostCents = averageCost(int(v.StockQuantity), v.AvgCostCents, l.delta, *item.UnitCostCents)
			}
			lines = append(lines, l)
		}
		if len(lines) == 0 {
			return httpx.Conflict("As quantidades contadas são iguais aos saldos: não há o que ajustar.")
		}
		movement, summary, err := post(ctx, q, dbgen.CreateStockMovementParams{
			Type: in.Type, Reason: in.Reason, SupplierID: in.SupplierID, DocumentNumber: in.DocumentNumber,
			OccurredAt: occurred, Notes: in.Notes, CreatedBy: actor,
		}, lines)
		if err != nil {
			return err
		}
		id = movement.ID
		return audit.Record(ctx, tx, audit.Entry{
			Action: "stock_movement.create", EntityType: "stock_movement", EntityID: id,
			Changes: audit.Diff(nil, map[string]any{
				"number": movement.Number, "type": in.Type, "reason": in.Reason, "items": summary,
			}),
		})
	})
	return id, err
}

// Reverse gera a movimentação inversa e marca a original como estornada.
func (s *Service) Reverse(ctx context.Context, actor, id uuid.UUID) (uuid.UUID, error) {
	var reversal uuid.UUID
	err := s.write(ctx, func(tx pgx.Tx, q *dbgen.Queries) error {
		original, err := q.GetStockMovementForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound("Movimentação não encontrada.")
		}
		if err != nil {
			return fmt.Errorf("inventory: ler movimentação: %w", err)
		}
		if original.ReversesMovementID.Valid {
			return httpx.Conflict("Um estorno não pode ser estornado. Registre uma nova movimentação.")
		}
		if original.Status == "reversed" {
			return httpx.Conflict("Esta movimentação já foi estornada.")
		}
		items, err := q.ListStockMovementItems(ctx, id)
		if err != nil {
			return fmt.Errorf("inventory: listar itens: %w", err)
		}
		ids := make([]uuid.UUID, 0, len(items))
		for _, item := range items {
			ids = append(ids, item.VariantID)
		}
		locked, err := lockVariants(ctx, q, ids)
		if err != nil {
			return err
		}
		lines := make([]line, 0, len(items))
		for _, item := range items {
			v, ok := locked[item.VariantID]
			if !ok {
				return httpx.Conflict(fmt.Sprintf("%s (%s) foi excluído: não dá para estornar.", item.ProductName, item.Sku))
			}
			l := line{variant: v, delta: -int(item.Delta), cost: item.UnitCostCents}
			// Desfaz o efeito da entrada no custo médio.
			if item.UnitCostCents.Valid {
				v.AvgCostCents = averageCost(int(v.StockQuantity), v.AvgCostCents, l.delta, int64(item.UnitCostCents.Int32))
			}
			lines = append(lines, l)
		}
		movement, summary, err := post(ctx, q, dbgen.CreateStockMovementParams{
			Type: original.Type, Reason: original.Reason, SupplierID: original.SupplierID,
			DocumentNumber: original.DocumentNumber, OccurredAt: time.Now(),
			ReversesMovementID: uuid.NullUUID{UUID: id, Valid: true}, CreatedBy: actor,
		}, lines)
		if err != nil {
			return err
		}
		reversal = movement.ID
		if err := q.MarkStockMovementReversed(ctx, dbgen.MarkStockMovementReversedParams{
			ID: id, ReversedBy: uuid.NullUUID{UUID: reversal, Valid: true},
		}); err != nil {
			return fmt.Errorf("inventory: marcar estorno: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: "stock_movement.reverse", EntityType: "stock_movement", EntityID: id,
			Changes: audit.Diff(nil, map[string]any{"number": original.Number, "reversal": movement.Number, "items": summary}),
		})
	})
	return reversal, err
}

// UpdateNotes edita as observações, a única parte editável de uma movimentação.
func (s *Service) UpdateNotes(ctx context.Context, id uuid.UUID, notes string) error {
	notes = validate.CleanText(notes)
	if utf8.RuneCountInString(notes) > 2000 {
		return httpx.Invalid("notes", validate.CodeTooLong, "As observações podem ter até 2000 caracteres.")
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		n, err := dbgen.New(tx).UpdateStockMovementNotes(ctx, dbgen.UpdateStockMovementNotesParams{ID: id, Notes: notes})
		if err != nil {
			return fmt.Errorf("inventory: editar observações: %w", err)
		}
		if n == 0 {
			return httpx.NotFound("Movimentação não encontrada.")
		}
		// O texto não vai para a auditoria.
		return audit.Record(ctx, tx, audit.Entry{Action: "stock_movement.update", EntityType: "stock_movement", EntityID: id})
	})
}
