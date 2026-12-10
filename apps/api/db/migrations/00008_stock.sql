-- +goose Up
-- +goose StatementBegin

-- Estoque (Fase 6). As linhas de stock_movement_items são o razão: nunca mudam.
-- product_variants.stock_quantity é o saldo, atualizado na mesma transação.
CREATE TABLE stock_movements (
  id                      uuid PRIMARY KEY DEFAULT uuidv7(),
  number                  bigint      NOT NULL GENERATED ALWAYS AS IDENTITY UNIQUE,
  type                    text        NOT NULL,
  reason                  text        NOT NULL,
  supplier_id             uuid        REFERENCES suppliers (id),
  document_number         text        NOT NULL DEFAULT '',
  occurred_at             timestamptz NOT NULL,
  notes                   text        NOT NULL DEFAULT '',
  status                  text        NOT NULL DEFAULT 'posted',
  -- Preenchido no estorno; o índice único impede estornar duas vezes.
  reverses_movement_id    uuid        UNIQUE REFERENCES stock_movements (id),
  reversed_by_movement_id uuid        REFERENCES stock_movements (id),
  created_by              uuid        NOT NULL REFERENCES users (id),
  created_at              timestamptz NOT NULL DEFAULT now(),
  updated_at              timestamptz NOT NULL DEFAULT now(),

  CONSTRAINT stock_movements_reason_check CHECK (
    (type = 'in' AND reason IN ('purchase', 'production', 'return'))
    OR (type = 'out' AND reason IN ('sale', 'gift', 'loss', 'internal_use'))
    OR (type = 'adjustment' AND reason = 'inventory_count')
  ),
  CONSTRAINT stock_movements_status_check CHECK (status IN ('posted', 'reversed'))
);

CREATE INDEX stock_movements_occurred_idx ON stock_movements (occurred_at);
CREATE INDEX stock_movements_supplier_idx ON stock_movements (supplier_id);

CREATE TRIGGER set_updated_at
  BEFORE UPDATE ON stock_movements
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE stock_movement_items (
  id              uuid PRIMARY KEY DEFAULT uuidv7(),
  -- Ordem de registro no extrato.
  seq             bigint  NOT NULL GENERATED ALWAYS AS IDENTITY,
  movement_id     uuid    NOT NULL REFERENCES stock_movements (id),
  variant_id      uuid    NOT NULL REFERENCES product_variants (id),
  quantity        integer NOT NULL,
  delta           integer NOT NULL,
  unit_cost_cents integer,
  balance_after   integer NOT NULL,

  UNIQUE (movement_id, variant_id),
  CONSTRAINT stock_movement_items_quantity_check CHECK (quantity > 0 AND abs(delta) = quantity),
  CONSTRAINT stock_movement_items_cost_check CHECK (unit_cost_cents BETWEEN 1 AND 100000000),
  CONSTRAINT stock_movement_items_balance_check CHECK (balance_after >= 0)
);

CREATE INDEX stock_movement_items_variant_idx ON stock_movement_items (variant_id, seq);

CREATE FUNCTION stock_ledger_is_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'o razão do estoque não é alterado nem apagado: faça um estorno';
END
$$;

CREATE TRIGGER stock_ledger_is_immutable
  BEFORE UPDATE OR DELETE ON stock_movement_items
  FOR EACH ROW EXECUTE FUNCTION stock_ledger_is_immutable();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE stock_movement_items;
DROP TABLE stock_movements;
DROP FUNCTION stock_ledger_is_immutable();

-- +goose StatementEnd
