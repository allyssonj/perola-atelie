import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";

export async function loadSupplier(id: string) {
  const api = await getApi();
  return unwrap(
    await call(() =>
      api.GET("/v1/admin/suppliers/{id}", { params: { path: { id } } }),
    ),
  );
}
