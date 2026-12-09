import { describe, expect, it } from "vitest";
import { parseServerEnv } from "./env";

describe("parseServerEnv", () => {
  it("aceita ambiente sem nenhuma variável (site funciona sozinho)", () => {
    expect(parseServerEnv({})).toEqual({
      API_URL: undefined,
      NEXT_PUBLIC_SITE_URL: undefined,
    });
  });

  it("trata string vazia como ausente", () => {
    expect(parseServerEnv({ API_URL: "", NEXT_PUBLIC_SITE_URL: "" })).toEqual({
      API_URL: undefined,
      NEXT_PUBLIC_SITE_URL: undefined,
    });
  });

  it("mantém URLs válidas", () => {
    expect(
      parseServerEnv({
        API_URL: "https://api.exemplo.com.br",
        NEXT_PUBLIC_SITE_URL: "https://www.exemplo.com.br",
      }),
    ).toEqual({
      API_URL: "https://api.exemplo.com.br",
      NEXT_PUBLIC_SITE_URL: "https://www.exemplo.com.br",
    });
  });

  it("falha com mensagem clara quando a URL é inválida", () => {
    expect(() => parseServerEnv({ API_URL: "nao-e-url" })).toThrow(
      /Variáveis de ambiente inválidas — API_URL/,
    );
  });
});
