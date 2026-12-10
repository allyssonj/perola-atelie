import { describe, expect, it, vi } from "vitest";
import { HONEYPOT_FIELD } from "./honeypot";
import { processContactForm } from "./process";

function form(overrides: Record<string, string | null> = {}): FormData {
  const data = new FormData();
  const fields: Record<string, string | null> = {
    name: "Maria Silva",
    phone: "(93) 99999-0000",
    email: "",
    interest: "kit",
    message: "Quero 4 kits para presente.",
    consent: "on",
    ...overrides,
  };

  for (const [key, value] of Object.entries(fields)) {
    if (value !== null) data.set(key, value);
  }

  return data;
}

const options = { whatsappNumber: "5593991234567" };
const api = {
  baseUrl: "https://api.exemplo.com.br",
  internalToken: "0123456789abcdef0123456789abcdef",
};

describe("processContactForm", () => {
  it("confirma o envio quando a API aceita", async () => {
    const deliver = vi.fn().mockResolvedValue("sent");

    const state = await processContactForm(form(), {
      ...options,
      api,
      clientIp: "203.0.113.9",
      deliver,
    });

    expect(state).toEqual({ status: "success", name: "Maria Silva" });
    expect(deliver).toHaveBeenCalledWith({
      api,
      clientIp: "203.0.113.9",
      input: expect.objectContaining({
        name: "Maria Silva",
        interest: "kit",
        consent: true,
      }),
    });
  });

  it("sem API, oferece o WhatsApp com a mensagem já escrita e guarda o que foi digitado", async () => {
    const state = await processContactForm(form(), {
      ...options,
      deliver: vi.fn().mockResolvedValue("unavailable"),
    });

    expect(state.status).toBe("fallback");
    if (state.status !== "fallback") return;

    expect(state.reason).toBe("unavailable");
    expect(state.values.name).toBe("Maria Silva");

    const url = new URL(state.whatsappUrl);
    expect(url.origin + url.pathname).toBe("https://wa.me/5593991234567");
    expect(url.searchParams.get("text")).toBe(
      "Olá! Sou Maria Silva e vim pelo site.\nAssunto: Kit sousplat + xícara\n\nQuero 4 kits para presente.",
    );
  });

  it("quando a API falha, também cai para o WhatsApp", async () => {
    const state = await processContactForm(form(), {
      ...options,
      api,
      deliver: vi.fn().mockResolvedValue("failed"),
    });

    expect(state).toMatchObject({ status: "fallback", reason: "failed" });
  });

  it("devolve erros por campo e não tenta enviar quando os dados são inválidos", async () => {
    const deliver = vi.fn();

    const state = await processContactForm(form({ name: "", consent: null }), {
      ...options,
      deliver,
    });

    expect(state).toMatchObject({
      status: "invalid",
      fieldErrors: {
        name: "Conte pra gente o seu nome.",
        consent: "Precisamos do seu aceite para responder a mensagem.",
      },
      values: { phone: "(93) 99999-0000", consent: false },
    });
    expect(deliver).not.toHaveBeenCalled();
  });

  it("descarta em silêncio o envio de robô (campo-isca preenchido)", async () => {
    const deliver = vi.fn();

    const state = await processContactForm(
      form({ [HONEYPOT_FIELD]: "http://spam.example" }),
      {
        ...options,
        api,
        deliver,
      },
    );

    expect(state.status).toBe("success");
    expect(deliver).not.toHaveBeenCalled();
  });
});
