import { expect, type Page } from "@playwright/test";

export const MAILPIT_URL =
  process.env.E2E_MAILPIT_URL ?? "http://127.0.0.1:8025";

export async function fillContactForm(page: Page, name: string) {
  const form = page.getByRole("form", { name: "Formulário de contato" });

  await form.getByLabel("Seu nome").fill(name);
  await form.getByLabel("WhatsApp com DDD").pressSequentially("93999990000");
  await form.getByLabel(/E-mail/).fill("maria@exemplo.com");
  await form.getByText("Kit sousplat + xícara").click();
  await form
    .getByLabel("Mensagem", { exact: true })
    .fill("Quero 4 kits para presente de casamento.");
  await form
    .getByRole("checkbox", { name: /Aceito que a Pérola Ateliê/ })
    .check();

  return form;
}

export async function submitContactForm(page: Page, name: string) {
  const form = await fillContactForm(page, name);
  await form.getByRole("button", { name: "Enviar mensagem" }).click();
}

type MailpitMessage = { Subject: string; To: { Address: string }[] };

/** Espera o aviso chegar ao Mailpit (o envio acontece pela fila, em segundo plano). */
export async function waitForMail(query: string): Promise<MailpitMessage> {
  let found: MailpitMessage | undefined;

  await expect
    .poll(
      async () => {
        const response = await fetch(
          `${MAILPIT_URL}/api/v1/search?query=${encodeURIComponent(query)}`,
        );
        const body = (await response.json()) as { messages?: MailpitMessage[] };
        found = body.messages?.[0];
        return found !== undefined;
      },
      {
        timeout: 20_000,
        message: `e-mail com "${query}" não chegou ao Mailpit`,
      },
    )
    .toBe(true);

  return found as MailpitMessage;
}
