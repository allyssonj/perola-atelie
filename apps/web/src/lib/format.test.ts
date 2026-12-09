import { describe, expect, it } from "vitest";
import { formatBRL, formatPhoneBR } from "./format";

describe("formatBRL", () => {
  it.each([
    [12990, "R$ 129,90"],
    [500, "R$ 5,00"],
    [123456789, "R$ 1.234.567,89"],
  ])("formata %i centavos como %s", (cents, expected) => {
    expect(formatBRL(cents)).toBe(expected);
  });
});

describe("formatPhoneBR", () => {
  it.each([
    ["", ""],
    ["9", "(9"],
    ["93", "(93"],
    ["939", "(93) 9"],
    ["939999", "(93) 9999"],
    ["9399990000", "(93) 9999-0000"],
    ["93999990000", "(93) 99999-0000"],
  ])("mascara %j como %j", (input, expected) => {
    expect(formatPhoneBR(input)).toBe(expected);
  });

  it("descarta letras e dígitos além do 11º", () => {
    expect(formatPhoneBR("93 9 9999-0000 ramal 123")).toBe("(93) 99999-0000");
  });
});
