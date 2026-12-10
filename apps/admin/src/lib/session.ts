import type { components } from "@perola-atelie/api-client";
import { redirect } from "next/navigation";
import { cache } from "react";
import { getApi } from "./api";
import { call } from "./api-client";
import { nextSessionCookies } from "./cookies";
import { SESSION_EXPIRED_PATH, TWO_FACTOR_PATH } from "./paths";

export type Session = components["schemas"]["Me"];

/**
 * Sessão da requisição atual (uma consulta por requisição). `null` = deslogado.
 * Não apaga o cookie: Server Components não podem gravar cookies. Quem precisa
 * limpá-lo redireciona para `/sessao-expirada`.
 */
export const getSession = cache(
  async (): Promise<{ session: Session | null; hadCookie: boolean }> => {
    const token = (await nextSessionCookies()).getSession();
    if (!token) return { session: null, hadCookie: false };

    const api = await getApi({ sessionToken: token });
    const result = await call(() => api.GET("/v1/auth/me"));

    if (result.ok) return { session: result.data, hadCookie: true };
    if (result.failure.status === 401)
      return { session: null, hadCookie: true };
    // Qualquer outra falha (API fora do ar) vai para a tela de erro do painel.
    throw new Error(`Falha ao consultar a sessão: ${result.failure.message}`);
  },
);

/**
 * Exige login. Sessão restrita (2FA exigido e ainda não configurado) só passa
 * com `allowRestricted`; as demais vão para a configuração do 2FA.
 */
export async function requireSession(
  options: { allowRestricted?: boolean } = {},
): Promise<Session> {
  const { session, hadCookie } = await getSession();

  if (!session) redirect(hadCookie ? SESSION_EXPIRED_PATH : "/entrar");
  if (session.session.restricted && !options.allowRestricted) {
    redirect(TWO_FACTOR_PATH);
  }
  return session;
}

/** Para as telas de entrada: quem já está logado vai para o painel. */
export async function redirectIfAuthenticated(): Promise<void> {
  const { session } = await getSession();
  if (!session) return;

  redirect(session.session.restricted ? TWO_FACTOR_PATH : "/");
}
