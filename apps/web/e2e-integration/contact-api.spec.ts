import { randomUUID } from "node:crypto";
import { expect, test } from "@playwright/test";
import { submitContactForm, waitForMail } from "./helpers";
import { randomVisitorIp } from "./visitor-ip";

test.describe("formulário de contato com a API no ar", () => {
  test("a mensagem é gravada e o ateliê recebe o aviso por e-mail", async ({
    page,
  }) => {
    const name = `Maria ${randomUUID().slice(0, 8)}`;

    await page.goto("/#contato");
    await submitContactForm(page, name);

    // Sucesso de verdade: nada de "Falta só um toque" (o desvio para o WhatsApp).
    await expect(
      page.getByRole("heading", { name: /^Recebemos/ }),
    ).toBeVisible();
    await expect(
      page.getByRole("link", { name: "Enviar pelo WhatsApp" }),
    ).toHaveCount(0);

    const mail = await waitForMail(name);
    expect(mail.Subject).toContain("Kit sousplat + xícara");
  });

  test.describe("limite de envios", () => {
    // IP exclusivo: o limite é por IP e não pode ser consumido pelos outros testes.
    test.use({ extraHTTPHeaders: { "x-forwarded-for": randomVisitorIp() } });

    test("o 6º envio do mesmo IP em 10 minutos cai no WhatsApp (limite da API)", async ({
      page,
    }) => {
      await page.goto("/#contato");

      for (let i = 1; i <= 5; i++) {
        await submitContactForm(page, `Limite ${randomUUID().slice(0, 6)}`);
        await expect(
          page.getByRole("heading", { name: /^Recebemos/ }),
        ).toBeVisible();
        await page.reload();
      }

      await submitContactForm(page, "Limite estourado");
      await expect(
        page.getByRole("heading", { name: "Falta só um toque" }),
      ).toBeVisible();
    });
  });
});
