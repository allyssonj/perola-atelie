-- +goose Up
-- +goose StatementBegin

-- Acesso da equipe (Fase 2): usuários, sessões, tokens de convite/redefinição e
-- códigos de recuperação do 2FA.
--
-- Roles e permissions entram na Fase 3. Até lá, `is_super_admin` identifica o
-- super admin (a Fase 3 migra o valor para a role `super-admin`).
CREATE TABLE users (
  id                   uuid PRIMARY KEY DEFAULT uuidv7(),
  name                 text        NOT NULL,
  -- Único entre os não excluídos (índice parcial abaixo).
  email                citext      NOT NULL,
  -- Nulo até a pessoa aceitar o convite. Formato PHC do Argon2id.
  password_hash        text,
  status               text        NOT NULL DEFAULT 'pending',
  is_super_admin       boolean     NOT NULL DEFAULT false,
  -- Segredo TOTP cifrado (AES-256-GCM). Com totp_enabled_at nulo, é um segredo pendente.
  totp_secret_enc      bytea,
  totp_enabled_at      timestamptz,
  -- Último passo de 30 s aceito: o mesmo código não vale duas vezes.
  totp_last_step       bigint,
  failed_login_count   integer     NOT NULL DEFAULT 0,
  locked_until         timestamptz,
  last_login_at        timestamptz,
  created_by           uuid REFERENCES users (id),
  created_at           timestamptz NOT NULL DEFAULT now(),
  updated_at           timestamptz NOT NULL DEFAULT now(),
  deleted_at           timestamptz,

  CONSTRAINT users_name_check
    CHECK (char_length(name) BETWEEN 2 AND 80),
  CONSTRAINT users_email_check
    CHECK (char_length(email::text) BETWEEN 3 AND 254),
  CONSTRAINT users_status_check
    CHECK (status IN ('pending', 'active', 'inactive')),
  CONSTRAINT users_active_has_password_check
    CHECK (status <> 'active' OR password_hash IS NOT NULL),
  CONSTRAINT users_totp_enabled_has_secret_check
    CHECK (totp_enabled_at IS NULL OR totp_secret_enc IS NOT NULL),
  CONSTRAINT users_failed_login_count_check
    CHECK (failed_login_count >= 0)
);

CREATE UNIQUE INDEX users_email_active_key
  ON users (email) WHERE deleted_at IS NULL;
CREATE INDEX users_super_admin_idx
  ON users (id) WHERE is_super_admin AND deleted_at IS NULL;

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON users
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Agora que `users` existe, quem tratou a mensagem de contato aponta para ela.
ALTER TABLE contact_messages
  ADD CONSTRAINT contact_messages_handled_by_fkey
  FOREIGN KEY (handled_by) REFERENCES users (id);

CREATE TABLE user_recovery_codes (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  -- SHA-256 do código normalizado (maiúsculas, sem hífen).
  code_hash  bytea       NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),

  CONSTRAINT user_recovery_codes_hash_check CHECK (octet_length(code_hash) = 32)
);

CREATE UNIQUE INDEX user_recovery_codes_user_hash_key
  ON user_recovery_codes (user_id, code_hash);

-- Convites e redefinições de senha: token de 32 bytes, só o SHA-256 fica aqui.
CREATE TABLE user_tokens (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  kind         text        NOT NULL,
  token_hash   bytea       NOT NULL,
  expires_at   timestamptz NOT NULL,
  used_at      timestamptz,
  requested_ip inet,
  created_at   timestamptz NOT NULL DEFAULT now(),

  CONSTRAINT user_tokens_kind_check CHECK (kind IN ('invite', 'password_reset')),
  CONSTRAINT user_tokens_hash_check CHECK (octet_length(token_hash) = 32)
);

CREATE UNIQUE INDEX user_tokens_hash_key ON user_tokens (token_hash);
CREATE INDEX user_tokens_user_kind_idx ON user_tokens (user_id, kind) WHERE used_at IS NULL;

-- Sessão opaca: o token vai para o cookie do painel; aqui fica só o SHA-256.
CREATE TABLE sessions (
  id              uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id         uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash      bytea       NOT NULL,
  -- Fim absoluto (7 dias) e fim por inatividade (8 h, renovado a cada uso).
  expires_at      timestamptz NOT NULL,
  idle_expires_at timestamptz NOT NULL,
  last_seen_at    timestamptz NOT NULL DEFAULT now(),
  -- Sessão que só pode configurar o 2FA (exigido e ainda não configurado).
  restricted      boolean     NOT NULL DEFAULT false,
  ip              inet,
  user_agent      text,
  revoked_at      timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),

  CONSTRAINT sessions_hash_check CHECK (octet_length(token_hash) = 32),
  CONSTRAINT sessions_user_agent_check CHECK (user_agent IS NULL OR char_length(user_agent) <= 512)
);

CREATE UNIQUE INDEX sessions_token_hash_key ON sessions (token_hash);
CREATE INDEX sessions_user_active_idx ON sessions (user_id, created_at DESC) WHERE revoked_at IS NULL;

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON sessions
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE sessions;
DROP TABLE user_tokens;
DROP TABLE user_recovery_codes;
ALTER TABLE contact_messages DROP CONSTRAINT contact_messages_handled_by_fkey;
DROP TABLE users;

-- +goose StatementEnd
