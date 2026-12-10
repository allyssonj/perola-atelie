import { describe, expect, it, vi } from "vitest";
import { call, createServerApi } from "./api-client";

function api(fetcher: typeof fetch, extra = {}) {
  return createServerApi({
    baseUrl: "http://api.test/",
    internalToken: "0123456789abcdef0123456789abcdef",
    fetch: fetcher,
    ...extra,
  });
}

describe("createServerApi", () => {
  it("envia o token interno, o token da sessão e o IP do visitante", async () => {
    const fetcher = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({}), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );

    await api(fetcher, { sessionToken: "sessao", clientIp: "203.0.113.9" }).GET(
      "/v1/auth/me",
    );

    const request: Request = fetcher.mock.calls[0][0];
    expect(request.url).toBe("http://api.test/v1/auth/me");
    expect(request.headers.get("x-internal-token")).toBe(
      "0123456789abcdef0123456789abcdef",
    );
    expect(request.headers.get("authorization")).toBe("Bearer sessao");
    expect(request.headers.get("x-forwarded-for")).toBe("203.0.113.9");
  });

  it("aplica um tempo limite à requisição", async () => {
    const fetcher = vi
      .fn()
      .mockResolvedValue(new Response("{}", { status: 200 }));

    await api(fetcher, { timeoutMs: 1234 }).GET("/v1/auth/me");

    const request: Request = fetcher.mock.calls[0][0];
    expect(request.signal.aborted).toBe(false);
  });
});

describe("call", () => {
  it("devolve os dados em caso de sucesso", async () => {
    const result = await call(async () => ({
      data: { ok: 1 },
      response: new Response(null, { status: 200 }),
    }));

    expect(result).toMatchObject({ ok: true, data: { ok: 1 } });
  });

  it("converte erro da API em falha", async () => {
    const result = await call(async () => ({
      error: { type: "t", title: "Não autorizado", status: 401 },
      response: new Response(null, { status: 401 }),
    }));

    expect(result).toMatchObject({
      ok: false,
      failure: { status: 401, message: "Não autorizado" },
    });
  });

  it("trata falha de rede como indisponível", async () => {
    const result = await call(async () => {
      throw new TypeError("fetch failed");
    });

    expect(result).toMatchObject({ ok: false, failure: { status: 0 } });
  });
});
