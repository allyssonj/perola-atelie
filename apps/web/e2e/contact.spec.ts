import { expect, test } from "@playwright/test";

test.describe("formulário de contato", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/#contato");
  });

  test("enviar vazio mostra os erros e foca o primeiro campo", async ({
    page,
  }) => {
    const form = page.getByRole("form", { name: "Formulário de contato" });
    await form.getByRole("button", { name: "Enviar mensagem" }).click();

    await expect(form.getByText("Conte pra gente o seu nome.")).toBeVisible();
    await expect(
      form.getByText("Informe o WhatsApp com DDD, ex.: (93) 99999-0000."),
    ).toBeVisible();
    await expect(
      form.getByText("Escolha sobre o que você quer falar."),
    ).toBeVisible();
    await expect(
      form.getByText("Escreva pelo menos uma frase sobre o que você procura."),
    ).toBeVisible();
    await expect(
      form.getByText("Precisamos do seu aceite para responder a mensagem."),
    ).toBeVisible();
    await expect(form.getByLabel("Seu nome")).toBeFocused();
    await expect(form.getByLabel("Seu nome")).toHaveAttribute(
      "aria-invalid",
      "true",
    );
  });

  test("mascara o telefone e recusa número incompleto", async ({ page }) => {
    const form = page.getByRole("form", { name: "Formulário de contato" });
    const phone = form.getByLabel("WhatsApp com DDD");

    await phone.pressSequentially("9399999");
    await expect(phone).toHaveValue("(93) 9999-9");

    await form.getByRole("button", { name: "Enviar mensagem" }).click();
    await expect(
      form.getByText("Informe o WhatsApp com DDD, ex.: (93) 99999-0000."),
    ).toBeVisible();
  });

  test("sem a API no ar, o envio oferece o WhatsApp com a mensagem pronta", async ({
    page,
  }) => {
    const form = page.getByRole("form", { name: "Formulário de contato" });

    await form.getByLabel("Seu nome").fill("Maria Silva");
    await form.getByLabel("WhatsApp com DDD").pressSequentially("93999990000");
    await form.getByLabel(/E-mail/).fill("maria@exemplo.com");
    await form.getByText("Encomenda personalizada").click();
    await form
      .getByLabel("Mensagem", { exact: true })
      .fill("Quero um jogo de 6 sousplats para o chá da minha mãe.");
    await form
      .getByRole("checkbox", { name: /Aceito que a Pérola Ateliê/ })
      .check();
    await form.getByRole("button", { name: "Enviar mensagem" }).click();

    await expect(
      page.getByRole("heading", { name: "Falta só um toque" }),
    ).toBeVisible();

    const link = page.getByRole("link", { name: "Enviar pelo WhatsApp" });
    const href = await link.getAttribute("href");
    const message = new URL(href ?? "").searchParams.get("text");

    expect(href).toMatch(/^https:\/\/wa\.me\/55\d+\?text=/);
    expect(message).toBe(
      "Olá! Sou Maria Silva e vim pelo site.\nAssunto: Encomenda personalizada\n\nQuero um jogo de 6 sousplats para o chá da minha mãe.",
    );

    await page.getByRole("button", { name: "Voltar ao formulário" }).click();
    await expect(
      page.getByRole("form", { name: "Formulário de contato" }),
    ).toBeVisible();
  });

  test("o aceite da LGPD não vem marcado e leva à política", async ({
    page,
  }) => {
    const form = page.getByRole("form", { name: "Formulário de contato" });

    await expect(
      form.getByRole("checkbox", { name: /Aceito que a Pérola Ateliê/ }),
    ).not.toBeChecked();
    await expect(
      form.getByRole("link", { name: "política de privacidade" }),
    ).toHaveAttribute("href", "/politica-de-privacidade");
  });

  test("dá para preencher e enviar só com o teclado", async ({
    page,
    isMobile,
  }) => {
    test.skip(isMobile, "navegação por teclado é verificada no desktop");
    const form = page.getByRole("form", { name: "Formulário de contato" });

    await form.getByLabel("Seu nome").focus();
    await page.keyboard.type("Ana");
    await page.keyboard.press("Tab");
    await page.keyboard.type("93999990000");
    await page.keyboard.press("Tab"); // e-mail (opcional)
    await page.keyboard.press("Tab"); // grupo de assunto
    await page.keyboard.press("Space");
    await expect(
      form.getByRole("radio", { name: "Kit sousplat + xícara" }),
    ).toBeChecked();
    await page.keyboard.press("ArrowRight");
    await expect(
      form.getByRole("radio", { name: "Sousplat avulso" }),
    ).toBeChecked();
    await page.keyboard.press("Tab");
    await page.keyboard.type("Quero dois sousplats avulsos.");
    await page.keyboard.press("Tab");
    await page.keyboard.press("Space");
    await expect(
      form.getByRole("checkbox", { name: /Aceito que a Pérola Ateliê/ }),
    ).toBeChecked();
    await page.keyboard.press("Tab"); // link da política
    await page.keyboard.press("Tab");
    await expect(
      form.getByRole("button", { name: "Enviar mensagem" }),
    ).toBeFocused();
    await page.keyboard.press("Enter");

    await expect(
      page.getByRole("heading", { name: "Falta só um toque" }),
    ).toBeVisible();
  });
});
