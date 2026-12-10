import { describe, expect, it, vi } from "vitest";
import { CONSENT_TEXT_VERSION } from "./consent";
import { deliverContactMessage, toContactPayload } from "./deliver";
import type { ContactInput } from "./schema";

const input: ContactInput = {
  name: "Maria Silva",
  phone: "(93) 99999-0000",
  email: undefined,
  interest: "kit",
  message: "Quero 4 kits para presente.",
  consent: true,
};

const api = {
  baseUrl: "https://api.exemplo.com.br",
  internalToken: "0123456789abcdef0123456789abcdef",
};

function created(status = 201) {
  return new Response(
    JSON.stringify({
      id: "0197f0a8-0000-7000-8000-000000000000",
      createdAt: "2026-12-10T12:00:00Z",
    }),
    { status, headers: { "Content-Type": "application/json" } },
  );
}

describe("toContactPayload", () => {
  it("manda o telefone só com dígitos, e-mail nulo, versão do consentimento e origem", () => {
    expect(toContactPayload(input)).toEqual({
      name: "Maria Silva",
      phone: "93999990000",
      email: null,
      interest: "kit",
      message: "Quero 4 kits para presente.",
      consent: true,
      consentTextVersion: CONSENT_TEXT_VERSION,
      source: "landing-page",
    });
  });
});

describe("deliverContactMessage", () => {
  it("fica indisponível e não chama a rede sem API configurada", async () => {
    const fetcher = vi.fn();

    await expect(deliverContactMessage({ input, fetcher })).resolves.toBe(
      "unavailable",
    );
    expect(fetcher).not.toHaveBeenCalled();
  });

  it("faz POST do JSON com o token interno e o IP do visitante", async () => {
    const fetcher = vi.fn().mockResolvedValue(created());

    const result = await deliverContactMessage({
      api,
      input,
      clientIp: "203.0.113.9",
      fetcher,
    });

    expect(result).toBe("sent");
    expect(fetcher).toHaveBeenCalledOnce();

    const request: Request = fetcher.mock.calls[0][0];
    expect(request.url).toBe("https://api.exemplo.com.br/v1/contact-messages");
    expect(request.method).toBe("POST");
    expect(request.headers.get("content-type")).toBe("application/json");
    expect(request.headers.get("x-internal-token")).toBe(api.internalToken);
    expect(request.headers.get("x-forwarded-for")).toBe("203.0.113.9");
    expect(await request.json()).toEqual(toContactPayload(input));
  });

  it("não manda X-Forwarded-For quando o IP é desconhecido", async () => {
    const fetcher = vi.fn().mockResolvedValue(created());

    await deliverContactMessage({ api, input, fetcher });

    const request: Request = fetcher.mock.calls[0][0];
    expect(request.headers.has("x-forwarded-for")).toBe(false);
  });

  it.each([
    ["a API recusa os dados", () => Promise.resolve(created(422))],
    ["o limite de envios estoura", () => Promise.resolve(created(429))],
    ["o token é recusado", () => Promise.resolve(created(401))],
    ["a API cai", () => Promise.resolve(created(500))],
    ["a rede cai", () => Promise.reject(new Error("timeout"))],
  ])("devolve falha quando %s", async (_case, respond) => {
    const onError = vi.fn();

    const result = await deliverContactMessage({
      api,
      input,
      fetcher: vi.fn().mockImplementation(respond),
      onError,
    });

    expect(result).toBe("failed");
    expect(onError).toHaveBeenCalledOnce();
  });
});
