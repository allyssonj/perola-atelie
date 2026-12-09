import { describe, expect, it } from "vitest";
import { buildWhatsAppUrl, onlyDigits } from "./whatsapp";

describe("onlyDigits", () => {
  it("remove tudo que não é número", () => {
    expect(onlyDigits("+55 (93) 9 9999-0000")).toBe("5593999990000");
  });
});

describe("buildWhatsAppUrl", () => {
  it("monta o link só com o número quando não há mensagem", () => {
    expect(buildWhatsAppUrl("+55 (93) 99999-0000")).toBe(
      "https://wa.me/5593999990000",
    );
  });

  it("codifica a mensagem, incluindo acentos e quebras de linha", () => {
    const url = buildWhatsAppUrl(
      "5593999990000",
      "Olá!\nQuero o kit & a xícara",
    );

    expect(url).toBe(
      "https://wa.me/5593999990000?text=Ol%C3%A1!%0AQuero%20o%20kit%20%26%20a%20x%C3%ADcara",
    );
    expect(new URL(url).searchParams.get("text")).toBe(
      "Olá!\nQuero o kit & a xícara",
    );
  });

  it("ignora mensagem vazia ou só com espaços", () => {
    expect(buildWhatsAppUrl("5593999990000", "   ")).toBe(
      "https://wa.me/5593999990000",
    );
  });
});
