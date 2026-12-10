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
