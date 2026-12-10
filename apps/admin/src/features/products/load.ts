import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";

export async function loadProduct(id: string) {
  const api = await getApi();
  return unwrap(
    await call(() =>
      api.GET("/v1/admin/products/{id}", { params: { path: { id } } }),
    ),
  );
}

export async function loadProductAttributes() {
  const api = await getApi();
  return unwrap(await call(() => api.GET("/v1/admin/products/attributes", {})))
    .data;
}
