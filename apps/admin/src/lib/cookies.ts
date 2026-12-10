import { cookies } from "next/headers";

/** Prefixo `__Host-`: o navegador só aceita com Secure, Path=/ e sem Domain. */
export const SESSION_COOKIE = "__Host-pa_session";
export const CHALLENGE_COOKIE = "__Host-pa_challenge";
export const CHALLENGE_TTL_SECONDS = 5 * 60;

type CookieOptions = {
  httpOnly: true;
  secure: true;
  sameSite: "lax";
  path: "/";
  expires?: Date;
  maxAge?: number;
};

const base = {
  httpOnly: true,
  secure: true,
  sameSite: "lax",
  path: "/",
} as const;

export function sessionCookieOptions(expiresAt: Date): CookieOptions {
  return { ...base, expires: expiresAt };
}

export function challengeCookieOptions(): CookieOptions {
  return { ...base, maxAge: CHALLENGE_TTL_SECONDS };
}

/** O que os fluxos de autenticação precisam dos cookies (trocável nos testes). */
export type SessionCookies = {
  getSession(): string | undefined;
  setSession(token: string, expiresAt: Date): void;
  clearSession(): void;
  getChallenge(): string | undefined;
  setChallenge(challengeId: string): void;
  clearChallenge(): void;
};

/** Cookies de verdade do Next. Só pode gravar em Server Actions e Route Handlers. */
export async function nextSessionCookies(): Promise<SessionCookies> {
  const jar = await cookies();

  return {
    getSession: () => jar.get(SESSION_COOKIE)?.value,
    setSession: (token, expiresAt) =>
      jar.set(SESSION_COOKIE, token, sessionCookieOptions(expiresAt)),
    clearSession: () => jar.delete(SESSION_COOKIE),
    getChallenge: () => jar.get(CHALLENGE_COOKIE)?.value,
    setChallenge: (id) =>
      jar.set(CHALLENGE_COOKIE, id, challengeCookieOptions()),
    clearChallenge: () => jar.delete(CHALLENGE_COOKIE),
  };
}
