import createClient, { type Middleware } from "openapi-fetch";
import type { components, paths } from "./schema";

export type { components, paths } from "./schema";

/** Erro no formato RFC 9457 devolvido pela API (`application/problem+json`). */
export type Problem = components["schemas"]["Problem"];

export type ApiClientOptions = {
  /** URL base da API (variável `API_URL` dos apps Next). */
  baseUrl: string;
  /** Segredo compartilhado (`X-Internal-Token`). Nunca vai para o navegador. */
  internalToken: string;
  /** Token da sessão do usuário (`Authorization: Bearer`). Só para operações autenticadas. */
  sessionToken?: string;
  /** IP do visitante, repassado em `X-Forwarded-For` para rate limit e auditoria. */
  clientIp?: string;
  /** User-Agent do navegador do visitante, repassado em `X-Client-User-Agent` (lista de sessões). */
  userAgent?: string;
  /** Identificador da requisição de origem, repassado em `X-Request-ID`. */
  requestId?: string;
  /** Troca o `fetch` (testes, ou o `fetch` do Next com opções de cache). */
  fetch?: typeof globalThis.fetch;
};

/**
 * Cliente tipado da API. Só deve ser usado em código de servidor (Server
 * Components, Server Actions, Route Handlers): ele carrega o segredo interno.
 */
export function createApiClient(options: ApiClientOptions) {
  const client = createClient<paths>({
    baseUrl: options.baseUrl.replace(/\/+$/, ""),
    fetch: options.fetch,
  });

  const internalHeaders: Middleware = {
    onRequest({ request }) {
      request.headers.set("X-Internal-Token", options.internalToken);
      if (options.sessionToken) {
        request.headers.set("Authorization", `Bearer ${options.sessionToken}`);
      }
      if (options.clientIp) {
        request.headers.set("X-Forwarded-For", options.clientIp);
      }
      if (options.userAgent) {
        request.headers.set("X-Client-User-Agent", options.userAgent);
      }
      if (options.requestId) {
        request.headers.set("X-Request-ID", options.requestId);
      }
      return request;
    },
  };
  client.use(internalHeaders);

  return client;
}

export type ApiClient = ReturnType<typeof createApiClient>;

/** Diz se o corpo de erro é um `Problem` da API. */
export function isProblem(value: unknown): value is Problem {
  return (
    typeof value === "object" &&
    value !== null &&
    typeof (value as Problem).type === "string" &&
    typeof (value as Problem).title === "string" &&
    typeof (value as Problem).status === "number"
  );
}
