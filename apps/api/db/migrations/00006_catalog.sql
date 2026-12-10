-- +goose Up
-- +goose StatementBegin

-- Catálogo (Fase 4): atributos, produtos, variações e fotos.
CREATE TABLE attributes (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  name       text        NOT NULL,
  slug       text        NOT NULL,
  input_type text        NOT NULL,
  -- Gera variações do produto (cada uma com SKU, preço e saldo próprios).
  is_variant boolean     NOT NULL DEFAULT false,
  status     text        NOT NULL DEFAULT 'active',
  position   integer     NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,

  CONSTRAINT attributes_name_check CHECK (char_length(name) BETWEEN 2 AND 60),
  CONSTRAINT attributes_slug_check CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 60),
  CONSTRAINT attributes_type_check CHECK (input_type IN ('select', 'text', 'number')),
  CONSTRAINT attributes_variant_check CHECK (NOT is_variant OR input_type = 'select'),
  CONSTRAINT attributes_status_check CHECK (status IN ('active', 'inactive')),
  CONSTRAINT attributes_position_check CHECK (position BETWEEN 0 AND 10000)
);

CREATE UNIQUE INDEX attributes_slug_active_key ON attributes (slug) WHERE deleted_at IS NULL;

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON attributes
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE attribute_options (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  attribute_id uuid        NOT NULL REFERENCES attributes (id),
  label        text        NOT NULL,
  slug         text        NOT NULL,
  color_hex    text,
  position     integer     NOT NULL DEFAULT 0,
  status       text        NOT NULL DEFAULT 'active',
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  deleted_at   timestamptz,

  -- Alvo das chaves compostas: a opção escolhida é sempre do atributo informado.
  UNIQUE (id, attribute_id),
  CONSTRAINT attribute_options_label_check CHECK (char_length(label) BETWEEN 1 AND 60),
  CONSTRAINT attribute_options_slug_check CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 60),
  CONSTRAINT attribute_options_color_check CHECK (color_hex ~ '^#[0-9a-f]{6}$'),
  CONSTRAINT attribute_options_status_check CHECK (status IN ('active', 'inactive'))
);

CREATE UNIQUE INDEX attribute_options_slug_active_key
  ON attribute_options (attribute_id, slug) WHERE deleted_at IS NULL;

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON attribute_options
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE products (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  name          text        NOT NULL,
  slug          text        NOT NULL,
  kind          text        NOT NULL,
  summary       text        NOT NULL,
  description   text        NOT NULL DEFAULT '',
  includes      text[]      NOT NULL DEFAULT '{}',
  price_cents   integer,
  made_to_order boolean     NOT NULL DEFAULT false,
  track_stock   boolean     NOT NULL DEFAULT false,
  status        text        NOT NULL DEFAULT 'draft',
  published     boolean     NOT NULL DEFAULT false,
  published_at  timestamptz,
  position      integer     NOT NULL DEFAULT 0,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz,

  CONSTRAINT products_name_check CHECK (char_length(name) BETWEEN 2 AND 120),
  CONSTRAINT products_slug_check CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 60),
  CONSTRAINT products_kind_check CHECK (kind IN ('kit', 'avulso')),
  CONSTRAINT products_summary_check CHECK (char_length(summary) BETWEEN 1 AND 300),
  CONSTRAINT products_description_check CHECK (char_length(description) <= 5000),
  CONSTRAINT products_price_check CHECK (price_cents BETWEEN 1 AND 100000000),
  CONSTRAINT products_status_check CHECK (status IN ('draft', 'active', 'inactive')),
  CONSTRAINT products_position_check CHECK (position BETWEEN 0 AND 10000)
);

CREATE UNIQUE INDEX products_slug_active_key ON products (slug) WHERE deleted_at IS NULL;
CREATE INDEX products_public_idx ON products (position, name)
  WHERE published AND status = 'active' AND deleted_at IS NULL;

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON products
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- A capa é a primeira (menor position).
CREATE TABLE product_images (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  product_id  uuid        NOT NULL REFERENCES products (id),
  storage_key text        NOT NULL UNIQUE,
  alt         text        NOT NULL,
  position    integer     NOT NULL,
  width       integer     NOT NULL,
  height      integer     NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),

  CONSTRAINT product_images_alt_check CHECK (char_length(alt) BETWEEN 3 AND 200)
);

CREATE INDEX product_images_product_idx ON product_images (product_id, position);

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON product_images
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Atributos descritivos: um valor por produto (opção da lista ou texto livre).
CREATE TABLE product_attribute_values (
  product_id   uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
  attribute_id uuid NOT NULL REFERENCES attributes (id),
  option_id    uuid,
  value_text   text,

  PRIMARY KEY (product_id, attribute_id),
  FOREIGN KEY (option_id, attribute_id) REFERENCES attribute_options (id, attribute_id),
  CONSTRAINT product_attribute_values_one_check CHECK (num_nonnulls(option_id, value_text) = 1),
  CONSTRAINT product_attribute_values_text_check CHECK (char_length(value_text) BETWEEN 1 AND 120)
);

CREATE INDEX product_attribute_values_attribute_idx ON product_attribute_values (attribute_id);

CREATE TABLE product_variants (
  id             uuid PRIMARY KEY DEFAULT uuidv7(),
  product_id     uuid        NOT NULL REFERENCES products (id),
  sku            text        NOT NULL,
  -- Ids das opções em ordem; vazio na variação padrão. Identifica a combinação.
  options_key    text        NOT NULL,
  price_cents    integer,
  stock_quantity integer     NOT NULL DEFAULT 0,
  min_stock      integer     NOT NULL DEFAULT 0,
  avg_cost_cents integer,
  status         text        NOT NULL DEFAULT 'active',
  position       integer     NOT NULL DEFAULT 0,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  deleted_at     timestamptz,

  CONSTRAINT product_variants_sku_check CHECK (sku ~ '^[A-Z0-9]+([-_.][A-Z0-9]+)*$' AND char_length(sku) <= 80),
  CONSTRAINT product_variants_price_check CHECK (price_cents BETWEEN 1 AND 100000000),
  CONSTRAINT product_variants_stock_check CHECK (stock_quantity >= 0),
  CONSTRAINT product_variants_min_check CHECK (min_stock BETWEEN 0 AND 1000000),
  CONSTRAINT product_variants_status_check CHECK (status IN ('active', 'inactive'))
);

CREATE UNIQUE INDEX product_variants_sku_key ON product_variants (sku) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX product_variants_combination_key
  ON product_variants (product_id, options_key) WHERE deleted_at IS NULL;

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON product_variants
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE variant_options (
  variant_id   uuid NOT NULL REFERENCES product_variants (id) ON DELETE CASCADE,
  attribute_id uuid NOT NULL REFERENCES attributes (id),
  option_id    uuid NOT NULL,

  PRIMARY KEY (variant_id, attribute_id),
  FOREIGN KEY (option_id, attribute_id) REFERENCES attribute_options (id, attribute_id)
);

CREATE INDEX variant_options_attribute_idx ON variant_options (attribute_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE variant_options;
DROP TABLE product_variants;
DROP TABLE product_attribute_values;
DROP TABLE product_images;
DROP TABLE products;
DROP TABLE attribute_options;
DROP TABLE attributes;

-- +goose StatementEnd
