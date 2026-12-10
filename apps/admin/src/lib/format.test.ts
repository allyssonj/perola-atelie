import { describe, expect, it } from "vitest";
import {
  formatDocument,
  formatZip,
  moneyInput,
  parseMoney,
  todayISO,
} from "./format";

describe("parseMoney", () => {
  it.each([
    ["129,90", 12990],
    ["R$ 1.299,5", 129950],
    ["10.50", 1050],
    ["7", 700],
  ])("lê %s como centavos", (text, cents) => {
    expect(parseMoney(text)).toBe(cents);
  });

  it.each(["", "abc", "1,234", "-3", "1.234.567"])("recusa %j", (text) => {
    expect(parseMoney(text)).toBeNull();
  });

  it("volta ao mesmo valor depois de passar pelo campo", () => {
    expect(parseMoney(moneyInput(123456))).toBe(123456);
  });
});

describe("documentos", () => {
  it("põe a máscara em CPF, CNPJ (inclusive alfanumérico) e CEP", () => {
    expect(formatDocument("52998224725")).toBe("529.982.247-25");
    expect(formatDocument("12ABC34501DE35")).toBe("12.ABC.345/01DE-35");
    expect(formatDocument("")).toBe("");
    expect(formatZip("68005000")).toBe("68005-000");
  });
});

describe("todayISO", () => {
  it("usa o dia de Belém, não o do UTC", () => {
    expect(todayISO(new Date("2026-03-10T02:00:00Z"))).toBe("2026-03-09");
  });
});
