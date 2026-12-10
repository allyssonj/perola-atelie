-- ---------------------------------------------------------------- usuários

-- name: CreateUser :one
INSERT INTO users (name, email, status, created_by)
VALUES (@name, @email, @status, sqlc.narg('created_by'))
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = @id AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = @email AND deleted_at IS NULL;

-- name: GetUserByEmailForUpdate :one
SELECT * FROM users WHERE email = @email AND deleted_at IS NULL FOR UPDATE;

-- name: SetUserPassword :exec
-- Define a senha (convite, redefinição ou troca): ativa a conta e zera as falhas.
UPDATE users
SET password_hash = @password_hash,
    status = 'active',
    failed_login_count = 0,
    locked_until = NULL
WHERE id = @id;

-- name: UpdatePasswordHash :exec
-- Re-hash transparente quando os parâmetros do Argon2id mudam.
UPDATE users SET password_hash = @password_hash WHERE id = @id;

-- name: RegisterLoginFailure :one
UPDATE users
SET failed_login_count = failed_login_count + 1
WHERE id = @id
RETURNING failed_login_count;

-- name: LockUserUntil :exec
UPDATE users SET locked_until = @locked_until WHERE id = @id;

-- name: RegisterLoginSuccess :exec
UPDATE users
SET failed_login_count = 0, locked_until = NULL, last_login_at = @now
WHERE id = @id;

-- name: SetPendingTOTP :exec
UPDATE users
SET totp_secret_enc = @totp_secret_enc, totp_last_step = NULL
WHERE id = @id AND totp_enabled_at IS NULL;

-- name: EnableTOTP :exec
UPDATE users
SET totp_enabled_at = @now, totp_last_step = @step
WHERE id = @id AND totp_enabled_at IS NULL AND totp_secret_enc IS NOT NULL;

-- name: DisableTOTP :exec
UPDATE users
SET totp_secret_enc = NULL, totp_enabled_at = NULL, totp_last_step = NULL
WHERE id = @id;

-- name: ConsumeTOTPStep :execrows
-- Aceita o passo só se for maior que o último usado (anti-repetição, atômico).
UPDATE users
SET totp_last_step = @step
WHERE id = @id AND (totp_last_step IS NULL OR totp_last_step < @step);

-- ----------------------------------------------------------------- sessões

-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, expires_at, idle_expires_at, restricted, ip, user_agent)
VALUES (@user_id, @token_hash, @expires_at, @idle_expires_at, @restricted, sqlc.narg('ip'), sqlc.narg('user_agent'))
RETURNING *;

-- name: GetSessionByTokenHash :one
SELECT * FROM sessions WHERE token_hash = @token_hash;

-- name: TouchSession :exec
UPDATE sessions
SET last_seen_at = @now, idle_expires_at = @idle_expires_at
WHERE id = @id AND revoked_at IS NULL;

-- name: UnrestrictSession :exec
UPDATE sessions SET restricted = false WHERE id = @id;

-- name: RevokeSession :execrows
UPDATE sessions SET revoked_at = @now
WHERE id = @id AND user_id = @user_id AND revoked_at IS NULL;

-- name: RevokeUserSessions :exec
UPDATE sessions SET revoked_at = @now
WHERE user_id = @user_id AND revoked_at IS NULL;

-- name: RevokeOtherUserSessions :exec
UPDATE sessions SET revoked_at = @now
WHERE user_id = @user_id AND id <> @keep_id AND revoked_at IS NULL;

-- name: ListActiveSessions :many
SELECT * FROM sessions
WHERE user_id = @user_id AND revoked_at IS NULL
  AND expires_at > @now AND idle_expires_at > @now
ORDER BY created_at DESC;

-- ------------------------------------------------- convites e redefinições

-- name: CreateUserToken :one
INSERT INTO user_tokens (user_id, kind, token_hash, expires_at, requested_ip)
VALUES (@user_id, @kind, @token_hash, @expires_at, sqlc.narg('requested_ip'))
RETURNING *;

-- name: GetUserTokenForUpdate :one
SELECT * FROM user_tokens WHERE token_hash = @token_hash AND kind = @kind FOR UPDATE;

-- name: UseUserToken :exec
UPDATE user_tokens SET used_at = @now WHERE id = @id AND used_at IS NULL;

-- name: InvalidateUserTokens :exec
-- Um pedido novo cancela os anteriores do mesmo tipo.
UPDATE user_tokens SET used_at = @now
WHERE user_id = @user_id AND kind = @kind AND used_at IS NULL;

-- ------------------------------------------------- códigos de recuperação

-- name: DeleteRecoveryCodes :exec
DELETE FROM user_recovery_codes WHERE user_id = @user_id;

-- name: InsertRecoveryCode :exec
INSERT INTO user_recovery_codes (user_id, code_hash) VALUES (@user_id, @code_hash);

-- name: UseRecoveryCode :execrows
UPDATE user_recovery_codes SET used_at = @now
WHERE user_id = @user_id AND code_hash = @code_hash AND used_at IS NULL;

-- name: CountUnusedRecoveryCodes :one
SELECT count(*) FROM user_recovery_codes WHERE user_id = @user_id AND used_at IS NULL;

-- ------------------------------------------------------- acesso efetivo

-- name: ListActiveRolesOfUser :many
SELECT r.* FROM roles r
JOIN user_roles ur ON ur.role_id = r.id
WHERE ur.user_id = @user_id AND r.status = 'active' AND r.deleted_at IS NULL
ORDER BY r.label;

-- name: ListEffectivePermissions :many
-- União das roles ativas. As exclusivas do super admin nunca vêm por vínculo.
SELECT DISTINCT p.slug FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
JOIN roles r ON r.id = rp.role_id AND r.status = 'active' AND r.deleted_at IS NULL
JOIN user_roles ur ON ur.role_id = r.id
WHERE ur.user_id = @user_id AND p.deprecated_at IS NULL AND NOT p.super_admin_only
ORDER BY p.slug;

-- name: ListPermissionSlugs :many
-- O super admin recebe o catálogo inteiro.
SELECT slug FROM permissions WHERE deprecated_at IS NULL ORDER BY slug;
