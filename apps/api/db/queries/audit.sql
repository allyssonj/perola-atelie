-- name: InsertAuditLog :exec
INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, changes, ip, user_agent, request_id)
VALUES (sqlc.narg('actor_user_id'), @action, @entity_type, sqlc.narg('entity_id'), sqlc.narg('changes'),
        sqlc.narg('ip'), sqlc.narg('user_agent'), sqlc.narg('request_id'));

-- name: ListAuditLogs :many
SELECT a.*, u.name AS actor_name, count(*) OVER () AS total
FROM audit_logs a
LEFT JOIN users u ON u.id = a.actor_user_id
WHERE (sqlc.narg('actor_user_id')::uuid IS NULL OR a.actor_user_id = sqlc.narg('actor_user_id'))
  AND (sqlc.narg('action')::text IS NULL OR a.action = sqlc.narg('action'))
  AND (sqlc.narg('entity_type')::text IS NULL OR a.entity_type = sqlc.narg('entity_type'))
  AND (sqlc.narg('entity_id')::uuid IS NULL OR a.entity_id = sqlc.narg('entity_id'))
  AND (sqlc.narg('from_time')::timestamptz IS NULL OR a.created_at >= sqlc.narg('from_time'))
  AND (sqlc.narg('to_time')::timestamptz IS NULL OR a.created_at < sqlc.narg('to_time'))
  AND (sqlc.narg('q')::text IS NULL
       OR unaccent(a.action || ' ' || coalesce(u.name, '')) ILIKE unaccent(sqlc.narg('q')))
ORDER BY
  CASE WHEN @sort::text = 'createdAt' THEN a.created_at END,
  CASE WHEN @sort::text = 'createdAt' THEN a.id END,
  a.created_at DESC, a.id DESC
LIMIT @page_limit OFFSET @page_offset;

-- name: GetAuditLog :one
SELECT a.*, u.name AS actor_name FROM audit_logs a
LEFT JOIN users u ON u.id = a.actor_user_id
WHERE a.id = @id;

-- name: ScrubAuditPersonalData :exec
-- LGPD: tira nome e e-mail dos registros de um usuário excluído.
UPDATE audit_logs SET changes = changes - 'name' - 'email'
WHERE entity_type = 'user' AND entity_id = @entity_id AND changes IS NOT NULL;
