import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";

export async function loadMovement(id: string) {
  const api = await getApi();
  return unwrap(
    await call(() =>
      api.GET("/v1/admin/stock-movements/{id}", { params: { path: { id } } }),
    ),
  );
}

export async function loadMovementOptions() {
  const api = await getApi();
  return unwrap(await call(() => api.GET("/v1/admin/stock-movements/options")));
}
