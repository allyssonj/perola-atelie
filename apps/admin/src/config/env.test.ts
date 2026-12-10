import { describe, expect, it } from "vitest";
import { parseServerEnv } from "./env";

const token = "0123456789abcdef0123456789abcdef";

describe("parseServerEnv", () => {
  it("aceita a configuração completa", () => {
    expect(
      parseServerEnv({
        API_URL: "http://127.0.0.1:8080",
        API_INTERNAL_TOKEN: token,
      }),
    ).toEqual({ API_URL: "http://127.0.0.1:8080", API_INTERNAL_TOKEN: token });
  });

  it("exige a URL da API", () => {
    expect(() => parseServerEnv({ API_INTERNAL_TOKEN: token })).toThrow(
      /Variáveis de ambiente inválidas — API_URL/,
    );
  });

  it("recusa URL inválida", () => {
    expect(() =>
      parseServerEnv({ API_URL: "nao-e-url", API_INTERNAL_TOKEN: token }),
    ).toThrow(/API_URL/);
  });

  it("exige o token interno", () => {
    expect(() => parseServerEnv({ API_URL: "http://api.test" })).toThrow(
      /API_INTERNAL_TOKEN/,
    );
  });

  it("recusa token curto demais", () => {
    expect(() =>
      parseServerEnv({
        API_URL: "http://api.test",
        API_INTERNAL_TOKEN: "curto",
      }),
    ).toThrow(/API_INTERNAL_TOKEN: precisa ter ao menos 32/);
  });

  it("lista todos os erros juntos", () => {
    expect(() => parseServerEnv({})).toThrow(/API_URL.*API_INTERNAL_TOKEN/);
  });
});
