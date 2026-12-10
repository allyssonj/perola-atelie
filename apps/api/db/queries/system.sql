-- name: ServerTime :one
-- Hora do servidor do banco (UTC). Usada pelo GET /v1/status e pelos testes de integração.
SELECT now()::timestamptz AS server_time;
