-- ------------------------------------------------- catálogo de permissions

-- name: UpsertPermission :one
-- `created` é verdadeiro só quando a permission é nova (vai para a role `admin`).
INSERT INTO permissions (slug, label, module, description, super_admin_only)
VALUES (@slug, @label, @module, @description, @super_admin_only)
ON CONFLICT (slug) DO UPDATE
SET label = EXCLUDED.label, module = EXCLUDED.module, description = EXCLUDED.description,
    super_admin_only = EXCLUDED.super_admin_only, deprecated_at = NULL
RETURNING id, (xmax = 0)::boolean AS created;

-- name: DeprecatePermissionsNotIn :exec
UPDATE permissions SET deprecated_at = now()
WHERE deprecated_at IS NULL AND NOT (slug = ANY(@slugs::text[]));

-- name: GrantPermissionToRoleSlug :exec
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, @permission_id FROM roles r WHERE r.slug = @role_slug AND r.deleted_at IS NULL
ON CONFLICT DO NOTHING;

-- name: ListPermissions :many
SELECT p.*, count(*) OVER () AS total FROM permissions p
WHERE p.deprecated_at IS NULL
  AND (sqlc.narg('module')::text IS NULL OR p.module = sqlc.narg('module'))
  AND (sqlc.narg('q')::text IS NULL
       OR unaccent(p.label || ' ' || p.slug || ' ' || p.module) ILIKE unaccent(sqlc.narg('q')))
ORDER BY
  CASE WHEN @sort::text = 'label' THEN p.label END,
  CASE WHEN @sort::text = '-label' THEN p.label END DESC,
  CASE WHEN @sort::text = 'slug' THEN p.slug END,
  CASE WHEN @sort::text = '-slug' THEN p.slug END DESC,
  p.module, p.slug
LIMIT @page_limit OFFSET @page_offset;

-- name: GetPermission :one
SELECT * FROM permissions WHERE id = @id AND deprecated_at IS NULL;

-- name: ListRolesWithPermission :many
SELECT r.id, r.label, r.slug, r.status FROM roles r
WHERE r.deleted_at IS NULL
  AND (r.slug = 'super-admin'
       OR EXISTS (SELECT 1 FROM role_permissions rp WHERE rp.role_id = r.id AND rp.permission_id = @permission_id))
ORDER BY r.label;

-- name: CountAssignablePermissions :one
SELECT count(*) FROM permissions
WHERE id = ANY(@ids::uuid[]) AND deprecated_at IS NULL AND NOT super_admin_only;

-- ------------------------------------------------------------------- roles

-- name: ListRoles :many
SELECT r.*,
  (SELECT count(*) FROM user_roles ur JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
    WHERE ur.role_id = r.id) AS user_count,
  (SELECT count(*) FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id AND p.deprecated_at IS NULL
    WHERE rp.role_id = r.id) AS permission_count,
  count(*) OVER () AS total
FROM roles r
WHERE r.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR r.status = sqlc.narg('status'))
  AND (sqlc.narg('q')::text IS NULL OR unaccent(r.label || ' ' || r.slug) ILIKE unaccent(sqlc.narg('q')))
ORDER BY
  CASE WHEN @sort::text = 'label' THEN r.label END,
  CASE WHEN @sort::text = '-label' THEN r.label END DESC,
  CASE WHEN @sort::text = 'createdAt' THEN r.created_at END,
  CASE WHEN @sort::text = '-createdAt' THEN r.created_at END DESC,
  r.id
LIMIT @page_limit OFFSET @page_offset;

-- name: GetRole :one
SELECT * FROM roles WHERE id = @id AND deleted_at IS NULL;

-- name: GetRoleForUpdate :one
SELECT * FROM roles WHERE id = @id AND deleted_at IS NULL FOR UPDATE;

-- name: LockRoleBySlug :one
-- Serializa as mudanças que mexem no conjunto de super admins.
SELECT id FROM roles WHERE slug = @slug AND deleted_at IS NULL FOR UPDATE;

-- name: CreateRole :one
INSERT INTO roles (label, slug, status, description, require_2fa)
VALUES (@label, @slug, @status, @description, @require_2fa)
RETURNING *;

-- name: UpdateRole :exec
UPDATE roles
SET label = @label, slug = @slug, status = @status, description = @description, require_2fa = @require_2fa
WHERE id = @id;

-- name: SoftDeleteRole :exec
UPDATE roles SET deleted_at = now(), status = 'inactive' WHERE id = @id;

-- name: CountUsersOfRole :one
SELECT count(*) FROM user_roles ur
JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
WHERE ur.role_id = @role_id;

-- name: ListRolePermissions :many
SELECT p.* FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
WHERE rp.role_id = @role_id AND p.deprecated_at IS NULL
ORDER BY p.module, p.slug;

-- name: DeleteRolePermissions :exec
DELETE FROM role_permissions WHERE role_id = @role_id;

-- name: InsertRolePermissions :exec
INSERT INTO role_permissions (role_id, permission_id)
SELECT @role_id, unnest(@permission_ids::uuid[])
ON CONFLICT DO NOTHING;
