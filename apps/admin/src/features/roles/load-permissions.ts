import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";

/** Catálogo para as caixas do formulário. shortcut: até 100 permissions. */
export async function loadPermissions() {
  const api = await getApi();
  return unwrap(
    await call(() =>
      api.GET("/v1/admin/permissions", { params: { query: { perPage: 100 } } }),
    ),
  ).data;
}
