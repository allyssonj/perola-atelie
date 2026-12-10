-- name: ListSuppliers :many
SELECT s.*, count(*) OVER () AS total
FROM suppliers s
WHERE s.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR s.status = sqlc.narg('status'))
  AND (sqlc.narg('state')::text IS NULL OR s.state = sqlc.narg('state'))
  AND (sqlc.narg('document_type')::text IS NULL OR s.document_type = sqlc.narg('document_type'))
  AND (sqlc.narg('q')::text IS NULL
       OR unaccent(s.legal_name || ' ' || s.trade_name || ' ' || s.contact_name || ' ' || s.city) ILIKE unaccent(sqlc.narg('q'))
       OR s.document ILIKE sqlc.narg('document_q'))
ORDER BY
  CASE WHEN @sort::text = 'legalName' THEN s.legal_name END,
  CASE WHEN @sort::text = '-legalName' THEN s.legal_name END DESC,
  CASE WHEN @sort::text = 'createdAt' THEN s.created_at END,
  CASE WHEN @sort::text = '-createdAt' THEN s.created_at END DESC,
  s.legal_name, s.id
LIMIT @page_limit OFFSET @page_offset;

-- name: GetSupplier :one
SELECT * FROM suppliers WHERE id = @id AND deleted_at IS NULL;

-- name: GetSupplierForUpdate :one
SELECT * FROM suppliers WHERE id = @id AND deleted_at IS NULL FOR UPDATE;

-- name: CreateSupplier :one
INSERT INTO suppliers (legal_name, trade_name, document_type, document, contact_name, phone, email,
                       zip, street, number, complement, district, city, state, notes, status)
VALUES (@legal_name, @trade_name, @document_type, @document, @contact_name, @phone, @email,
        @zip, @street, @number, @complement, @district, @city, @state, @notes, @status)
RETURNING *;

-- name: UpdateSupplier :one
UPDATE suppliers
SET legal_name = @legal_name, trade_name = @trade_name, document_type = @document_type, document = @document,
    contact_name = @contact_name, phone = @phone, email = @email, zip = @zip, street = @street, number = @number,
    complement = @complement, district = @district, city = @city, state = @state, notes = @notes, status = @status
WHERE id = @id
RETURNING *;

-- name: GetSupplierForShare :one
-- Segura o fornecedor enquanto uma movimentação o referencia.
SELECT * FROM suppliers WHERE id = @id AND deleted_at IS NULL FOR SHARE;

-- name: ListSupplierOptions :many
SELECT id, legal_name FROM suppliers WHERE deleted_at IS NULL AND status = 'active' ORDER BY legal_name, id;

-- name: SupplierHasMovements :one
SELECT EXISTS (SELECT 1 FROM stock_movements WHERE supplier_id = @supplier_id);

-- name: SoftDeleteSupplier :exec
UPDATE suppliers SET deleted_at = now() WHERE id = @id;
