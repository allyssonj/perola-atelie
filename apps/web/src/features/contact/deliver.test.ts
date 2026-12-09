import { describe, expect, it, vi } from "vitest";
import {
  CONTACT_ENDPOINT,
  deliverContactMessage,
  toContactPayload,
} from "./deliver";
import type { ContactInput } from "./schema";

const input: ContactInput = {
  name: "Maria Silva",
  phone: "(93) 99999-0000",
  email: undefined,
  interest: "kit",
  message: "Quero 4 kits para presente.",
  consent: true,
};

describe("toContactPayload", () => {
  it("manda o telefone só com dígitos, e-mail nulo e a origem", () => {
    expect(toContactPayload(input)).toEqual({
      name: "Maria Silva",
      phone: "93999990000",
      email: null,
      interest: "kit",
      message: "Quero 4 kits para presente.",
      consent: true,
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

  it("faz POST do JSON no endpoint de contato", async () => {
    const fetcher = vi.fn().mockResolvedValue({ ok: true, status: 201 });

    const result = await deliverContactMessage({
      apiUrl: "https://api.exemplo.com.br",
      input,
      fetcher,
    });

    expect(result).toBe("sent");
    expect(fetcher).toHaveBeenCalledOnce();

    const [url, init] = fetcher.mock.calls[0];
    expect(url).toBe(`https://api.exemplo.com.br${CONTACT_ENDPOINT}`);
    expect(init.method).toBe("POST");
    expect(init.headers["Content-Type"]).toBe("application/json");
    expect(JSON.parse(init.body)).toEqual(toContactPayload(input));
  });

  it.each([
    ["a API recusa", () => Promise.resolve({ ok: false, status: 422 })],
    ["a rede cai", () => Promise.reject(new Error("timeout"))],
  ])("devolve falha quando %s", async (_case, respond) => {
    const onError = vi.fn();

    const result = await deliverContactMessage({
      apiUrl: "https://api.exemplo.com.br",
      input,
      fetcher: vi.fn().mockImplementation(respond),
      onError,
    });

    expect(result).toBe("failed");
    expect(onError).toHaveBeenCalledOnce();
  });
});
