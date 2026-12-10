-- Prazos de guarda de dados pessoais (LGPD). Usado pela tarefa diária.

-- name: AnonymizeArchivedContactMessages :execrows
-- Mantém interesse, situação e datas, que não identificam ninguém.
UPDATE contact_messages
SET name = '-', phone = '-', message = '-', email = NULL, ip_hash = NULL, notes = NULL, anonymized_at = now()
WHERE status = 'archived' AND anonymized_at IS NULL AND created_at < @before;

-- name: DeleteStaleSessions :execrows
-- Sessões guardam IP e navegador de quem é da equipe.
DELETE FROM sessions WHERE expires_at < @before OR revoked_at < @before::timestamptz;

-- name: DeleteStaleUserTokens :execrows
DELETE FROM user_tokens WHERE expires_at < @before OR used_at < @before::timestamptz;
