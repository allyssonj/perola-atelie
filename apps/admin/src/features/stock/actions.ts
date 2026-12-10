"use server";

import type { components } from "@perola-atelie/api-client";
import { parseMoney } from "@/lib/format";
import { mutate, uuid } from "@/lib/mutation";
import type { MovementKind } from "./labels";
import type { MovementValues, NotesValues } from "./schema";

type Input = components["schemas"]["MovementInput"];

const paths = {
  entrada: "/v1/admin/stock-movements/entries",
  saida: "/v1/admin/stock-movements/exits",
  ajuste: "/v1/admin/stock-movements/adjustments",
} as const;

export async function createMovementAction(
  kind: MovementKind,
  values: MovementValues,
) {
  const body: Input = {
    ...(values.reason ? { reason: values.reason as Input["reason"] } : {}),
    supplierId: values.supplierId || null,
    documentNumber: values.documentNumber,
    occurredOn: values.occurredOn,
    notes: values.notes,
    items: values.items.map((item) => ({
      variantId: item.variantId,
      quantity: Number(item.quantity),
      // Só a entrada manda custo; o campo nem aparece nas outras.
      ...(kind === "entrada"
        ? { unitCostCents: parseMoney(item.unitCostCents) }
        : {}),
    })),
  };
  return mutate((api) => api.POST(paths[kind], { body }));
}

export async function reverseMovementAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.POST("/v1/admin/stock-movements/{id}/reversal", { params: { path } }),
  );
}

export async function updateNotesAction(id: string, values: NotesValues) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.PATCH("/v1/admin/stock-movements/{id}", {
      params: { path },
      body: { notes: values.notes },
    }),
  );
}
