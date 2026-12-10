-- +goose Up
-- +goose StatementBegin

-- Fornecedores (Fase 5). Campo opcional vazio é '' (menos o documento, que
-- precisa ser nulo para a unicidade).
CREATE TABLE suppliers (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  legal_name    text        NOT NULL,
  trade_name    text        NOT NULL DEFAULT '',
  document_type text,
  document      text,
  contact_name  text        NOT NULL DEFAULT '',
  phone         text        NOT NULL DEFAULT '',
  email         text        NOT NULL DEFAULT '',
  zip           text        NOT NULL DEFAULT '',
  street        text        NOT NULL DEFAULT '',
  number        text        NOT NULL DEFAULT '',
  complement    text        NOT NULL DEFAULT '',
  district      text        NOT NULL DEFAULT '',
  city          text        NOT NULL DEFAULT '',
  state         text        NOT NULL DEFAULT '',
  notes         text        NOT NULL DEFAULT '',
  status        text        NOT NULL DEFAULT 'active',
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz,

  CONSTRAINT suppliers_legal_name_check CHECK (char_length(legal_name) BETWEEN 2 AND 150),
  CONSTRAINT suppliers_document_check CHECK (
    (document IS NULL AND document_type IS NULL)
    OR (document IS NOT NULL AND document_type = 'cpf' AND document ~ '^[0-9]{11}$')
    OR (document IS NOT NULL AND document_type = 'cnpj' AND document ~ '^[0-9A-Z]{12}[0-9]{2}$')
  ),
  CONSTRAINT suppliers_status_check CHECK (status IN ('active', 'inactive'))
);

CREATE UNIQUE INDEX suppliers_document_active_key ON suppliers (document) WHERE deleted_at IS NULL;

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON suppliers
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE suppliers;

-- +goose StatementEnd
