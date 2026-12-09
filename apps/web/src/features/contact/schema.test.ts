import { describe, expect, it } from "vitest";
import { contactSchema } from "./schema";
import { validateContact } from "./validate";

const valid = {
  name: "Maria Silva",
  phone: "(93) 99999-0000",
  email: "maria@exemplo.com",
  interest: "kit",
  message: "Quero 4 kits para presente.",
  consent: true,
};

describe("contactSchema", () => {
  it("aceita um contato completo", () => {
    expect(contactSchema.parse(valid)).toEqual(valid);
  });

  it("aceita sem e-mail e normaliza para undefined", () => {
    expect(contactSchema.parse({ ...valid, email: "" }).email).toBeUndefined();
  });

  it("apara espaços do nome e da mensagem", () => {
    const parsed = contactSchema.parse({
      ...valid,
      name: "  Maria  ",
      message: "  Quero 4 kits para presente.  ",
    });

    expect(parsed.name).toBe("Maria");
    expect(parsed.message).toBe("Quero 4 kits para presente.");
  });

  it.each([
    ["(93) 99999-0000", true],
    ["93999990000", true],
    ["(93) 3515-0000", true],
    ["(93) 89999-0000", false],
    ["99999-0000", false],
    ["", false],
    ["telefone", false],
  ])("telefone %j válido? %s", (phone, expected) => {
    expect(contactSchema.safeParse({ ...valid, phone }).success).toBe(expected);
  });
});

describe("validateContact", () => {
  it("devolve os dados limpos quando está tudo certo", () => {
    expect(validateContact(valid)).toEqual({ ok: true, data: valid });
  });

  it("devolve uma mensagem em português por campo com erro", () => {
    const result = validateContact({
      name: "",
      phone: "123",
      email: "nao-e-email",
      interest: "",
      message: "oi",
      consent: false,
    });

    expect(result).toEqual({
      ok: false,
      fieldErrors: {
        name: "Conte pra gente o seu nome.",
        phone: "Informe o WhatsApp com DDD, ex.: (93) 99999-0000.",
        email: "Confira o e-mail digitado.",
        interest: "Escolha sobre o que você quer falar.",
        message: "Escreva pelo menos uma frase sobre o que você procura.",
        consent: "Precisamos do seu aceite para responder a mensagem.",
      },
    });
  });

  it("recusa assunto fora da lista", () => {
    const result = validateContact({ ...valid, interest: "hackear" });

    expect(result.ok).toBe(false);
  });

  it("limita o tamanho da mensagem", () => {
    const result = validateContact({ ...valid, message: "a".repeat(1001) });

    expect(result).toMatchObject({
      ok: false,
      fieldErrors: { message: "Use até 1000 caracteres." },
    });
  });
});
