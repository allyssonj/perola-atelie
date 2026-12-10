-- +goose Up
-- +goose StatementBegin

-- Extensões usadas pelos módulos seguintes:
--   citext   e-mail sem diferenciar maiúsculas (users.email)
--   unaccent busca sem acento
--   pg_trgm  busca por trechos (q=maria)
CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Gatilho padrão: toda tabela com updated_at ganha
--   CREATE TRIGGER set_updated_at BEFORE UPDATE ON <tabela>
--   FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION set_updated_at();
DROP EXTENSION IF EXISTS pg_trgm;
DROP EXTENSION IF EXISTS unaccent;
DROP EXTENSION IF EXISTS citext;
-- +goose StatementEnd
