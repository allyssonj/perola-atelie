"use server";

import { mutate, uuid } from "@/lib/mutation";
import type { SupplierValues } from "./schema";

export async function createSupplierAction(values: SupplierValues) {
  return mutate((api) => api.POST("/v1/admin/suppliers", { body: values }));
}

export async function updateSupplierAction(id: string, values: SupplierValues) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.PUT("/v1/admin/suppliers/{id}", { params: { path }, body: values }),
  );
}

export async function deleteSupplierAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.DELETE("/v1/admin/suppliers/{id}", { params: { path } }),
  );
}
