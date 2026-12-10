import { describe, expect, it } from "vitest";
import { apiConnectionFrom } from "./api";

describe("apiConnectionFrom", () => {
  it("devolve a URL e o token quando os dois existem", () => {
    expect(
      apiConnectionFrom({
        API_URL: "https://api.exemplo.com.br",
        API_INTERNAL_TOKEN: "segredo",
      }),
    ).toEqual({
      baseUrl: "https://api.exemplo.com.br",
      internalToken: "segredo",
    });
  });

  it.each([
    [{ API_URL: undefined, API_INTERNAL_TOKEN: "segredo" }],
    [{ API_URL: "https://api.exemplo.com.br", API_INTERNAL_TOKEN: undefined }],
    [{ API_URL: undefined, API_INTERNAL_TOKEN: undefined }],
  ])("sem API configurada devolve undefined (%o)", (input) => {
    expect(apiConnectionFrom(input)).toBeUndefined();
  });
});
