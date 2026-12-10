import type { ServerEnv } from "@/config/env";

/** Como falar com a API em Go. Só existe em código de servidor. */
export type ApiConnection = {
  baseUrl: string;
  internalToken: string;
};

/** Devolve a conexão com a API, ou `undefined` se ela não estiver configurada. */
export function apiConnectionFrom(
  env: Pick<ServerEnv, "API_URL" | "API_INTERNAL_TOKEN">,
): ApiConnection | undefined {
  if (!env.API_URL || !env.API_INTERNAL_TOKEN) return undefined;

  return { baseUrl: env.API_URL, internalToken: env.API_INTERNAL_TOKEN };
}
