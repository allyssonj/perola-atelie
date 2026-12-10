import { expect, test } from "@playwright/test";
import { submitContactForm } from "./helpers";

test.describe("formulário de contato com a API fora do ar", () => {
  test("o site continua de pé e oferece o WhatsApp com a mensagem pronta", async ({
    page,
  }) => {
    await page.goto("/#contato");
    await submitContactForm(page, "Maria Silva");

    await expect(
      page.getByRole("heading", { name: "Falta só um toque" }),
    ).toBeVisible();

    const href = await page
      .getByRole("link", { name: "Enviar pelo WhatsApp" })
      .getAttribute("href");
    expect(href).toMatch(/^https:\/\/wa\.me\/55\d+\?text=/);
    expect(new URL(href ?? "").searchParams.get("text")).toContain(
      "Quero 4 kits para presente de casamento.",
    );
  });
});
