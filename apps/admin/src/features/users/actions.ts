"use server";

import { mutate, uuid } from "@/lib/mutation";
import type { UserValues } from "./schema";

export async function createUserAction({ name, email, roleIds }: UserValues) {
  return mutate((api) =>
    api.POST("/v1/admin/users", { body: { name, email, roleIds } }),
  );
}

export async function updateUserAction(id: string, values: UserValues) {
  const path = { id: uuid(id) };
  const { name, email, roleIds, active } = values;
  return mutate((api) =>
    api.PUT("/v1/admin/users/{id}", {
      params: { path },
      body: { name, email, roleIds, active },
    }),
  );
}

export async function deleteUserAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.DELETE("/v1/admin/users/{id}", { params: { path } }),
  );
}

export async function resendInviteAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.POST("/v1/admin/users/{id}/invite", { params: { path } }),
  );
}

export async function resetTwoFactorAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.POST("/v1/admin/users/{id}/reset-2fa", { params: { path } }),
  );
}

export async function revokeSessionsAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.DELETE("/v1/admin/users/{id}/sessions", { params: { path } }),
  );
}
