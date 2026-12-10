-- ---------------------------------------------------------------- atributos

-- name: ListAttributes :many
SELECT a.*,
  (SELECT count(*) FROM attribute_options o WHERE o.attribute_id = a.id AND o.deleted_at IS NULL) AS option_count,
  count(*) OVER () AS total
FROM attributes a
WHERE a.deleted_at IS NULL
  AND (sqlc.narg('input_type')::text IS NULL OR a.input_type = sqlc.narg('input_type'))
  AND (sqlc.narg('status')::text IS NULL OR a.status = sqlc.narg('status'))
  AND (sqlc.narg('is_variant')::boolean IS NULL OR a.is_variant = sqlc.narg('is_variant'))
  AND (sqlc.narg('q')::text IS NULL OR unaccent(a.name || ' ' || a.slug) ILIKE unaccent(sqlc.narg('q')))
ORDER BY
  CASE WHEN @sort::text = 'name' THEN a.name END,
  CASE WHEN @sort::text = '-name' THEN a.name END DESC,
  CASE WHEN @sort::text = '-position' THEN a.position END DESC,
  a.position, a.name, a.id
LIMIT @page_limit OFFSET @page_offset;

-- name: ListFormAttributes :many
SELECT * FROM attributes WHERE deleted_at IS NULL ORDER BY position, name, id;

-- name: GetAttribute :one
SELECT * FROM attributes WHERE id = @id AND deleted_at IS NULL;

-- name: GetAttributeForUpdate :one
SELECT * FROM attributes WHERE id = @id AND deleted_at IS NULL FOR UPDATE;

-- name: LockAttributes :many
-- Trava de leitura: o atributo não muda enquanto um produto o referencia.
SELECT * FROM attributes WHERE id = ANY(@ids::uuid[]) AND deleted_at IS NULL ORDER BY id FOR SHARE;

-- name: CreateAttribute :one
INSERT INTO attributes (name, slug, input_type, is_variant, status, position)
VALUES (@name, @slug, @input_type, @is_variant, @status, @position)
RETURNING *;

-- name: UpdateAttribute :exec
UPDATE attributes
SET name = @name, slug = @slug, input_type = @input_type, is_variant = @is_variant,
    status = @status, position = @position
WHERE id = @id;

-- name: SoftDeleteAttribute :exec
UPDATE attributes SET deleted_at = now() WHERE id = @id;

-- name: AttributeInUse :one
SELECT EXISTS (
  SELECT 1 FROM variant_options vo
  JOIN product_variants v ON v.id = vo.variant_id AND v.deleted_at IS NULL
  JOIN products p ON p.id = v.product_id AND p.deleted_at IS NULL
  WHERE vo.attribute_id = @attribute_id
  UNION ALL
  SELECT 1 FROM product_attribute_values pav
  JOIN products p ON p.id = pav.product_id AND p.deleted_at IS NULL
  WHERE pav.attribute_id = @attribute_id
);

-- name: ListUsedOptionIDs :many
SELECT vo.option_id FROM variant_options vo
JOIN product_variants v ON v.id = vo.variant_id AND v.deleted_at IS NULL
JOIN products p ON p.id = v.product_id AND p.deleted_at IS NULL
WHERE vo.attribute_id = @attribute_id
UNION
SELECT pav.option_id::uuid FROM product_attribute_values pav
JOIN products p ON p.id = pav.product_id AND p.deleted_at IS NULL
WHERE pav.attribute_id = @attribute_id AND pav.option_id IS NOT NULL;

-- name: ListOptions :many
SELECT * FROM attribute_options
WHERE attribute_id = ANY(@attribute_ids::uuid[]) AND deleted_at IS NULL
ORDER BY position, id;

-- name: CreateOption :exec
INSERT INTO attribute_options (attribute_id, label, slug, color_hex, position, status)
VALUES (@attribute_id, @label, @slug, @color_hex, @position, @status);

-- name: UpdateOption :exec
UPDATE attribute_options
SET label = @label, slug = @slug, color_hex = @color_hex, position = @position, status = @status
WHERE id = @id;

-- name: SoftDeleteOptions :exec
UPDATE attribute_options SET deleted_at = now()
WHERE id = ANY(@ids::uuid[]) AND deleted_at IS NULL;

-- ----------------------------------------------------------------- produtos

-- name: ListProducts :many
SELECT p.id, p.name, p.slug, p.kind, p.status, p.published, p.made_to_order, p.track_stock, p.created_at,
  COALESCE(s.price_cents, p.price_cents, 0)::integer AS price_cents,
  s.stock_quantity, s.variant_count, s.low_stock,
  COALESCE(i.storage_key, '')::text AS cover_key, COALESCE(i.alt, '')::text AS cover_alt,
  count(*) OVER () AS total
FROM products p
CROSS JOIN LATERAL (
  SELECT
    min(COALESCE(v.price_cents, p.price_cents)) FILTER (WHERE v.status = 'active') AS price_cents,
    COALESCE(sum(v.stock_quantity), 0)::bigint AS stock_quantity,
    count(*) FILTER (WHERE v.options_key <> '') AS variant_count,
    COALESCE(bool_or(p.track_stock AND v.status = 'active' AND v.stock_quantity < v.min_stock), false)::boolean AS low_stock
  FROM product_variants v WHERE v.product_id = p.id AND v.deleted_at IS NULL
) s
LEFT JOIN LATERAL (
  SELECT storage_key, alt FROM product_images WHERE product_id = p.id ORDER BY position, id LIMIT 1
) i ON true
WHERE p.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR p.status = sqlc.narg('status'))
  AND (sqlc.narg('kind')::text IS NULL OR p.kind = sqlc.narg('kind'))
  AND (sqlc.narg('published')::boolean IS NULL OR p.published = sqlc.narg('published'))
  AND (sqlc.narg('track_stock')::boolean IS NULL OR p.track_stock = sqlc.narg('track_stock'))
  AND (sqlc.narg('low_stock')::boolean IS NULL OR s.low_stock = sqlc.narg('low_stock'))
  AND (sqlc.narg('q')::text IS NULL
       OR unaccent(p.name || ' ' || p.slug) ILIKE unaccent(sqlc.narg('q'))
       OR EXISTS (SELECT 1 FROM product_variants v WHERE v.product_id = p.id AND v.deleted_at IS NULL
                  AND v.sku ILIKE sqlc.narg('q')))
ORDER BY
  CASE WHEN @sort::text = 'name' THEN p.name END,
  CASE WHEN @sort::text = '-name' THEN p.name END DESC,
  CASE WHEN @sort::text = 'position' THEN p.position END,
  CASE WHEN @sort::text = '-position' THEN p.position END DESC,
  CASE WHEN @sort::text = 'createdAt' THEN p.created_at END,
  CASE WHEN @sort::text = '-createdAt' THEN p.created_at END DESC,
  p.name, p.id
LIMIT @page_limit OFFSET @page_offset;

-- name: ListPublicProducts :many
-- Contrato da landing: disponível = publicado, ativo, com alguma variação ativa
-- e, quando controla estoque e não é sob encomenda, com saldo.
SELECT p.id, p.slug, p.name, p.kind, p.summary, p.includes, p.made_to_order,
  COALESCE(s.price_cents, p.price_cents, 0)::integer AS price_cents,
  COALESCE(i.storage_key, '')::text AS cover_key, COALESCE(i.alt, '')::text AS cover_alt
FROM products p
CROSS JOIN LATERAL (
  SELECT
    min(COALESCE(v.price_cents, p.price_cents)) AS price_cents,
    COALESCE(sum(v.stock_quantity), 0)::bigint AS stock_quantity,
    count(*) AS active_count
  FROM product_variants v WHERE v.product_id = p.id AND v.deleted_at IS NULL AND v.status = 'active'
) s
LEFT JOIN LATERAL (
  SELECT storage_key, alt FROM product_images WHERE product_id = p.id ORDER BY position, id LIMIT 1
) i ON true
WHERE p.deleted_at IS NULL AND p.published AND p.status = 'active'
  AND s.active_count > 0
  AND (NOT p.track_stock OR p.made_to_order OR s.stock_quantity > 0)
ORDER BY p.position, p.name, p.id;

-- name: GetProduct :one
SELECT * FROM products WHERE id = @id AND deleted_at IS NULL;

-- name: GetProductForUpdate :one
SELECT * FROM products WHERE id = @id AND deleted_at IS NULL FOR UPDATE;

-- name: CreateProduct :one
INSERT INTO products (name, slug, kind, summary, description, includes, price_cents,
                      made_to_order, track_stock, status, position)
VALUES (@name, @slug, @kind, @summary, @description, @includes, @price_cents,
        @made_to_order, @track_stock, @status, @position)
RETURNING *;

-- name: UpdateProduct :exec
UPDATE products
SET name = @name, slug = @slug, kind = @kind, summary = @summary, description = @description,
    includes = @includes, price_cents = @price_cents, made_to_order = @made_to_order,
    track_stock = @track_stock, status = @status, position = @position
WHERE id = @id;

-- name: SetProductPublished :exec
UPDATE products
SET published = @published::boolean,
    published_at = CASE WHEN @published::boolean THEN COALESCE(published_at, now()) ELSE published_at END
WHERE id = @id;

-- name: SoftDeleteProduct :exec
UPDATE products SET deleted_at = now(), published = false WHERE id = @id;

-- name: SoftDeleteProductVariants :exec
UPDATE product_variants SET deleted_at = now() WHERE product_id = @product_id AND deleted_at IS NULL;

-- name: ListVariants :many
SELECT * FROM product_variants WHERE product_id = @product_id AND deleted_at IS NULL ORDER BY position, id;

-- name: LockProductVariants :many
-- Mesma ordem de trava das movimentações de estoque (por id), para não haver
-- deadlock; o saldo lido aqui não muda até o fim da transação.
SELECT * FROM product_variants WHERE product_id = @product_id AND deleted_at IS NULL ORDER BY id FOR UPDATE;

-- name: ListVariantOptions :many
SELECT vo.variant_id, vo.attribute_id, vo.option_id, a.name AS attribute_name, o.label AS option_label
FROM variant_options vo
JOIN product_variants v ON v.id = vo.variant_id AND v.deleted_at IS NULL
JOIN attributes a ON a.id = vo.attribute_id
JOIN attribute_options o ON o.id = vo.option_id
WHERE v.product_id = @product_id
ORDER BY a.position, a.name, a.id;

-- name: CreateVariant :one
INSERT INTO product_variants (product_id, sku, options_key, price_cents, min_stock, status, position)
VALUES (@product_id, @sku, @options_key, @price_cents, @min_stock, @status, @position)
RETURNING id;

-- name: UpdateVariant :exec
UPDATE product_variants
SET sku = @sku, price_cents = @price_cents, min_stock = @min_stock, status = @status, position = @position
WHERE id = @id;

-- name: SoftDeleteVariants :exec
UPDATE product_variants SET deleted_at = now() WHERE id = ANY(@ids::uuid[]);

-- name: CreateVariantOption :exec
INSERT INTO variant_options (variant_id, attribute_id, option_id)
VALUES (@variant_id, @attribute_id, @option_id);

-- name: ListAttributeValues :many
SELECT pav.attribute_id, pav.option_id, pav.value_text, a.name AS attribute_name,
  COALESCE(o.label, pav.value_text)::text AS display
FROM product_attribute_values pav
JOIN attributes a ON a.id = pav.attribute_id
LEFT JOIN attribute_options o ON o.id = pav.option_id
WHERE pav.product_id = @product_id
ORDER BY a.position, a.name, a.id;

-- name: DeleteAttributeValues :exec
DELETE FROM product_attribute_values WHERE product_id = @product_id;

-- name: CreateAttributeValue :exec
INSERT INTO product_attribute_values (product_id, attribute_id, option_id, value_text)
VALUES (@product_id, @attribute_id, @option_id, @value_text);

-- -------------------------------------------------------------------- fotos

-- name: ListImages :many
SELECT * FROM product_images WHERE product_id = @product_id ORDER BY position, id;

-- name: CreateImage :exec
INSERT INTO product_images (product_id, storage_key, alt, position, width, height)
VALUES (@product_id, @storage_key, @alt, @position, @width, @height);

-- name: UpdateImage :exec
UPDATE product_images SET alt = @alt, position = @position WHERE id = @id;

-- name: DeleteImage :exec
DELETE FROM product_images WHERE id = @id;

-- name: ListKnownStorageKeys :many
SELECT storage_key FROM product_images WHERE storage_key = ANY(@keys::text[]);
