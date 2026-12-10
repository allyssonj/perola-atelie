"use server";

import { mutate, uuid } from "@/lib/mutation";
import type { RoleValues } from "./schema";

const body = (values: RoleValues) => ({
  label: values.label,
  slug: values.slug,
  description: values.description,
  status: values.status,
  require2fa: values.require2fa,
  permissionIds: values.permissionIds,
});

export async function createRoleAction(values: RoleValues) {
  return mutate((api) => api.POST("/v1/admin/roles", { body: body(values) }));
}

export async function updateRoleAction(id: string, values: RoleValues) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.PUT("/v1/admin/roles/{id}", {
      params: { path },
      body: body(values),
    }),
  );
}

export async function deleteRoleAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.DELETE("/v1/admin/roles/{id}", { params: { path } }),
  );
}
