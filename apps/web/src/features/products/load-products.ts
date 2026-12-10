import type { ApiConnection } from "@/lib/api";
import { type Product, productListResponseSchema } from "./schema";

export const PRODUCTS_ENDPOINT = "/v1/products";

type Fetcher = (
  input: string,
  init?: RequestInit,
) => Promise<Pick<Response, "ok" | "status" | "json">>;

type LoadProductsOptions = {
  /** Conexão com a API em Go. Sem ela, devolve o catálogo local. */
  api?: ApiConnection;
  /** Catálogo usado enquanto a API não existe ou quando ela falha. */
  fallback: Product[];
  fetcher?: Fetcher;
  onError?: (error: unknown) => void;
};

/**
 * Carrega os produtos da API e cai para o catálogo local se a API não estiver
 * configurada, responder com erro ou devolver um payload fora do contrato.
 * A landing page nunca pode quebrar por causa do backend.
 */
export async function loadProducts({
  api,
  fallback,
  fetcher = fetch,
  onError = (error) =>
    console.error("[products] usando catálogo local:", error),
}: LoadProductsOptions): Promise<Product[]> {
  if (!api) return visible(fallback);

  try {
    const endpoint = new URL(PRODUCTS_ENDPOINT, api.baseUrl).toString();
    const response = await fetcher(endpoint, {
      headers: {
        Accept: "application/json",
        "X-Internal-Token": api.internalToken,
      },
      signal: AbortSignal.timeout(5000),
    });

    if (!response.ok) {
      throw new Error(`API respondeu ${response.status} em ${endpoint}`);
    }

    const { data } = productListResponseSchema.parse(await response.json());
    const products = visible(data);

    return products.length > 0 ? products : visible(fallback);
  } catch (error) {
    onError(error);
    return visible(fallback);
  }
}

function visible(products: Product[]): Product[] {
  return products.filter((product) => product.available);
}
