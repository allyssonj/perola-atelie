-- +goose Up
-- +goose StatementBegin

-- Roles, permissions e auditoria (Fase 3). O super admin deixa de ser uma coluna
-- em `users` e passa a ser a role de sistema `super-admin`.
CREATE TABLE roles (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  label       text        NOT NULL,
  slug        text        NOT NULL,
  status      text        NOT NULL DEFAULT 'active',
  description text        NOT NULL DEFAULT '',
  -- Role de sistema: não é excluída (e a `super-admin` nem editada).
  is_system   boolean     NOT NULL DEFAULT false,
  require_2fa boolean     NOT NULL DEFAULT false,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz,

  CONSTRAINT roles_label_check CHECK (char_length(label) BETWEEN 2 AND 60),
  CONSTRAINT roles_slug_check CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 60),
  CONSTRAINT roles_status_check CHECK (status IN ('active', 'inactive')),
  CONSTRAINT roles_description_check CHECK (char_length(description) <= 300)
);

CREATE UNIQUE INDEX roles_slug_active_key ON roles (slug) WHERE deleted_at IS NULL;

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON roles
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Espelho do catálogo do OpenAPI (`x-permission-catalog`), sincronizado na
-- partida da API. Ninguém cria permission pela tela.
CREATE TABLE permissions (
  id               uuid PRIMARY KEY DEFAULT uuidv7(),
  slug             text        NOT NULL UNIQUE,
  label            text        NOT NULL,
  module           text        NOT NULL,
  description      text        NOT NULL DEFAULT '',
  super_admin_only boolean     NOT NULL DEFAULT false,
  -- Saiu do catálogo: não concede mais nada.
  deprecated_at    timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON permissions
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE role_permissions (
  role_id       uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
  permission_id uuid NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_id)
);

CREATE INDEX role_permissions_permission_idx ON role_permissions (permission_id);

CREATE TABLE user_roles (
  user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  role_id     uuid        NOT NULL REFERENCES roles (id),
  assigned_by uuid        REFERENCES users (id),
  assigned_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, role_id)
);

CREATE INDEX user_roles_role_idx ON user_roles (role_id);

-- Só recebe linhas: não há `updated_at` nem exclusão pela aplicação.
CREATE TABLE audit_logs (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  -- Nulo: ninguém logado (falha de login, comandos de terminal).
  actor_user_id uuid        REFERENCES users (id),
  action        text        NOT NULL,
  entity_type   text        NOT NULL,
  entity_id     uuid,
  -- {"campo": {"from": ..., "to": ...}}. Nunca senha, token, segredo ou texto de mensagem.
  changes       jsonb,
  ip            inet,
  user_agent    text,
  request_id    text,
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_logs_created_idx ON audit_logs (created_at DESC);
CREATE INDEX audit_logs_actor_idx ON audit_logs (actor_user_id, created_at DESC);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity_type, entity_id, created_at DESC);

INSERT INTO roles (label, slug, description, is_system, require_2fa) VALUES
  ('Super admin', 'super-admin', 'Acesso total. Não pode ser editada nem excluída.', true, true),
  ('Administração', 'admin', 'Todas as permissões que não são exclusivas do super admin.', true, false);

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u CROSS JOIN roles r
WHERE u.is_super_admin AND r.slug = 'super-admin';

DROP INDEX users_super_admin_idx;
ALTER TABLE users DROP COLUMN is_super_admin;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE users ADD COLUMN is_super_admin boolean NOT NULL DEFAULT false;
UPDATE users SET is_super_admin = true
WHERE id IN (SELECT ur.user_id FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE r.slug = 'super-admin');
CREATE INDEX users_super_admin_idx ON users (id) WHERE is_super_admin AND deleted_at IS NULL;

DROP TABLE audit_logs;
DROP TABLE user_roles;
DROP TABLE role_permissions;
DROP TABLE permissions;
DROP TABLE roles;

-- +goose StatementEnd
