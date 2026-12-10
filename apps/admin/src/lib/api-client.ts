import {
  type ApiClientOptions,
  createApiClient,
} from "@perola-atelie/api-client";
import { type Failure, failureFrom, unavailableFailure } from "./failure";

export const API_TIMEOUT_MS = 8000;

export type ApiResult<T> =
  | { ok: true; data: T; response: Response }
  | { ok: false; failure: Failure };

type RawResult<T> = { data?: T; error?: unknown; response: Response };

export type ServerApiOptions = Omit<ApiClientOptions, "fetch"> & {
  /** Troca o `fetch` (testes). */
  fetch?: typeof globalThis.fetch;
  timeoutMs?: number;
};

/**
 * Cliente da API com tempo limite e sem cache. Só para código de servidor: ele
 * carrega o segredo interno e o token da sessão.
 */
export function createServerApi(options: ServerApiOptions) {
  const { fetch: inner = globalThis.fetch, timeoutMs = API_TIMEOUT_MS } =
    options;

  return createApiClient({
    ...options,
    fetch: (request) =>
      inner(new Request(request, { signal: AbortSignal.timeout(timeoutMs) })),
  });
}

export type ServerApi = ReturnType<typeof createServerApi>;

/** Executa uma chamada e normaliza sucesso, erro da API e falha de rede. */
export async function call<T>(
  run: () => Promise<RawResult<T>>,
): Promise<ApiResult<T>> {
  try {
    const { data, error, response } = await run();

    if (!response.ok) {
      return { ok: false, failure: failureFrom(response, error) };
    }
    return { ok: true, data: data as T, response };
  } catch {
    return { ok: false, failure: unavailableFailure() };
  }
}
