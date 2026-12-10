import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";

/** Roles para as caixas do formulário. shortcut: até 100. */
export async function loadRoles() {
  const api = await getApi();
  return unwrap(
    await call(() =>
      api.GET("/v1/admin/roles", { params: { query: { perPage: 100 } } }),
    ),
  ).data;
}
