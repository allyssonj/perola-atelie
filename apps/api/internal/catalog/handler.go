package catalog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/images"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/listing"
)

// Handler implementa as operações do catálogo.
type Handler struct {
	svc *Service
	q   *dbgen.Queries
}

// NewHandler cria o Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc, q: dbgen.New(svc.pool)} }

// ListPublicProducts: GET /v1/products.
func (h *Handler) ListPublicProducts(ctx context.Context, _ apigen.ListPublicProductsRequestObject) (apigen.ListPublicProductsResponseObject, error) {
	data, err := h.svc.PublicProducts(ctx)
	if err != nil {
		return nil, err
	}
	return apigen.ListPublicProducts200JSONResponse{Data: data}, nil
}

func boolFilter(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}

// ---------------------------------------------------------------- atributos

// ListAttributes: GET /v1/admin/attributes.
func (h *Handler) ListAttributes(ctx context.Context, req apigen.ListAttributesRequestObject) (apigen.ListAttributesResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "position", "position", "name")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListAttributesParams{
		InputType: listing.Optional(in.InputType), Status: listing.Optional(in.Status),
		IsVariant: boolFilter(in.IsVariant), Q: listing.Pattern(in.Q), Sort: sort,
	}
	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListAttributesRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return h.q.ListAttributes(ctx, params)
	}, func(r dbgen.ListAttributesRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("catalog: listar atributos: %w", err)
	}
	out := apigen.ListAttributes200JSONResponse{Data: make([]apigen.AttributeSummary, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.AttributeSummary{
			Id: r.ID, Name: r.Name, Slug: r.Slug, InputType: apigen.AttributeType(r.InputType), IsVariant: r.IsVariant,
			Status: apigen.RecordStatus(r.Status), Position: int(r.Position), OptionCount: r.OptionCount,
		})
	}
	return out, nil
}

// attributeDetail monta o detalhe, marcando o que está em uso.
func (h *Handler) attributeDetail(ctx context.Context, a dbgen.Attribute, options []dbgen.AttributeOption) (apigen.AttributeDetail, error) {
	out := apigen.AttributeDetail{
		Id: a.ID, Name: a.Name, Slug: a.Slug, InputType: apigen.AttributeType(a.InputType), IsVariant: a.IsVariant,
		Status: apigen.RecordStatus(a.Status), Position: int(a.Position), Options: []apigen.AttributeOption{},
	}
	used, err := h.q.AttributeInUse(ctx, a.ID)
	if err != nil {
		return out, fmt.Errorf("catalog: conferir uso: %w", err)
	}
	out.InUse = used
	inUse := map[uuid.UUID]bool{}
	if used {
		ids, err := h.q.ListUsedOptionIDs(ctx, a.ID)
		if err != nil {
			return out, fmt.Errorf("catalog: conferir uso das opções: %w", err)
		}
		for _, id := range ids {
			inUse[id] = true
		}
	}
	for _, o := range options {
		if o.AttributeID != a.ID {
			continue
		}
		out.Options = append(out.Options, apigen.AttributeOption{
			Id: o.ID, Label: o.Label, Slug: o.Slug, ColorHex: o.ColorHex,
			Status: apigen.RecordStatus(o.Status), InUse: inUse[o.ID],
		})
	}
	return out, nil
}

func (h *Handler) loadAttribute(ctx context.Context, id uuid.UUID) (apigen.AttributeDetail, error) {
	a, err := h.q.GetAttribute(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return apigen.AttributeDetail{}, httpx.NotFound("Atributo não encontrado.")
	}
	if err != nil {
		return apigen.AttributeDetail{}, fmt.Errorf("catalog: ler atributo: %w", err)
	}
	options, err := h.q.ListOptions(ctx, []uuid.UUID{id})
	if err != nil {
		return apigen.AttributeDetail{}, fmt.Errorf("catalog: listar opções: %w", err)
	}
	return h.attributeDetail(ctx, a, options)
}

// GetAttribute: GET /v1/admin/attributes/{id}.
func (h *Handler) GetAttribute(ctx context.Context, req apigen.GetAttributeRequestObject) (apigen.GetAttributeResponseObject, error) {
	out, err := h.loadAttribute(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.GetAttribute200JSONResponse(out), nil
}

// ListProductAttributes: GET /v1/admin/products/attributes.
func (h *Handler) ListProductAttributes(ctx context.Context, _ apigen.ListProductAttributesRequestObject) (apigen.ListProductAttributesResponseObject, error) {
	rows, err := h.q.ListFormAttributes(ctx)
	if err != nil {
		return nil, fmt.Errorf("catalog: listar atributos: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, a := range rows {
		ids = append(ids, a.ID)
	}
	options, err := h.q.ListOptions(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("catalog: listar opções: %w", err)
	}
	out := apigen.ListProductAttributes200JSONResponse{Data: make([]apigen.AttributeDetail, 0, len(rows))}
	for _, a := range rows {
		item, err := h.attributeDetail(ctx, a, options)
		if err != nil {
			return nil, err
		}
		out.Data = append(out.Data, item)
	}
	return out, nil
}

func attributeInput(in apigen.AttributeInput) AttributeInput {
	out := AttributeInput{
		Name: in.Name, InputType: string(in.InputType), IsVariant: in.IsVariant,
		Status: string(in.Status), Position: in.Position,
	}
	if in.Slug != nil {
		out.Slug = *in.Slug
	}
	for _, o := range in.Options {
		option := OptionInput{Label: o.Label, Status: string(o.Status)}
		if o.Id != nil {
			option.ID = *o.Id
		}
		if o.ColorHex != nil {
			option.ColorHex = *o.ColorHex
		}
		out.Options = append(out.Options, option)
	}
	return out
}

// CreateAttribute: POST /v1/admin/attributes.
func (h *Handler) CreateAttribute(ctx context.Context, req apigen.CreateAttributeRequestObject) (apigen.CreateAttributeResponseObject, error) {
	id, err := h.svc.CreateAttribute(ctx, attributeInput(*req.Body))
	if err != nil {
		return nil, err
	}
	out, err := h.loadAttribute(ctx, id)
	if err != nil {
		return nil, err
	}
	return apigen.CreateAttribute201JSONResponse(out), nil
}

// UpdateAttribute: PUT /v1/admin/attributes/{id}.
func (h *Handler) UpdateAttribute(ctx context.Context, req apigen.UpdateAttributeRequestObject) (apigen.UpdateAttributeResponseObject, error) {
	if err := h.svc.UpdateAttribute(ctx, req.Id, attributeInput(*req.Body)); err != nil {
		return nil, err
	}
	out, err := h.loadAttribute(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateAttribute200JSONResponse(out), nil
}

// DeleteAttribute: DELETE /v1/admin/attributes/{id}.
func (h *Handler) DeleteAttribute(ctx context.Context, req apigen.DeleteAttributeRequestObject) (apigen.DeleteAttributeResponseObject, error) {
	if err := h.svc.DeleteAttribute(ctx, req.Id); err != nil {
		return nil, err
	}
	return apigen.DeleteAttribute204Response{}, nil
}

// ----------------------------------------------------------------- produtos

// ListProducts: GET /v1/admin/products.
func (h *Handler) ListProducts(ctx context.Context, req apigen.ListProductsRequestObject) (apigen.ListProductsResponseObject, error) {
	in := req.Params
	page, err := listing.NewPage(in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	sort, err := listing.Sort(in.Sort, "name", "name", "position", "createdAt")
	if err != nil {
		return nil, err
	}
	params := dbgen.ListProductsParams{
		Status: listing.Optional(in.Status), Kind: listing.Optional(in.Kind), Published: boolFilter(in.Published),
		TrackStock: boolFilter(in.TrackStock), LowStock: boolFilter(in.LowStock), Q: listing.Pattern(in.Q), Sort: sort,
	}
	rows, meta, err := listing.Collect(page, func(limit, offset int32) ([]dbgen.ListProductsRow, error) {
		params.PageLimit, params.PageOffset = limit, offset
		return h.q.ListProducts(ctx, params)
	}, func(r dbgen.ListProductsRow) int64 { return r.Total })
	if err != nil {
		return nil, fmt.Errorf("catalog: listar produtos: %w", err)
	}
	out := apigen.ListProducts200JSONResponse{Data: make([]apigen.ProductSummary, 0, len(rows)), Meta: meta}
	for _, r := range rows {
		out.Data = append(out.Data, apigen.ProductSummary{
			Id: r.ID, Name: r.Name, Slug: r.Slug, Kind: apigen.ProductKind(r.Kind), Status: apigen.ProductStatus(r.Status),
			Published: r.Published, MadeToOrder: r.MadeToOrder, TrackStock: r.TrackStock, PriceCents: price(r.PriceCents),
			StockQuantity: r.StockQuantity, VariantCount: r.VariantCount, LowStock: r.LowStock,
			ImageUrl: h.svc.imageURL(r.CoverKey), ImageAlt: r.CoverAlt, CreatedAt: r.CreatedAt.UTC(),
		})
	}
	return out, nil
}

func (h *Handler) product(ctx context.Context, id uuid.UUID) (apigen.ProductDetail, error) {
	var out apigen.ProductDetail
	p, err := h.q.GetProduct(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, httpx.NotFound("Produto não encontrado.")
	}
	if err != nil {
		return out, fmt.Errorf("catalog: ler produto: %w", err)
	}
	variants, err := h.q.ListVariants(ctx, id)
	if err != nil {
		return out, fmt.Errorf("catalog: listar variações: %w", err)
	}
	chosen, err := h.q.ListVariantOptions(ctx, id)
	if err != nil {
		return out, fmt.Errorf("catalog: listar opções: %w", err)
	}
	values, err := h.q.ListAttributeValues(ctx, id)
	if err != nil {
		return out, fmt.Errorf("catalog: listar atributos do produto: %w", err)
	}
	photos, err := h.q.ListImages(ctx, id)
	if err != nil {
		return out, fmt.Errorf("catalog: listar fotos: %w", err)
	}

	out = apigen.ProductDetail{
		Id: p.ID, Name: p.Name, Slug: p.Slug, Kind: apigen.ProductKind(p.Kind), Status: apigen.ProductStatus(p.Status),
		Published: p.Published, PublishedAt: p.PublishedAt, MadeToOrder: p.MadeToOrder, TrackStock: p.TrackStock,
		BasePriceCents: int8Ptr(p.PriceCents), Summary: p.Summary, Description: p.Description, Includes: p.Includes,
		Position: int(p.Position), CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(),
		AttributeValues: make([]apigen.ProductAttributeValue, 0, len(values)),
		Variants:        make([]apigen.ProductVariant, 0, len(variants)),
		Images:          make([]apigen.ProductImage, 0, len(photos)),
	}
	for _, v := range values {
		item := apigen.ProductAttributeValue{
			AttributeId: v.AttributeID, AttributeName: v.AttributeName, Display: v.Display, Value: v.ValueText,
		}
		if v.OptionID.Valid {
			item.OptionId = &v.OptionID.UUID
		}
		out.AttributeValues = append(out.AttributeValues, item)
	}
	for _, v := range variants {
		item := apigen.ProductVariant{
			Id: v.ID, Sku: v.Sku, PriceCents: int8Ptr(v.PriceCents), MinStock: int(v.MinStock),
			StockQuantity: int(v.StockQuantity), Status: apigen.RecordStatus(v.Status),
			IsDefault: v.OptionsKey == "", OptionIds: []uuid.UUID{},
		}
		for _, o := range chosen {
			if o.VariantID != v.ID {
				continue
			}
			if item.Name != "" {
				item.Name += " / "
			}
			item.Name += o.OptionLabel
			item.OptionIds = append(item.OptionIds, o.OptionID)
		}
		// Preço de vitrine: o menor entre as variações ativas.
		effective := item.PriceCents
		if effective == nil {
			effective = out.BasePriceCents
		}
		if item.Status == statusActive && effective != nil && (out.PriceCents == nil || *effective < *out.PriceCents) {
			out.PriceCents = effective
		}
		out.Variants = append(out.Variants, item)
	}
	for _, i := range photos {
		out.Images = append(out.Images, apigen.ProductImage{
			Id: i.ID, Url: h.svc.storage.URL(i.StorageKey), Alt: i.Alt, Width: int(i.Width), Height: int(i.Height),
		})
	}
	return out, nil
}

// GetProduct: GET /v1/admin/products/{id}.
func (h *Handler) GetProduct(ctx context.Context, req apigen.GetProductRequestObject) (apigen.GetProductResponseObject, error) {
	out, err := h.product(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.GetProduct200JSONResponse(out), nil
}

func productInput(in apigen.ProductInput) ProductInput {
	out := ProductInput{
		Name: in.Name, Kind: string(in.Kind), Summary: in.Summary, Status: string(in.Status), Includes: in.Includes,
		PriceCents: in.PriceCents, MadeToOrder: in.MadeToOrder, TrackStock: in.TrackStock, Position: in.Position,
	}
	if in.Slug != nil {
		out.Slug = *in.Slug
	}
	if in.Description != nil {
		out.Description = *in.Description
	}
	for _, v := range in.AttributeValues {
		value := ValueInput{AttributeID: v.AttributeId}
		if v.OptionId != nil {
			value.OptionID = *v.OptionId
		}
		if v.Value != nil {
			value.Value = *v.Value
		}
		out.Values = append(out.Values, value)
	}
	for _, v := range in.Variants {
		variant := VariantInput{OptionIDs: v.OptionIds, PriceCents: v.PriceCents, MinStock: v.MinStock, Status: string(v.Status)}
		if v.Sku != nil {
			variant.SKU = *v.Sku
		}
		out.Variants = append(out.Variants, variant)
	}
	return out
}

// CreateProduct: POST /v1/admin/products.
func (h *Handler) CreateProduct(ctx context.Context, req apigen.CreateProductRequestObject) (apigen.CreateProductResponseObject, error) {
	id, err := h.svc.CreateProduct(ctx, productInput(*req.Body))
	if err != nil {
		return nil, err
	}
	out, err := h.product(ctx, id)
	if err != nil {
		return nil, err
	}
	return apigen.CreateProduct201JSONResponse(out), nil
}

// UpdateProduct: PUT /v1/admin/products/{id}.
func (h *Handler) UpdateProduct(ctx context.Context, req apigen.UpdateProductRequestObject) (apigen.UpdateProductResponseObject, error) {
	if err := h.svc.UpdateProduct(ctx, req.Id, productInput(*req.Body)); err != nil {
		return nil, err
	}
	out, err := h.product(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateProduct200JSONResponse(out), nil
}

// DeleteProduct: DELETE /v1/admin/products/{id}.
func (h *Handler) DeleteProduct(ctx context.Context, req apigen.DeleteProductRequestObject) (apigen.DeleteProductResponseObject, error) {
	if err := h.svc.DeleteProduct(ctx, req.Id); err != nil {
		return nil, err
	}
	return apigen.DeleteProduct204Response{}, nil
}

// SetProductPublication: PUT /v1/admin/products/{id}/publication.
func (h *Handler) SetProductPublication(ctx context.Context, req apigen.SetProductPublicationRequestObject) (apigen.SetProductPublicationResponseObject, error) {
	if err := h.svc.SetPublication(ctx, req.Id, req.Body.Published); err != nil {
		return nil, err
	}
	out, err := h.product(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.SetProductPublication200JSONResponse(out), nil
}

// ------------------------------------------------------------------- fotos

// readUpload lê as partes `alt` e `file`, em qualquer ordem.
func readUpload(r *multipart.Reader) (alt string, file []byte, err error) {
	malformed := &httpx.Error{Status: http.StatusBadRequest, Detail: "Envio malformado ou grande demais."}
	for {
		part, err := r.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", nil, malformed
		}
		var limit int64
		switch part.FormName() {
		case "alt":
			limit = 1 << 10
		case "file":
			limit = images.MaxBytes + 1
		default:
			continue
		}
		data, err := io.ReadAll(io.LimitReader(part, limit))
		if err != nil {
			return "", nil, malformed
		}
		if part.FormName() == "alt" {
			alt = string(data)
		} else {
			file = data
		}
	}
	if len(file) == 0 {
		return "", nil, httpx.Invalid("file", "required", "Escolha uma foto.")
	}
	return alt, file, nil
}

// AddProductImage: POST /v1/admin/products/{id}/images.
func (h *Handler) AddProductImage(ctx context.Context, req apigen.AddProductImageRequestObject) (apigen.AddProductImageResponseObject, error) {
	alt, file, err := readUpload(req.Body)
	if err != nil {
		return nil, err
	}
	if err := h.svc.AddImage(ctx, req.Id, alt, bytes.NewReader(file)); err != nil {
		return nil, err
	}
	out, err := h.product(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.AddProductImage201JSONResponse(out), nil
}

// UpdateProductImages: PUT /v1/admin/products/{id}/images.
func (h *Handler) UpdateProductImages(ctx context.Context, req apigen.UpdateProductImagesRequestObject) (apigen.UpdateProductImagesResponseObject, error) {
	edits := make([]ImageEdit, 0, len(req.Body.Images))
	for _, i := range req.Body.Images {
		edits = append(edits, ImageEdit{ID: i.Id, Alt: i.Alt})
	}
	if err := h.svc.ArrangeImages(ctx, req.Id, edits); err != nil {
		return nil, err
	}
	out, err := h.product(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateProductImages200JSONResponse(out), nil
}

// DeleteProductImage: DELETE /v1/admin/products/{id}/images/{imageId}.
func (h *Handler) DeleteProductImage(ctx context.Context, req apigen.DeleteProductImageRequestObject) (apigen.DeleteProductImageResponseObject, error) {
	if err := h.svc.DeleteImage(ctx, req.Id, req.ImageId); err != nil {
		return nil, err
	}
	out, err := h.product(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apigen.DeleteProductImage200JSONResponse(out), nil
}
