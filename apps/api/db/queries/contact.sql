-- name: InsertContactMessage :one
INSERT INTO contact_messages (
  name, phone, email, interest, message, source,
  consent_at, consent_text_version, ip_hash
) VALUES (
  @name, @phone, sqlc.narg('email'), @interest, @message, @source,
  @consent_at, @consent_text_version, @ip_hash
)
RETURNING id, created_at;

-- name: GetContactMessage :one
SELECT * FROM contact_messages WHERE id = @id;

-- name: MarkContactMessageNotified :exec
UPDATE contact_messages
SET notified_at = now()
WHERE id = @id AND notified_at IS NULL;

-- name: ListContactMessages :many
SELECT m.*, count(*) OVER () AS total FROM contact_messages m
WHERE (sqlc.narg('status')::text IS NULL OR m.status = sqlc.narg('status'))
  AND (sqlc.narg('interest')::text IS NULL OR m.interest = sqlc.narg('interest'))
  AND (sqlc.narg('from_time')::timestamptz IS NULL OR m.created_at >= sqlc.narg('from_time'))
  AND (sqlc.narg('to_time')::timestamptz IS NULL OR m.created_at < sqlc.narg('to_time'))
  AND (sqlc.narg('q')::text IS NULL
       OR unaccent(m.name || ' ' || m.phone || ' ' || coalesce(m.email::text, '') || ' ' || m.message)
          ILIKE unaccent(sqlc.narg('q')))
ORDER BY
  CASE WHEN @sort::text = 'name' THEN m.name END,
  CASE WHEN @sort::text = '-name' THEN m.name END DESC,
  CASE WHEN @sort::text = 'status' THEN m.status END,
  CASE WHEN @sort::text = '-status' THEN m.status END DESC,
  CASE WHEN @sort::text = 'createdAt' THEN m.created_at END,
  m.created_at DESC, m.id DESC
LIMIT @page_limit OFFSET @page_offset;

-- name: GetContactMessageDetail :one
SELECT m.*, u.name AS handled_by_name FROM contact_messages m
LEFT JOIN users u ON u.id = m.handled_by
WHERE m.id = @id;

-- name: GetContactMessageForUpdate :one
SELECT * FROM contact_messages WHERE id = @id FOR UPDATE;

-- name: UpdateContactMessage :exec
UPDATE contact_messages
SET status = @status, notes = sqlc.narg('notes'), handled_by = @handled_by, handled_at = @handled_at
WHERE id = @id;

-- name: DeleteContactMessage :exec
DELETE FROM contact_messages WHERE id = @id;
