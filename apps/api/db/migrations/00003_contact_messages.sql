-- +goose Up
-- +goose StatementBegin

-- Mensagens do formulário de contato da landing (LGPD):
--   * consent_at / consent_text_version registram quando e qual texto foi aceito;
--   * ip_hash é HMAC do IP (nunca o IP);
--   * anonymized_at marca a mensagem já anonimizada (tarefa da Fase 8): por isso
--     as restrições de formato só valem enquanto ela não foi anonimizada.
CREATE TABLE contact_messages (
  id                   uuid PRIMARY KEY DEFAULT uuidv7(),
  name                 text        NOT NULL,
  phone                text        NOT NULL,
  email                citext,
  interest             text        NOT NULL,
  message              text        NOT NULL,
  source               text        NOT NULL DEFAULT 'landing-page',
  status               text        NOT NULL DEFAULT 'new',
  consent_at           timestamptz NOT NULL,
  consent_text_version text        NOT NULL,
  ip_hash              bytea,
  notes                text,
  -- Quem tratou a mensagem. A chave estrangeira para users entra na Fase 2.
  handled_by           uuid,
  handled_at           timestamptz,
  -- Quando o e-mail de aviso ao ateliê foi enviado (idempotência da tarefa).
  notified_at          timestamptz,
  anonymized_at        timestamptz,
  created_at           timestamptz NOT NULL DEFAULT now(),
  updated_at           timestamptz NOT NULL DEFAULT now(),

  CONSTRAINT contact_messages_interest_check
    CHECK (interest IN ('kit', 'avulso', 'personalizado', 'outro')),
  CONSTRAINT contact_messages_status_check
    CHECK (status IN ('new', 'read', 'answered', 'archived')),
  CONSTRAINT contact_messages_source_check
    CHECK (source ~ '^[a-z0-9-]{1,40}$'),
  CONSTRAINT contact_messages_consent_version_check
    CHECK (consent_text_version ~ '^[A-Za-z0-9._-]{1,32}$'),
  CONSTRAINT contact_messages_name_check
    CHECK (anonymized_at IS NOT NULL OR char_length(name) BETWEEN 2 AND 80),
  CONSTRAINT contact_messages_phone_check
    CHECK (anonymized_at IS NOT NULL OR phone ~ '^[0-9]{10,11}$'),
  CONSTRAINT contact_messages_email_check
    CHECK (email IS NULL OR char_length(email::text) <= 254),
  CONSTRAINT contact_messages_message_check
    CHECK (anonymized_at IS NOT NULL OR char_length(message) BETWEEN 10 AND 1000),
  CONSTRAINT contact_messages_ip_hash_check
    CHECK (ip_hash IS NULL OR octet_length(ip_hash) = 32)
);

CREATE INDEX contact_messages_status_created_idx
  ON contact_messages (status, created_at DESC);
CREATE INDEX contact_messages_created_idx
  ON contact_messages (created_at DESC);

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON contact_messages
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE contact_messages;
-- +goose StatementEnd
