import { describe, expect, it } from "vitest";
import { parseServerEnv } from "./env";

const token = "0123456789abcdef0123456789abcdef";

describe("parseServerEnv", () => {
  it("aceita ambiente sem nenhuma variável (site funciona sozinho)", () => {
    expect(parseServerEnv({})).toEqual({
      API_URL: undefined,
      API_INTERNAL_TOKEN: undefined,
      WEB_REVALIDATE_TOKEN: undefined,
      NEXT_PUBLIC_SITE_URL: undefined,
    });
  });

  it("trata string vazia como ausente", () => {
    expect(
      parseServerEnv({
        API_URL: "",
        API_INTERNAL_TOKEN: "",
        NEXT_PUBLIC_SITE_URL: "",
      }),
    ).toEqual({
      API_URL: undefined,
      API_INTERNAL_TOKEN: undefined,
      WEB_REVALIDATE_TOKEN: undefined,
      NEXT_PUBLIC_SITE_URL: undefined,
    });
  });

  it("mantém valores válidos", () => {
    expect(
      parseServerEnv({
        API_URL: "https://api.exemplo.com.br",
        API_INTERNAL_TOKEN: token,
        NEXT_PUBLIC_SITE_URL: "https://www.exemplo.com.br",
      }),
    ).toEqual({
      API_URL: "https://api.exemplo.com.br",
      API_INTERNAL_TOKEN: token,
      NEXT_PUBLIC_SITE_URL: "https://www.exemplo.com.br",
    });
  });

  it("falha com mensagem clara quando a URL é inválida", () => {
    expect(() => parseServerEnv({ API_URL: "nao-e-url" })).toThrow(
      /Variáveis de ambiente inválidas — API_URL/,
    );
  });

  it("exige o token interno quando a API está configurada", () => {
    expect(() =>
      parseServerEnv({ API_URL: "https://api.exemplo.com.br" }),
    ).toThrow(/API_INTERNAL_TOKEN: obrigatória/);
  });

  it("recusa token curto demais", () => {
    expect(() =>
      parseServerEnv({
        API_URL: "https://api.exemplo.com.br",
        API_INTERNAL_TOKEN: "curto",
      }),
    ).toThrow(/API_INTERNAL_TOKEN: precisa ter ao menos 32/);
  });

  it("não cobra o token quando não há API", () => {
    expect(() => parseServerEnv({ API_INTERNAL_TOKEN: "curto" })).not.toThrow();
  });

  it("recusa token de revalidação curto", () => {
    expect(() => parseServerEnv({ WEB_REVALIDATE_TOKEN: "curto" })).toThrow(
      /WEB_REVALIDATE_TOKEN/,
    );
  });
});
