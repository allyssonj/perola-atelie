-- name: ListUsers :many
SELECT u.*, count(*) OVER () AS total FROM users u
WHERE u.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR u.status = sqlc.narg('status'))
  AND (sqlc.narg('two_factor')::boolean IS NULL OR (u.totp_enabled_at IS NOT NULL) = sqlc.narg('two_factor'))
  AND (sqlc.narg('role_id')::uuid IS NULL
       OR EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = u.id AND ur.role_id = sqlc.narg('role_id')))
  AND (sqlc.narg('q')::text IS NULL OR unaccent(u.name || ' ' || u.email::text) ILIKE unaccent(sqlc.narg('q')))
ORDER BY
  CASE WHEN @sort::text = 'name' THEN u.name END,
  CASE WHEN @sort::text = '-name' THEN u.name END DESC,
  CASE WHEN @sort::text = 'email' THEN u.email END,
  CASE WHEN @sort::text = '-email' THEN u.email END DESC,
  CASE WHEN @sort::text = 'createdAt' THEN u.created_at END,
  CASE WHEN @sort::text = '-createdAt' THEN u.created_at END DESC,
  CASE WHEN @sort::text = 'lastLoginAt' THEN u.last_login_at END NULLS LAST,
  CASE WHEN @sort::text = '-lastLoginAt' THEN u.last_login_at END DESC NULLS LAST,
  u.id
LIMIT @page_limit OFFSET @page_offset;

-- name: ListRolesOfUsers :many
SELECT ur.user_id, r.id, r.label, r.slug, r.status FROM user_roles ur
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
WHERE ur.user_id = ANY(@user_ids::uuid[])
ORDER BY r.label;

-- name: GetUserForUpdate :one
SELECT * FROM users WHERE id = @id AND deleted_at IS NULL FOR UPDATE;

-- name: UpdateUser :exec
UPDATE users SET name = @name, email = @email, status = @status WHERE id = @id;

-- name: CountRolesByIDs :one
SELECT count(*) FROM roles WHERE id = ANY(@ids::uuid[]) AND deleted_at IS NULL;

-- name: DeleteUserRolesNotIn :exec
DELETE FROM user_roles WHERE user_id = @user_id AND NOT (role_id = ANY(@role_ids::uuid[]));

-- name: InsertUserRoles :exec
INSERT INTO user_roles (user_id, role_id, assigned_by)
SELECT @user_id, unnest(@role_ids::uuid[]), sqlc.narg('assigned_by')
ON CONFLICT DO NOTHING;

-- name: CountOtherActiveSuperAdmins :one
SELECT count(*) FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.slug = 'super-admin' AND r.deleted_at IS NULL
WHERE u.status = 'active' AND u.deleted_at IS NULL AND u.id <> @user_id;

-- name: AnonymizeUser :exec
-- Exclusão lógica (LGPD): sobra só o id, para a auditoria continuar apontando.
UPDATE users
SET name = 'Usuário excluído', email = 'excluido-' || id::text || '@invalid', status = 'inactive',
    password_hash = NULL, totp_secret_enc = NULL, totp_enabled_at = NULL, totp_last_step = NULL,
    failed_login_count = 0, locked_until = NULL, last_login_at = NULL, deleted_at = now()
WHERE id = @id;

-- name: DeleteUserRoles :exec
DELETE FROM user_roles WHERE user_id = @user_id;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = @user_id;

-- name: DeleteUserTokens :exec
DELETE FROM user_tokens WHERE user_id = @user_id;

-- name: InvalidateAllUserTokens :exec
UPDATE user_tokens SET used_at = now() WHERE user_id = @user_id AND used_at IS NULL;
