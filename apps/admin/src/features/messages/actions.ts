"use server";

import type { components } from "@perola-atelie/api-client";
import { mutate, uuid } from "@/lib/mutation";

export async function updateMessageAction(
  id: string,
  input: components["schemas"]["ContactMessageUpdate"],
) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.PUT("/v1/admin/contact-messages/{id}", {
      params: { path },
      body: { status: input.status, notes: input.notes },
    }),
  );
}

export async function deleteMessageAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.DELETE("/v1/admin/contact-messages/{id}", { params: { path } }),
  );
}
