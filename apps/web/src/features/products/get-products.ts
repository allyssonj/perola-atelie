import { cacheLife, cacheTag } from "next/cache";
import { env } from "@/config/env";
import { apiConnectionFrom } from "@/lib/api";
import { localCatalog } from "./catalog";
import { loadProducts } from "./load-products";
import type { Product } from "./schema";

export const PRODUCTS_CACHE_TAG = "products";

/**
 * Produtos exibidos na landing page. O resultado entra no HTML pré-renderizado
 * e é revalidado de hora em hora; quando a área administrativa existir, ela
 * pode invalidar a tag `products` ao salvar um produto.
 */
export async function getProducts(): Promise<Product[]> {
  "use cache";
  cacheLife("hours");
  cacheTag(PRODUCTS_CACHE_TAG);

  return loadProducts({ api: apiConnectionFrom(env), fallback: localCatalog });
}
