import { describe, expect, it, vi } from "vitest";

vi.mock("./api", () => ({ getApi: vi.fn() }));

import { toMutationResult, uuid } from "./mutation";

const response = new Response();

describe("toMutationResult", () => {
  it("devolve o id do registro criado", () => {
    expect(
      toMutationResult({ ok: true, data: { id: "abc" }, response }),
    ).toEqual({
      ok: true,
      id: "abc",
    });
    expect(toMutationResult({ ok: true, data: undefined, response })).toEqual({
      ok: true,
    });
  });

  it("leva a mensagem e os erros de campo", () => {
    expect(
      toMutationResult({
        ok: false,
        failure: {
          status: 409,
          message: "Em uso.",
          fieldErrors: { slug: "Já existe." },
        },
      }),
    ).toEqual({
      ok: false,
      message: "Em uso.",
      fieldErrors: { slug: "Já existe." },
    });
  });
});

describe("uuid", () => {
  it("recusa id que escaparia do caminho", () => {
    expect(() => uuid("../roles")).toThrow();
  });
});
