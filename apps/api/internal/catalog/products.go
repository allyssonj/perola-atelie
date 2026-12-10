package catalog

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
)

const (
	maxPrice = 100_000_000
	maxSKU   = 80
)

var (
	skuPattern    = regexp.MustCompile(`^[A-Z0-9]+([-_.][A-Z0-9]+)*$`)
	numberPattern = regexp.MustCompile(`^-?\d+([.,]\d+)?$`)
)

// ProductInput são os dados de um produto, como chegam do painel.
type ProductInput struct {
	Name, Slug, Kind, Summary, Description, Status string
	Includes                                       []string
	PriceCents                                     *int64
	MadeToOrder, TrackStock                        bool
	Position                                       int
	Values                                         []ValueInput
	Variants                                       []VariantInput
}

// ValueInput é o valor de um atributo descritivo: opção da lista ou texto.
type ValueInput struct {
	AttributeID, OptionID uuid.UUID
	Value                 string
}

// VariantInput é uma combinação de opções. Sem opções, é a variação padrão.
type VariantInput struct {
	OptionIDs   []uuid.UUID
	SKU, Status string
	PriceCents  *int64
	MinStock    int
}

func validPrice(p *int64) bool { return p == nil || (*p >= 1 && *p <= maxPrice) }

func (in ProductInput) clean() (ProductInput, error) {
	var errs validate.Errors

	in.Name = validate.CleanLine(in.Name)
	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 120 {
		errs.Add("name", validate.CodeInvalid, "O nome precisa ter de 2 a 120 caracteres.")
	}
	if in.Slug != "" {
		in.Slug = rbac.Slugify(in.Slug)
	} else {
		in.Slug = rbac.Slugify(in.Name)
	}
	if in.Slug == "" {
		errs.Add("slug", validate.CodeRequired, "Informe um identificador com letras ou números.")
	}
	if in.Kind != "kit" && in.Kind != "avulso" {
		errs.Add("kind", validate.CodeInvalid, "Tipo inválido.")
	}
	in.Summary = validate.CleanLine(in.Summary)
	if n := utf8.RuneCountInString(in.Summary); n < 1 || n > 300 {
		errs.Add("summary", validate.CodeRequired, "O resumo precisa ter de 1 a 300 caracteres.")
	}
	in.Description = validate.CleanText(in.Description)
	if utf8.RuneCountInString(in.Description) > 5000 {
		errs.Add("description", validate.CodeTooLong, "A descrição pode ter até 5000 caracteres.")
	}
	includes := make([]string, 0, len(in.Includes))
	for _, item := range in.Includes {
		item = validate.CleanLine(item)
		if item == "" {
			continue
		}
		if utf8.RuneCountInString(item) > 120 {
			errs.Add("includes", validate.CodeTooLong, "Cada item pode ter até 120 caracteres.")
		}
		includes = append(includes, item)
	}
	in.Includes = includes
	if len(includes) > 20 {
		errs.Add("includes", validate.CodeTooLong, "Use até 20 itens.")
	}
	if !slices.Contains([]string{"draft", statusActive, statusInactive}, in.Status) {
		errs.Add("status", validate.CodeInvalid, "Situação inválida.")
	}
	if !validPrice(in.PriceCents) {
		errs.Add("priceCents", validate.CodeInvalid, "O preço vai de R$ 0,01 a R$ 1.000.000,00.")
	}
	if !validPosition(in.Position) {
		errs.Add("position", validate.CodeInvalid, "A ordem vai de 0 a 10000.")
	}

	if len(in.Variants) == 0 {
		in.Variants = []VariantInput{{Status: statusActive}}
	}
	in.Variants = slices.Clone(in.Variants)
	skus := map[string]bool{}
	for i := range in.Variants {
		v := &in.Variants[i]
		field := "variants." + strconv.Itoa(i) + "."
		v.SKU = strings.ToUpper(strings.TrimSpace(v.SKU))
		if v.SKU != "" {
			if len(v.SKU) > maxSKU || !skuPattern.MatchString(v.SKU) {
				errs.Add(field+"sku", validate.CodeInvalid, "Use letras sem acento, números e - _ . no meio.")
			}
			if skus[v.SKU] {
				errs.Add(field+"sku", validate.CodeInvalid, "SKU repetido neste produto.")
			}
			skus[v.SKU] = true
		}
		if !validPrice(v.PriceCents) {
			errs.Add(field+"priceCents", validate.CodeInvalid, "Preço inválido.")
		}
		if v.MinStock < 0 || v.MinStock > 1_000_000 {
			errs.Add(field+"minStock", validate.CodeInvalid, "Estoque mínimo inválido.")
		}
		if !validStatus(v.Status) {
			errs.Add(field+"status", validate.CodeInvalid, "Situação inválida.")
		}
	}

	if errs.Any() {
		return in, &httpx.Error{Status: 422, Fields: errs.List()}
	}
	return in, nil
}

// resolved é o produto já conferido contra os atributos.
type resolved struct {
	values   []dbgen.CreateAttributeValueParams
	variants []resolvedVariant
}

type resolvedVariant struct {
	VariantInput
	key     string
	options []dbgen.CreateVariantOptionParams
	autoSKU string
}

func invalidVariants(message string) error {
	return httpx.Invalid("variants", validate.CodeInvalid, message)
}

// resolve trava os atributos citados e confere valores e combinações. `used` são
// as opções que o produto já tem: continuam valendo mesmo depois de inativadas.
func resolve(ctx context.Context, q *dbgen.Queries, in ProductInput, used, usedAttributes map[uuid.UUID]bool) (resolved, error) {
	var out resolved

	var optionAttrs []uuid.UUID
	for _, v := range in.Values {
		optionAttrs = append(optionAttrs, v.AttributeID)
	}
	ids := map[uuid.UUID]bool{}
	for _, v := range in.Variants {
		for _, id := range v.OptionIDs {
			ids[id] = true
		}
	}

	// Todos os atributos que podem ser citados: os dos valores e os das opções escolhidas.
	all, err := q.ListFormAttributes(ctx)
	if err != nil {
		return out, fmt.Errorf("catalog: listar atributos: %w", err)
	}
	attrIDs := make([]uuid.UUID, 0, len(all))
	for _, a := range all {
		attrIDs = append(attrIDs, a.ID)
	}
	options, err := q.ListOptions(ctx, attrIDs)
	if err != nil {
		return out, fmt.Errorf("catalog: listar opções: %w", err)
	}
	option := map[uuid.UUID]dbgen.AttributeOption{}
	for _, o := range options {
		option[o.ID] = o
		if ids[o.ID] {
			optionAttrs = append(optionAttrs, o.AttributeID)
		}
	}
	locked, err := q.LockAttributes(ctx, sortIDs(optionAttrs))
	if err != nil {
		return out, fmt.Errorf("catalog: travar atributos: %w", err)
	}
	attribute := map[uuid.UUID]dbgen.Attribute{}
	order := map[uuid.UUID]int{}
	for _, a := range locked {
		attribute[a.ID] = a
	}
	for i, a := range all {
		order[a.ID] = i
	}

	usable := func(a dbgen.Attribute) bool { return a.Status == statusActive || usedAttributes[a.ID] }

	seen := map[uuid.UUID]bool{}
	for _, v := range in.Values {
		field := "attributeValues"
		a, ok := attribute[v.AttributeID]
		if !ok || a.IsVariant || !usable(a) || seen[a.ID] {
			return out, httpx.Invalid(field, validate.CodeInvalid, "Atributo inexistente, inativo ou repetido. Recarregue a página.")
		}
		seen[a.ID] = true
		params := dbgen.CreateAttributeValueParams{AttributeID: a.ID}
		if a.InputType == typeSelect {
			o, ok := option[v.OptionID]
			if !ok || o.AttributeID != a.ID || (o.Status != statusActive && !used[o.ID]) {
				return out, httpx.Invalid(field, validate.CodeInvalid, "Escolha uma opção válida de "+a.Name+".")
			}
			params.OptionID = uuid.NullUUID{UUID: o.ID, Valid: true}
		} else {
			text := validate.CleanLine(v.Value)
			if text == "" || utf8.RuneCountInString(text) > 120 {
				return out, httpx.Invalid(field, validate.CodeInvalid, a.Name+": use de 1 a 120 caracteres.")
			}
			if a.InputType == typeNumber && !numberPattern.MatchString(text) {
				return out, httpx.Invalid(field, validate.CodeInvalid, a.Name+": informe um número.")
			}
			params.ValueText = &text
		}
		out.values = append(out.values, params)
	}

	var shape []uuid.UUID
	keys := map[string]bool{}
	for i, v := range in.Variants {
		rv := resolvedVariant{VariantInput: v}
		attrs := make([]uuid.UUID, 0, len(v.OptionIDs))
		chosen := make([]dbgen.AttributeOption, 0, len(v.OptionIDs))
		for _, id := range v.OptionIDs {
			o, ok := option[id]
			a, okAttr := attribute[o.AttributeID]
			if !ok || !okAttr || !a.IsVariant || !usable(a) || (o.Status != statusActive && !used[o.ID]) {
				return out, invalidVariants("Há opção inexistente, inativa ou que não gera variação. Recarregue a página.")
			}
			chosen = append(chosen, o)
			attrs = append(attrs, a.ID)
		}
		if len(sortIDs(attrs)) != len(attrs) {
			return out, invalidVariants("Cada variação aceita uma opção por atributo.")
		}
		if i == 0 {
			shape = sortIDs(attrs)
		} else if !slices.Equal(shape, sortIDs(attrs)) {
			return out, invalidVariants("Todas as variações precisam usar os mesmos atributos.")
		}
		rv.key = optionsKey(v.OptionIDs)
		if keys[rv.key] {
			return out, invalidVariants("Há combinações repetidas.")
		}
		keys[rv.key] = true

		// Mesma ordem dos atributos na tela.
		slices.SortFunc(chosen, func(a, b dbgen.AttributeOption) int { return order[a.AttributeID] - order[b.AttributeID] })
		sku := []string{in.Slug}
		for _, o := range chosen {
			sku = append(sku, o.Slug)
			rv.options = append(rv.options, dbgen.CreateVariantOptionParams{AttributeID: o.AttributeID, OptionID: o.ID})
		}
		rv.autoSKU = strings.ToUpper(strings.Join(sku, "-"))
		rv.autoSKU = strings.TrimRight(rv.autoSKU[:min(len(rv.autoSKU), maxSKU)], "-")
		out.variants = append(out.variants, rv)
	}
	return out, nil
}

func int4(v *int64) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true} //nolint:gosec // limitado a maxPrice
}

func int8Ptr(v pgtype.Int4) *int64 {
	if !v.Valid {
		return nil
	}
	n := int64(v.Int32)
	return &n
}

func productError(err error) error {
	if database.IsUniqueViolation(err) && database.ConstraintName(err) == "products_slug_active_key" {
		return httpx.Taken("slug", "Já existe um produto com este identificador.")
	}
	return fmt.Errorf("catalog: gravar produto: %w", err)
}

func variantError(err error, index int) error {
	if database.IsUniqueViolation(err) {
		return httpx.Taken("variants."+strconv.Itoa(index)+".sku", "SKU já usado por outra variação.")
	}
	return fmt.Errorf("catalog: gravar variação: %w", err)
}

// snapshot é o retrato do produto para a auditoria.
func snapshot(ctx context.Context, q *dbgen.Queries, p dbgen.Product) (map[string]any, error) {
	variants, err := q.ListVariants(ctx, p.ID)
	if err != nil {
		return nil, fmt.Errorf("catalog: listar variações: %w", err)
	}
	values, err := q.ListAttributeValues(ctx, p.ID)
	if err != nil {
		return nil, fmt.Errorf("catalog: listar atributos do produto: %w", err)
	}
	lines := make([]string, 0, len(variants))
	for _, v := range variants {
		line := v.Sku
		if v.PriceCents.Valid {
			line += fmt.Sprintf(" · %d centavos", v.PriceCents.Int32)
		}
		line += fmt.Sprintf(" · mín. %d · %s", v.MinStock, v.Status)
		lines = append(lines, line)
	}
	attrs := make([]string, 0, len(values))
	for _, v := range values {
		attrs = append(attrs, v.AttributeName+": "+v.Display)
	}
	return map[string]any{
		"name": p.Name, "slug": p.Slug, "kind": p.Kind, "summary": p.Summary, "description": p.Description,
		"includes": p.Includes, "priceCents": int8Ptr(p.PriceCents), "madeToOrder": p.MadeToOrder,
		"trackStock": p.TrackStock, "status": p.Status, "position": p.Position,
		"attributes": attrs, "variants": lines,
	}, nil
}

// writeDetails troca os atributos descritivos e ajusta as variações.
func writeDetails(ctx context.Context, q *dbgen.Queries, productID uuid.UUID, r resolved) error {
	if err := q.DeleteAttributeValues(ctx, productID); err != nil {
		return fmt.Errorf("catalog: limpar atributos: %w", err)
	}
	for _, v := range r.values {
		v.ProductID = productID
		if err := q.CreateAttributeValue(ctx, v); err != nil {
			return fmt.Errorf("catalog: gravar atributo do produto: %w", err)
		}
	}

	current, err := q.LockProductVariants(ctx, productID)
	if err != nil {
		return fmt.Errorf("catalog: travar variações: %w", err)
	}
	// A combinação identifica a variação: quem permanece mantém id, SKU e saldo.
	byKey := map[string]dbgen.ProductVariant{}
	for _, v := range current {
		byKey[v.OptionsKey] = v
	}
	for _, v := range r.variants {
		delete(byKey, v.key)
	}
	var removed []uuid.UUID
	for _, v := range byKey {
		if v.StockQuantity > 0 {
			return httpx.Conflict(fmt.Sprintf("A variação %s tem saldo em estoque. Desative-a em vez de remover.", v.Sku))
		}
		removed = append(removed, v.ID)
	}
	if err := q.SoftDeleteVariants(ctx, removed); err != nil {
		return fmt.Errorf("catalog: remover variações: %w", err)
	}

	for _, v := range current {
		byKey[v.OptionsKey] = v
	}
	for i, v := range r.variants {
		position := int32(i)
		if old, ok := byKey[v.key]; ok {
			sku := v.SKU
			if sku == "" {
				sku = old.Sku
			}
			if err := q.UpdateVariant(ctx, dbgen.UpdateVariantParams{
				ID: old.ID, Sku: sku, PriceCents: int4(v.PriceCents), MinStock: int32(v.MinStock), //nolint:gosec // validado
				Status: v.Status, Position: position,
			}); err != nil {
				return variantError(err, i)
			}
			continue
		}
		sku := v.SKU
		if sku == "" {
			sku = v.autoSKU
		}
		id, err := q.CreateVariant(ctx, dbgen.CreateVariantParams{
			ProductID: productID, Sku: sku, OptionsKey: v.key, PriceCents: int4(v.PriceCents),
			MinStock: int32(v.MinStock), Status: v.Status, Position: position, //nolint:gosec // validado
		})
		if err != nil {
			return variantError(err, i)
		}
		for _, o := range v.options {
			o.VariantID = id
			if err := q.CreateVariantOption(ctx, o); err != nil {
				return fmt.Errorf("catalog: gravar opção da variação: %w", err)
			}
		}
	}
	return nil
}

// CreateProduct cria um produto, sempre fora do site (publicar é outra permissão).
func (s *Service) CreateProduct(ctx context.Context, in ProductInput) (uuid.UUID, error) {
	in, err := in.clean()
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		r, err := resolve(ctx, q, in, nil, nil)
		if err != nil {
			return err
		}
		p, err := q.CreateProduct(ctx, dbgen.CreateProductParams{
			Name: in.Name, Slug: in.Slug, Kind: in.Kind, Summary: in.Summary, Description: in.Description,
			Includes: in.Includes, PriceCents: int4(in.PriceCents), MadeToOrder: in.MadeToOrder,
			TrackStock: in.TrackStock, Status: in.Status, Position: int32(in.Position), //nolint:gosec // validada
		})
		if err != nil {
			return productError(err)
		}
		id = p.ID
		if err := writeDetails(ctx, q, p.ID, r); err != nil {
			return err
		}
		after, err := snapshot(ctx, q, p)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "product.create", EntityType: "product", EntityID: p.ID, Changes: audit.Diff(nil, after)})
	})
	return id, err
}

func lockProduct(ctx context.Context, q *dbgen.Queries, id uuid.UUID) (dbgen.Product, error) {
	p, err := q.GetProductForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, httpx.NotFound("Produto não encontrado.")
	}
	if err != nil {
		return p, fmt.Errorf("catalog: ler produto: %w", err)
	}
	return p, nil
}

// requireNoStock trava as variações e recusa com 409 se alguma tiver saldo.
func requireNoStock(ctx context.Context, q *dbgen.Queries, productID uuid.UUID, message string) error {
	variants, err := q.LockProductVariants(ctx, productID)
	if err != nil {
		return fmt.Errorf("catalog: travar variações: %w", err)
	}
	for _, v := range variants {
		if v.StockQuantity > 0 {
			return httpx.Conflict(message)
		}
	}
	return nil
}

// inUse devolve as opções e os atributos que o produto já tem.
func inUse(ctx context.Context, q *dbgen.Queries, id uuid.UUID) (options, attributes map[uuid.UUID]bool, err error) {
	options, attributes = map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
	chosen, err := q.ListVariantOptions(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("catalog: listar opções do produto: %w", err)
	}
	for _, o := range chosen {
		options[o.OptionID], attributes[o.AttributeID] = true, true
	}
	values, err := q.ListAttributeValues(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("catalog: listar atributos do produto: %w", err)
	}
	for _, v := range values {
		attributes[v.AttributeID] = true
		if v.OptionID.Valid {
			options[v.OptionID.UUID] = true
		}
	}
	return options, attributes, nil
}

// UpdateProduct edita o produto e a grade de variações.
func (s *Service) UpdateProduct(ctx context.Context, id uuid.UUID, in ProductInput) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		p, err := lockProduct(ctx, q, id)
		if err != nil {
			return err
		}
		if in.Slug == "" {
			in.Slug = p.Slug
		}
		in, err := in.clean()
		if err != nil {
			return err
		}
		used, usedAttributes, err := inUse(ctx, q, id)
		if err != nil {
			return err
		}
		r, err := resolve(ctx, q, in, used, usedAttributes)
		if err != nil {
			return err
		}
		before, err := snapshot(ctx, q, p)
		if err != nil {
			return err
		}
		if p.TrackStock && !in.TrackStock {
			if err := requireNoStock(ctx, q, id, "Zere o estoque antes de desligar o controle."); err != nil {
				return err
			}
		}
		p.Name, p.Slug, p.Kind, p.Summary, p.Description = in.Name, in.Slug, in.Kind, in.Summary, in.Description
		p.Includes, p.PriceCents, p.MadeToOrder, p.TrackStock = in.Includes, int4(in.PriceCents), in.MadeToOrder, in.TrackStock
		p.Status, p.Position = in.Status, int32(in.Position) //nolint:gosec // validada
		if err := q.UpdateProduct(ctx, dbgen.UpdateProductParams{
			ID: id, Name: p.Name, Slug: p.Slug, Kind: p.Kind, Summary: p.Summary, Description: p.Description,
			Includes: p.Includes, PriceCents: p.PriceCents, MadeToOrder: p.MadeToOrder, TrackStock: p.TrackStock,
			Status: p.Status, Position: p.Position,
		}); err != nil {
			return productError(err)
		}
		if err := writeDetails(ctx, q, id, r); err != nil {
			return err
		}
		after, err := snapshot(ctx, q, p)
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{Action: "product.update", EntityType: "product", EntityID: id, Changes: audit.Diff(before, after)}); err != nil {
			return err
		}
		return s.Changed(ctx, tx)
	})
	if err == nil {
		s.Refresh(ctx)
	}
	return err
}

// SetPublication publica o produto no site ou o tira do ar.
func (s *Service) SetPublication(ctx context.Context, id uuid.UUID, published bool) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		p, err := lockProduct(ctx, q, id)
		if err != nil || p.Published == published {
			return err
		}
		if published && p.Status != statusActive {
			return httpx.Conflict("Ative o produto antes de publicar.")
		}
		if err := q.SetProductPublished(ctx, dbgen.SetProductPublishedParams{ID: id, Published: published}); err != nil {
			return fmt.Errorf("catalog: publicar: %w", err)
		}
		action := "product.unpublish"
		if published {
			action = "product.publish"
		}
		changes := audit.Changes{"published": {From: p.Published, To: published}}
		if err := audit.Record(ctx, tx, audit.Entry{Action: action, EntityType: "product", EntityID: id, Changes: changes}); err != nil {
			return err
		}
		return s.Changed(ctx, tx)
	})
	if err == nil {
		s.Refresh(ctx)
	}
	return err
}

// DeleteProduct exclui (logicamente) o produto e as variações.
func (s *Service) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		p, err := lockProduct(ctx, q, id)
		if err != nil {
			return err
		}
		before, err := snapshot(ctx, q, p)
		if err != nil {
			return err
		}
		if err := requireNoStock(ctx, q, id, "O produto tem saldo em estoque. Zere o estoque ou desative o produto."); err != nil {
			return err
		}
		if err := q.SoftDeleteProductVariants(ctx, id); err != nil {
			return fmt.Errorf("catalog: excluir variações: %w", err)
		}
		if err := q.SoftDeleteProduct(ctx, id); err != nil {
			return fmt.Errorf("catalog: excluir produto: %w", err)
		}
		if err := audit.Record(ctx, tx, audit.Entry{Action: "product.delete", EntityType: "product", EntityID: id, Changes: audit.Diff(before, nil)}); err != nil {
			return err
		}
		return s.Changed(ctx, tx)
	})
	if err == nil {
		s.Refresh(ctx)
	}
	return err
}
