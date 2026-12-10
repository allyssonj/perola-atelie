import { createHash, timingSafeEqual } from "node:crypto";
import { revalidateTag } from "next/cache";
import { env } from "@/config/env";
import { PRODUCTS_CACHE_TAG } from "@/features/products/get-products";

// Comparar os resumos iguala o tamanho, que o `timingSafeEqual` exige.
const digest = (value: string) => createHash("sha256").update(value).digest();

/** Chamada pela API quando o catálogo muda, para o site não esperar o cache vencer. */
export function POST(request: Request) {
  const token = env.WEB_REVALIDATE_TOKEN;
  const header = request.headers.get("authorization") ?? "";
  if (!token || !timingSafeEqual(digest(header), digest(`Bearer ${token}`))) {
    return new Response(null, { status: 401 });
  }
  // `expire: 0`: a próxima visita já espera a lista nova.
  revalidateTag(PRODUCTS_CACHE_TAG, { expire: 0 });
  return new Response(null, { status: 204 });
}
