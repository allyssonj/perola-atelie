import { vi } from "vitest";
import { createServerApi } from "@/lib/api-client";
import type { SessionCookies } from "@/lib/cookies";

type Reply = {
  status?: number;
  body?: unknown;
  headers?: Record<string, string>;
};

type Handler = Reply | ((request: Request) => Reply | Promise<Reply>);

/**
 * API falsa: responde por `"MÉTODO /caminho"`. Rota sem resposta cadastrada
 * derruba o teste, para nenhuma chamada passar despercebida.
 */
export function fakeApi(routes: Record<string, Handler>) {
  const calls: { key: string; request: Request; body: unknown }[] = [];

  const fetcher = vi.fn(
    async (input: RequestInfo | URL, init?: RequestInit) => {
      const request = new Request(input, init);
      const key = `${request.method} ${new URL(request.url).pathname}`;
      const handler = routes[key];
      if (!handler) throw new Error(`chamada inesperada à API: ${key}`);

      const text = await request.clone().text();
      calls.push({ key, request, body: text ? JSON.parse(text) : undefined });

      const reply =
        typeof handler === "function" ? await handler(request) : handler;
      const status = reply.status ?? 200;
      const noBody =
        status === 204 || status === 202 || reply.body === undefined;

      return new Response(noBody ? null : JSON.stringify(reply.body), {
        status,
        headers: {
          ...(noBody ? {} : { "Content-Type": "application/json" }),
          ...reply.headers,
        },
      });
    },
  );

  const api = createServerApi({
    baseUrl: "http://api.test",
    internalToken: "0123456789abcdef0123456789abcdef",
    sessionToken: "token-da-sessao",
    fetch: fetcher as unknown as typeof fetch,
  });

  return { api, fetcher, calls };
}

export function problem(status: number, extra: Record<string, unknown> = {}) {
  return {
    type: "https://perolaatelie.com.br/erros/teste",
    title: "Erro de teste",
    status,
    ...extra,
  };
}

/** Cookies em memória no lugar dos do Next. */
export function fakeCookies(
  initial: { session?: string; challenge?: string } = {},
) {
  const state = { session: initial.session, challenge: initial.challenge };
  const expiry: { session?: Date } = {};

  const cookies: SessionCookies = {
    getSession: () => state.session,
    setSession: (token, expiresAt) => {
      state.session = token;
      expiry.session = expiresAt;
    },
    clearSession: () => {
      state.session = undefined;
    },
    getChallenge: () => state.challenge,
    setChallenge: (id) => {
      state.challenge = id;
    },
    clearChallenge: () => {
      state.challenge = undefined;
    },
  };

  return { cookies, state, expiry };
}

export function form(fields: Record<string, string>): FormData {
  const data = new FormData();
  for (const [key, value] of Object.entries(fields)) data.set(key, value);
  return data;
}
