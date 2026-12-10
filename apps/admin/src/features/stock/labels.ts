import type { components } from "@perola-atelie/api-client";

type Schemas = components["schemas"];

export const movementTypeLabels: Record<Schemas["MovementType"], string> = {
  in: "Entrada",
  out: "Saída",
  adjustment: "Ajuste",
};

export const reasonLabels: Record<Schemas["MovementReason"], string> = {
  purchase: "Compra",
  production: "Produção",
  return: "Devolução",
  sale: "Venda",
  gift: "Brinde",
  loss: "Perda",
  internal_use: "Uso interno",
  inventory_count: "Contagem",
};

export const movementStatusLabels: Record<Schemas["MovementStatus"], string> = {
  posted: "Lançada",
  reversed: "Estornada",
};

/** Os três formulários de movimentação, na URL em português. */
export const movementKinds = {
  entrada: {
    title: "Nova entrada",
    permission: "stock-movements.create-entry",
    reasons: ["purchase", "production", "return"],
  },
  saida: {
    title: "Nova saída",
    permission: "stock-movements.create-exit",
    reasons: ["sale", "gift", "loss", "internal_use"],
  },
  ajuste: {
    title: "Novo ajuste",
    permission: "stock-movements.adjust",
    reasons: [],
  },
} as const;

export type MovementKind = keyof typeof movementKinds;

export const variantLabel = (item: {
  productName: string;
  variantName: string;
}) =>
  item.variantName
    ? `${item.productName} — ${item.variantName}`
    : item.productName;

export const signed = (delta: number) => (delta > 0 ? `+${delta}` : `${delta}`);
