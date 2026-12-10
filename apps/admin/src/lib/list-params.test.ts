import { describe, expect, it } from "vitest";
import { listQuery } from "./list-params";

describe("listQuery", () => {
  it("usa os padrões sem nada na URL", () => {
    expect(listQuery({})).toEqual({
      page: 1,
      perPage: 20,
      q: undefined,
      sort: undefined,
    });
  });

  it("ignora paginação absurda e filtro que a tela não pediu", () => {
    expect(
      listQuery(
        {
          page: "-3",
          perPage: "5000",
          q: ["  anel  ", "outro"],
          status: "new",
          segredo: "x",
        },
        ["status"],
      ),
    ).toEqual({
      page: 1,
      perPage: 20,
      q: "anel",
      sort: undefined,
      status: "new",
    });
  });

  it("corta a busca no limite da API", () => {
    expect(listQuery({ q: "a".repeat(300) }).q).toHaveLength(100);
  });
});
