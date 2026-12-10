import { describe, expect, it } from "vitest";
import { buildGrid } from "./variants";

const filled = {
  optionIds: ["rosa", "p"],
  sku: "KIT-ROSA-P",
  price: "99,00",
  minStock: "2",
  status: "inactive" as const,
};

describe("buildGrid", () => {
  it("combina as opções e preserva as linhas preenchidas", () => {
    const grid = buildGrid(
      [
        ["rosa", "azul"],
        ["p", "g"],
      ],
      [filled],
    );
    expect(grid.map((row) => row.optionIds.join("+"))).toEqual([
      "rosa+p",
      "rosa+g",
      "azul+p",
      "azul+g",
    ]);
    expect(grid[0]).toBe(filled);
    expect(grid[1]).toMatchObject({ sku: "", status: "active" });
  });

  it("reconhece a linha em qualquer ordem das opções", () => {
    expect(buildGrid([["p"], ["rosa"]], [filled])[0]).toBe(filled);
  });

  it("sem opção escolhida, sobra a variação padrão", () => {
    expect(buildGrid([[], []], [filled])).toEqual([
      { optionIds: [], sku: "", price: "", minStock: "0", status: "active" },
    ]);
  });
});
