// Package dashboard junta os números do início do painel.
package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/valkey-io/valkey-go"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

const (
	cacheTTL  = 30 * time.Second
	listLimit = 5
)

// Handler implementa GET /v1/admin/dashboard.
type Handler struct {
	pool   *pgxpool.Pool
	cache  *cache.Client
	prefix string
	loc    *time.Location
	logger *slog.Logger
}

// NewHandler cria o Handler. prefix separa as chaves no Valkey.
func NewHandler(pool *pgxpool.Pool, c *cache.Client, prefix string, loc *time.Location, logger *slog.Logger) *Handler {
	return &Handler{pool: pool, cache: c, prefix: prefix, loc: loc, logger: logger}
}

// GetDashboard: GET /v1/admin/dashboard.
func (h *Handler) GetDashboard(ctx context.Context, req apigen.GetDashboardRequestObject) (apigen.GetDashboardResponseObject, error) {
	days := 30
	if req.Params.Days != nil {
		days = int(*req.Params.Days)
	}
	if days != 7 && days != 30 && days != 90 {
		return nil, httpx.Invalid("days", validate.CodeInvalid, "O período é de 7, 30 ou 90 dias.")
	}

	out, err := h.summary(ctx, days)
	if err != nil {
		return nil, err
	}

	// O cache guarda tudo; o recorte por permission é feito a cada requisição.
	principal, _ := auth.PrincipalFrom(ctx)
	if !principal.Access.Can("contact-messages.list") {
		out.Messages = nil
	}
	if !principal.Access.Can("products.list") {
		out.Products = nil
	}
	if !principal.Access.Can("stock.view") {
		out.Stock = nil
	}
	if !principal.Access.Can("stock-movements.list") {
		out.Movements = nil
	}
	return apigen.GetDashboard200JSONResponse(out), nil
}

// summary devolve todos os blocos, do cache quando possível. Valkey fora do ar
// não derruba o painel: a consulta vai ao banco.
func (h *Handler) summary(ctx context.Context, days int) (apigen.Dashboard, error) {
	key := h.prefix + ":" + strconv.Itoa(days)
	c := h.cache
	raw, err := c.Do(ctx, c.B().Get().Key(key).Build()).AsBytes()
	var cached apigen.Dashboard
	switch {
	case err == nil && json.Unmarshal(raw, &cached) == nil:
		return cached, nil
	case err != nil && !valkey.IsValkeyNil(err):
		h.logger.WarnContext(ctx, "cache do dashboard indisponível", "error", err)
	}

	out, err := h.build(ctx, days, time.Now())
	if err != nil {
		return out, err
	}
	if raw, err = json.Marshal(out); err == nil {
		err = c.Do(ctx, c.B().Set().Key(key).Value(valkey.BinaryString(raw)).Ex(cacheTTL).Build()).Error()
	}
	if err != nil {
		h.logger.WarnContext(ctx, "dashboard não guardado no cache", "error", err)
	}
	return out, nil
}

func (h *Handler) build(ctx context.Context, days int, now time.Time) (apigen.Dashboard, error) {
	q := dbgen.New(h.pool)
	out := apigen.Dashboard{Days: days}
	var err error
	if out.Messages, err = messages(ctx, q); err != nil {
		return out, fmt.Errorf("dashboard: mensagens: %w", err)
	}
	if out.Products, err = products(ctx, q); err != nil {
		return out, fmt.Errorf("dashboard: produtos: %w", err)
	}
	if out.Stock, err = stock(ctx, q); err != nil {
		return out, fmt.Errorf("dashboard: estoque: %w", err)
	}
	if out.Movements, err = h.movements(ctx, q, days, now); err != nil {
		return out, fmt.Errorf("dashboard: movimentações: %w", err)
	}
	return out, nil
}

func messages(ctx context.Context, q *dbgen.Queries) (*apigen.DashboardMessages, error) {
	latest, err := q.ListContactMessages(ctx, dbgen.ListContactMessagesParams{Sort: "-createdAt", PageLimit: listLimit})
	if err != nil {
		return nil, err
	}
	status := "new"
	unread, err := q.ListContactMessages(ctx, dbgen.ListContactMessagesParams{Status: &status, Sort: "-createdAt", PageLimit: 1})
	if err != nil {
		return nil, err
	}
	out := &apigen.DashboardMessages{Latest: []apigen.DashboardMessage{}}
	if len(unread) > 0 {
		out.NewCount = int(unread[0].Total)
	}
	for _, m := range latest {
		out.Latest = append(out.Latest, apigen.DashboardMessage{
			Id: m.ID, Name: m.Name, Interest: apigen.ContactInterest(m.Interest),
			Status: apigen.ContactMessageStatus(m.Status), CreatedAt: m.CreatedAt,
		})
	}
	return out, nil
}

func products(ctx context.Context, q *dbgen.Queries) (*apigen.DashboardProducts, error) {
	rows, err := q.ListProducts(ctx, dbgen.ListProductsParams{
		Published: pgtype.Bool{Bool: true, Valid: true}, Sort: "name", PageLimit: 1,
	})
	if err != nil {
		return nil, err
	}
	out := &apigen.DashboardProducts{}
	if len(rows) > 0 {
		out.PublishedCount = int(rows[0].Total)
	}
	return out, nil
}

func stock(ctx context.Context, q *dbgen.Queries) (*apigen.DashboardStock, error) {
	// O valor total sai da janela sobre a posição inteira.
	all, err := q.ListStock(ctx, dbgen.ListStockParams{Sort: "product", PageLimit: 1})
	if err != nil {
		return nil, err
	}
	low, err := q.ListStock(ctx, dbgen.ListStockParams{
		BelowMin: pgtype.Bool{Bool: true, Valid: true}, Sort: "quantity", PageLimit: listLimit,
	})
	if err != nil {
		return nil, err
	}
	out := &apigen.DashboardStock{BelowMin: []apigen.DashboardLowStock{}}
	if len(all) > 0 {
		out.TotalValueCents = all[0].TotalValue
	}
	for _, v := range low {
		out.BelowMinCount = int(v.Total)
		out.BelowMin = append(out.BelowMin, apigen.DashboardLowStock{
			VariantId: v.VariantID, ProductName: v.ProductName, VariantName: v.VariantName,
			Quantity: int(v.StockQuantity), MinStock: int(v.MinStock),
		})
	}
	return out, nil
}

func (h *Handler) movements(ctx context.Context, q *dbgen.Queries, days int, now time.Time) (*apigen.DashboardMovements, error) {
	y, m, d := now.In(h.loc).Date()
	first := time.Date(y, m, d-(days-1), 0, 0, 0, 0, h.loc)

	rows, err := q.ListStockFlow(ctx, dbgen.ListStockFlowParams{Zone: h.loc.String(), Since: first})
	if err != nil {
		return nil, err
	}
	byDay := map[string]dbgen.ListStockFlowRow{}
	for _, r := range rows {
		byDay[r.Day.Time.Format(time.DateOnly)] = r
	}
	out := &apigen.DashboardMovements{
		Flow:   make([]apigen.DashboardFlowDay, days),
		Latest: []apigen.DashboardMovement{},
	}
	for i := range out.Flow {
		day := first.AddDate(0, 0, i)
		r := byDay[day.Format(time.DateOnly)]
		out.Flow[i] = apigen.DashboardFlowDay{
			Date: openapi_types.Date{Time: day}, Entered: int(r.Entered), Left: int(r.Exited),
		}
	}

	latest, err := q.ListStockMovements(ctx, dbgen.ListStockMovementsParams{Sort: "-number", PageLimit: listLimit})
	if err != nil {
		return nil, err
	}
	for _, mv := range latest {
		out.Latest = append(out.Latest, apigen.DashboardMovement{
			Id: mv.ID, Number: mv.Number, Type: apigen.MovementType(mv.Type), Reason: apigen.MovementReason(mv.Reason),
			Status: apigen.MovementStatus(mv.Status), OccurredAt: mv.OccurredAt, TotalQuantity: int(mv.TotalQuantity),
		})
	}
	return out, nil
}
