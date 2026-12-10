-- ----------------------------------------------------------- movimentações

-- name: LockStockVariants :many
-- Sempre na ordem dos ids: duas movimentações nunca se travam em ciclo.
SELECT v.id, v.sku, v.stock_quantity, v.avg_cost_cents, p.name AS product_name, p.track_stock
FROM product_variants v
JOIN products p ON p.id = v.product_id AND p.deleted_at IS NULL
WHERE v.id = ANY(@ids::uuid[]) AND v.deleted_at IS NULL
ORDER BY v.id
FOR UPDATE OF v;

-- name: SetVariantStock :exec
UPDATE product_variants SET stock_quantity = @stock_quantity, avg_cost_cents = @avg_cost_cents WHERE id = @id;

-- name: CreateStockMovement :one
INSERT INTO stock_movements (type, reason, supplier_id, document_number, occurred_at, notes, reverses_movement_id, created_by)
VALUES (@type, @reason, @supplier_id, @document_number, @occurred_at, @notes, @reverses_movement_id, @created_by)
RETURNING *;

-- name: CreateStockMovementItem :exec
INSERT INTO stock_movement_items (movement_id, variant_id, quantity, delta, unit_cost_cents, balance_after)
VALUES (@movement_id, @variant_id, @quantity, @delta, @unit_cost_cents, @balance_after);

-- name: GetStockMovementForUpdate :one
SELECT * FROM stock_movements WHERE id = @id FOR UPDATE;

-- name: MarkStockMovementReversed :exec
UPDATE stock_movements SET status = 'reversed', reversed_by_movement_id = @reversed_by WHERE id = @id;

-- name: UpdateStockMovementNotes :execrows
UPDATE stock_movements SET notes = @notes WHERE id = @id;

-- name: GetStockMovement :one
SELECT m.*,
  COALESCE(s.legal_name, '')::text AS supplier_name,
  u.name AS created_by_name,
  r.number AS reverses_number,
  rb.number AS reversed_by_number
FROM stock_movements m
JOIN users u ON u.id = m.created_by
LEFT JOIN suppliers s ON s.id = m.supplier_id
LEFT JOIN stock_movements r ON r.id = m.reverses_movement_id
LEFT JOIN stock_movements rb ON rb.id = m.reversed_by_movement_id
WHERE m.id = @id;

-- name: ListStockMovementItems :many
SELECT i.variant_id, i.quantity, i.delta, i.unit_cost_cents, i.balance_after,
  p.id AS product_id, p.name AS product_name, v.sku,
  COALESCE((SELECT string_agg(o.label, ' / ' ORDER BY a.position, a.name, a.id)
            FROM variant_options vo
            JOIN attributes a ON a.id = vo.attribute_id
            JOIN attribute_options o ON o.id = vo.option_id
            WHERE vo.variant_id = v.id), '')::text AS variant_name
FROM stock_movement_items i
JOIN product_variants v ON v.id = i.variant_id
JOIN products p ON p.id = v.product_id
WHERE i.movement_id = @movement_id
ORDER BY i.seq;

-- name: ListStockMovements :many
SELECT m.id, m.number, m.type, m.reason, m.status, m.occurred_at,
  COALESCE(s.legal_name, '')::text AS supplier_name,
  u.name AS created_by_name,
  r.number AS reverses_number,
  (SELECT count(*) FROM stock_movement_items i WHERE i.movement_id = m.id) AS item_count,
  (SELECT COALESCE(sum(i.quantity), 0) FROM stock_movement_items i WHERE i.movement_id = m.id)::bigint AS total_quantity,
  count(*) OVER () AS total
FROM stock_movements m
JOIN users u ON u.id = m.created_by
LEFT JOIN suppliers s ON s.id = m.supplier_id
LEFT JOIN stock_movements r ON r.id = m.reverses_movement_id
WHERE (sqlc.narg('type')::text IS NULL OR m.type = sqlc.narg('type'))
  AND (sqlc.narg('reason')::text IS NULL OR m.reason = sqlc.narg('reason'))
  AND (sqlc.narg('status')::text IS NULL OR m.status = sqlc.narg('status'))
  AND (sqlc.narg('supplier_id')::uuid IS NULL OR m.supplier_id = sqlc.narg('supplier_id'))
  AND (sqlc.narg('product_id')::uuid IS NULL OR EXISTS (
        SELECT 1 FROM stock_movement_items i JOIN product_variants v ON v.id = i.variant_id
        WHERE i.movement_id = m.id AND v.product_id = sqlc.narg('product_id')))
  AND (sqlc.narg('from_time')::timestamptz IS NULL OR m.occurred_at >= sqlc.narg('from_time'))
  AND (sqlc.narg('to_time')::timestamptz IS NULL OR m.occurred_at < sqlc.narg('to_time'))
  AND (sqlc.narg('q')::text IS NULL
       OR m.number::text ILIKE sqlc.narg('q')
       OR unaccent(m.document_number || ' ' || m.notes) ILIKE unaccent(sqlc.narg('q'))
       OR EXISTS (SELECT 1 FROM stock_movement_items i
                  JOIN product_variants v ON v.id = i.variant_id
                  JOIN products p ON p.id = v.product_id
                  WHERE i.movement_id = m.id AND unaccent(p.name || ' ' || v.sku) ILIKE unaccent(sqlc.narg('q'))))
ORDER BY
  CASE WHEN @sort::text = 'number' THEN m.number END,
  CASE WHEN @sort::text = 'occurredAt' THEN m.occurred_at END,
  CASE WHEN @sort::text = '-occurredAt' THEN m.occurred_at END DESC,
  m.number DESC
LIMIT @page_limit OFFSET @page_offset;

-- ------------------------------------------------------------------ posição

-- name: ListStock :many
-- Variações de produtos que controlam estoque. Também serve ao extrato (por id).
SELECT v.id AS variant_id, p.id AS product_id, p.name AS product_name, v.sku, v.stock_quantity, v.min_stock,
  v.avg_cost_cents, v.status,
  COALESCE((SELECT string_agg(o.label, ' / ' ORDER BY a.position, a.name, a.id)
            FROM variant_options vo
            JOIN attributes a ON a.id = vo.attribute_id
            JOIN attribute_options o ON o.id = vo.option_id
            WHERE vo.variant_id = v.id), '')::text AS variant_name,
  count(*) OVER () AS total,
  COALESCE(sum(v.stock_quantity::bigint * COALESCE(v.avg_cost_cents, 0)) OVER (), 0)::bigint AS total_value
FROM product_variants v
JOIN products p ON p.id = v.product_id AND p.deleted_at IS NULL AND p.track_stock
WHERE v.deleted_at IS NULL
  AND (sqlc.narg('variant_id')::uuid IS NULL OR v.id = sqlc.narg('variant_id'))
  AND (sqlc.narg('product_id')::uuid IS NULL OR p.id = sqlc.narg('product_id'))
  AND (sqlc.narg('below_min')::boolean IS NULL OR (v.stock_quantity < v.min_stock) = sqlc.narg('below_min'))
  AND (sqlc.narg('out_of_stock')::boolean IS NULL OR (v.stock_quantity = 0) = sqlc.narg('out_of_stock'))
  AND (sqlc.narg('q')::text IS NULL OR unaccent(p.name || ' ' || v.sku) ILIKE unaccent(sqlc.narg('q')))
ORDER BY
  CASE WHEN @sort::text = 'quantity' THEN v.stock_quantity END,
  CASE WHEN @sort::text = '-quantity' THEN v.stock_quantity END DESC,
  CASE WHEN @sort::text = 'value' THEN v.stock_quantity::bigint * COALESCE(v.avg_cost_cents, 0) END,
  CASE WHEN @sort::text = '-value' THEN v.stock_quantity::bigint * COALESCE(v.avg_cost_cents, 0) END DESC,
  CASE WHEN @sort::text = '-product' THEN p.name END DESC,
  p.name, v.position, v.id
LIMIT @page_limit OFFSET @page_offset;

-- name: ListStockStatement :many
SELECT m.id AS movement_id, m.number, m.type, m.reason, m.occurred_at, i.delta, i.balance_after,
  (m.reverses_movement_id IS NOT NULL)::boolean AS is_reversal,
  (m.status = 'reversed')::boolean AS reversed,
  count(*) OVER () AS total
FROM stock_movement_items i
JOIN stock_movements m ON m.id = i.movement_id
WHERE i.variant_id = @variant_id
ORDER BY i.seq DESC
LIMIT @page_limit OFFSET @page_offset;

-- ------------------------------------------------------------------ dashboard

-- name: ListStockFlow :many
-- Unidades que entraram e saíram por dia. Ajustes e estornos ficam de fora.
SELECT (m.occurred_at AT TIME ZONE @zone::text)::date AS day,
  COALESCE(sum(i.delta) FILTER (WHERE m.type = 'in'), 0)::bigint AS entered,
  COALESCE(-sum(i.delta) FILTER (WHERE m.type = 'out'), 0)::bigint AS exited
FROM stock_movements m
JOIN stock_movement_items i ON i.movement_id = m.id
WHERE m.status = 'posted' AND m.reverses_movement_id IS NULL AND m.type IN ('in', 'out')
  AND m.occurred_at >= @since
GROUP BY 1;
