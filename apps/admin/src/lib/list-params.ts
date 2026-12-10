import type { paths } from "@perola-atelie/api-client";

/** Parâmetros que a listagem da API aceita. */
export type ApiQuery<P extends keyof paths> = paths[P] extends {
  get: { parameters: { query?: infer Q } };
}
  ? NonNullable<Q>
  : never;

export const PER_PAGE_OPTIONS = [10, 20, 50, 100] as const;

export type SearchParams = Record<string, string | string[] | undefined>;

const first = (value: string | string[] | undefined) =>
  (Array.isArray(value) ? value[0] : value)?.trim() || undefined;

/**
 * Lê da URL o que toda lista tem (página, tamanho, busca, ordem) e os filtros
 * pedidos. Valor absurdo de paginação cai no padrão; filtro inválido a API
 * recusa, por isso o texto da URL segue como veio.
 */
export function listQuery<Q extends object = Record<string, unknown>>(
  params: SearchParams,
  filters: readonly (keyof Q & string)[] = [],
): Q {
  const page = Number(first(params.page));
  const perPage = Number(first(params.perPage));

  const picked: Record<string, string> = {};
  for (const name of filters) {
    const value = first(params[name]);
    if (value) picked[name] = value;
  }

  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    perPage: PER_PAGE_OPTIONS.find((option) => option === perPage) ?? 20,
    q: first(params.q)?.slice(0, 100),
    sort: first(params.sort),
    ...picked,
  } as Q;
}
