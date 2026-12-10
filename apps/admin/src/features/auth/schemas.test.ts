import { describe, expect, it } from "vitest";
import {
  changePasswordSchema,
  fieldErrorsFromZod,
  loginSchema,
  readFields,
  setPasswordSchema,
  twoFactorLoginSchema,
} from "./schemas";

describe("loginSchema", () => {
  it("aceita e-mail e senha, aparando o e-mail", () => {
    const parsed = loginSchema.parse({
      email: "  maria@exemplo.com ",
      password: "x",
    });

    expect(parsed.email).toBe("maria@exemplo.com");
  });

  it("aponta os campos vazios ou inválidos", () => {
    const result = loginSchema.safeParse({
      email: "isso-nao-e-email",
      password: "",
    });

    expect(result.success).toBe(false);
    if (result.success) return;
    expect(fieldErrorsFromZod(result.error)).toEqual({
      email: "Informe um e-mail válido.",
      password: "Informe a senha.",
    });
  });
});

describe("twoFactorLoginSchema", () => {
  it("apara o código", () => {
    expect(twoFactorLoginSchema.parse({ code: " 123456 " }).code).toBe(
      "123456",
    );
  });

  it("recusa código curto", () => {
    expect(twoFactorLoginSchema.safeParse({ code: "123" }).success).toBe(false);
  });
});

describe("setPasswordSchema", () => {
  const base = {
    token: "abc",
    password: "uma frase bem longa",
    confirmPassword: "uma frase bem longa",
  };

  it("aceita senha com 12+ caracteres iguais nos dois campos", () => {
    expect(setPasswordSchema.safeParse(base).success).toBe(true);
  });

  it("recusa senha curta", () => {
    const result = setPasswordSchema.safeParse({
      ...base,
      password: "curta",
      confirmPassword: "curta",
    });

    expect(result.success).toBe(false);
    if (result.success) return;
    expect(fieldErrorsFromZod(result.error).password).toMatch(/ao menos 12/);
  });

  it("recusa confirmação diferente", () => {
    const result = setPasswordSchema.safeParse({
      ...base,
      confirmPassword: "outra frase bem longa",
    });

    expect(result.success).toBe(false);
    if (result.success) return;
    expect(fieldErrorsFromZod(result.error).confirmPassword).toBe(
      "As senhas não são iguais.",
    );
  });

  it("recusa senha acima de 128 caracteres", () => {
    const long = "a".repeat(129);

    expect(
      setPasswordSchema.safeParse({
        ...base,
        password: long,
        confirmPassword: long,
      }).success,
    ).toBe(false);
  });
});

describe("changePasswordSchema", () => {
  it("exige a senha atual", () => {
    const result = changePasswordSchema.safeParse({
      currentPassword: "",
      newPassword: "uma frase bem longa",
      confirmPassword: "uma frase bem longa",
    });

    expect(result.success).toBe(false);
    if (result.success) return;
    expect(fieldErrorsFromZod(result.error).currentPassword).toBe(
      "Informe a senha.",
    );
  });
});

describe("readFields", () => {
  it("ignora arquivos e devolve só texto", () => {
    const data = new FormData();
    data.set("a", "1");
    data.set("arquivo", new Blob(["x"]), "x.txt");

    expect(readFields(data)).toEqual({ a: "1" });
  });
});
