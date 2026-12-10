import { describe, expect, it } from "vitest";
import { createApiClient, isProblem } from "./index";

function fakeFetch(respond: (request: Request) => Response) {
  const calls: Request[] = [];
  const impl = async (input: RequestInfo | URL, init?: RequestInit) => {
    const request = new Request(input, init);
    calls.push(request);
    return respond(request);
  };
  return { calls, fetch: impl as typeof globalThis.fetch };
}

const status = {
  status: "ok",
  environment: "test",
  version: "1.0.0",
  serverTime: "2026-12-10T12:00:00Z",
};

describe("createApiClient", () => {
  it("envia as credenciais internas e devolve o corpo tipado", async () => {
    const { calls, fetch } = fakeFetch(() => Response.json(status));
    const api = createApiClient({
      baseUrl: "http://api.internal:8080/",
      internalToken: "segredo",
      clientIp: "203.0.113.9",
      userAgent: "Mozilla/5.0 (X11; Linux)",
      requestId: "req-1",
      fetch,
    });

    const { data, error } = await api.GET("/v1/status");

    expect(error).toBeUndefined();
    expect(data?.environment).toBe("test");
    expect(calls).toHaveLength(1);
    expect(calls[0].url).toBe("http://api.internal:8080/v1/status");
    expect(calls[0].headers.get("X-Internal-Token")).toBe("segredo");
    expect(calls[0].headers.get("X-Forwarded-For")).toBe("203.0.113.9");
    expect(calls[0].headers.get("X-Client-User-Agent")).toBe(
      "Mozilla/5.0 (X11; Linux)",
    );
    expect(calls[0].headers.get("X-Request-ID")).toBe("req-1");
  });

  it("não envia cabeçalhos opcionais quando não informados", async () => {
    const { calls, fetch } = fakeFetch(() => Response.json({ status: "ok" }));
    const api = createApiClient({
      baseUrl: "http://api",
      internalToken: "segredo",
      fetch,
    });

    await api.GET("/healthz");

    expect(calls[0].headers.get("X-Forwarded-For")).toBeNull();
    expect(calls[0].headers.get("X-Request-ID")).toBeNull();
  });

  it("devolve o erro problem+json sem lançar exceção", async () => {
    const problem = {
      type: "https://perolaatelie.com.br/erros/nao-autenticado",
      title: "Não autenticado",
      status: 401,
    };
    const { fetch } = fakeFetch(
      () =>
        new Response(JSON.stringify(problem), {
          status: 401,
          headers: { "Content-Type": "application/problem+json" },
        }),
    );
    const api = createApiClient({
      baseUrl: "http://api",
      internalToken: "errado",
      fetch,
    });

    const { data, error, response } = await api.GET("/v1/status");

    expect(data).toBeUndefined();
    expect(response.status).toBe(401);
    expect(isProblem(error)).toBe(true);
  });
});

describe("isProblem", () => {
  it("reconhece só objetos no formato do Problem", () => {
    expect(isProblem({ type: "x", title: "y", status: 500 })).toBe(true);
    expect(isProblem({ title: "y" })).toBe(false);
    expect(isProblem(null)).toBe(false);
    expect(isProblem("erro")).toBe(false);
  });
});
