import { clientIpFrom } from "@perola-atelie/api-client/client-ip";
import { headers } from "next/headers";
import { getEnv } from "@/config/env";
import { createServerApi } from "./api-client";
import { nextSessionCookies } from "./cookies";

/**
 * Cliente da API da requisição atual: segredo interno, IP do visitante e, se
 * houver, o token da sessão (do cookie ou informado).
 */
export async function getApi(options: { sessionToken?: string } = {}) {
  const env = getEnv();
  const sessionToken =
    options.sessionToken ?? (await nextSessionCookies()).getSession();

  const requestHeaders = await headers();

  return createServerApi({
    baseUrl: env.API_URL,
    internalToken: env.API_INTERNAL_TOKEN,
    clientIp: clientIpFrom(requestHeaders),
    userAgent: requestHeaders.get("user-agent") ?? undefined,
    sessionToken,
  });
}
