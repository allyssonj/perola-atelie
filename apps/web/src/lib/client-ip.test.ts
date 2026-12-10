import { describe, expect, it } from "vitest";
import { clientIpFrom } from "./client-ip";

const headers = (values: Record<string, string>) => ({
  get: (name: string) => values[name] ?? null,
});

describe("clientIpFrom", () => {
  it("usa a última entrada de X-Forwarded-For (a do nosso proxy)", () => {
    expect(
      clientIpFrom(headers({ "x-forwarded-for": "1.1.1.1, 203.0.113.9" })),
    ).toBe("203.0.113.9");
  });

  it("ignora entradas inválidas", () => {
    expect(
      clientIpFrom(headers({ "x-forwarded-for": "203.0.113.9, lixo" })),
    ).toBe("203.0.113.9");
  });

  it("aceita IPv6", () => {
    expect(clientIpFrom(headers({ "x-forwarded-for": "2001:db8::1" }))).toBe(
      "2001:db8::1",
    );
  });

  it("cai para X-Real-IP", () => {
    expect(clientIpFrom(headers({ "x-real-ip": "198.51.100.4" }))).toBe(
      "198.51.100.4",
    );
  });

  it("devolve undefined sem nenhum IP válido", () => {
    expect(clientIpFrom(headers({}))).toBeUndefined();
    expect(
      clientIpFrom(headers({ "x-forwarded-for": "x", "x-real-ip": "y" })),
    ).toBeUndefined();
  });
});
