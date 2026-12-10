import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";

export async function loadAttribute(id: string) {
  const api = await getApi();
  return unwrap(
    await call(() =>
      api.GET("/v1/admin/attributes/{id}", { params: { path: { id } } }),
    ),
  );
}
