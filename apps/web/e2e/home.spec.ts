import { expect, test } from "@playwright/test";

test.describe("página inicial", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/");
  });

  test("apresenta o produto no primeiro bloco, com um único h1", async ({
    page,
  }) => {
    await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "O sousplat de crochê que deixa o café com cara de visita",
    );
    await expect(
      page.getByText("Peças de 15 cm em barbante de algodão"),
    ).toBeVisible();
  });

  test("tem todas as seções, na ordem planejada", async ({ page }) => {
    const headings = await page
      .getByRole("heading", { level: 2 })
      .allTextContents();

    expect(headings.slice(0, 8)).toEqual([
      "Dois jeitos de levar",
      "Ponto por ponto, do centro até o bico",
      "Presente que a pessoa usa no dia seguinte",
      "Do oi à entrega em quatro passos",
      "Para durar muitos cafés",
      "O que costumam perguntar",
      "Conte o que você procura",
      "Pronta para pôr a mesa do café?",
    ]);
  });

  test("mostra o kit e o avulso, sem preço inventado", async ({ page }) => {
    const kit = page.getByRole("article", { name: "Kit sousplat + xícara" });
    const avulso = page.getByRole("article", { name: "Sousplat avulso" });

    await expect(kit).toBeVisible();
    await expect(avulso).toBeVisible();
    await expect(kit.getByText("Valor sob consulta")).toBeVisible();
    await expect(page.getByText(/R\$\s?\d/)).toHaveCount(0);
  });

  test("os botões de WhatsApp abrem a conversa certa em nova aba", async ({
    page,
  }) => {
    const hero = page
      .getByRole("link", { name: /Pedir pelo WhatsApp/ })
      .first();
    const href = await hero.getAttribute("href");

    expect(href).toMatch(/^https:\/\/wa\.me\/55\d{10,11}\?text=/);
    expect(new URL(href ?? "").searchParams.get("text")).toContain(
      "Pérola Ateliê",
    );
    await expect(hero).toHaveAttribute("target", "_blank");
    await expect(hero).toHaveAttribute("rel", "noopener noreferrer");

    const float = page.getByRole("link", {
      name: "Conversar pelo WhatsApp (abre em nova aba)",
    });
    await expect(float).toBeVisible();
    await expect(float).toHaveAttribute(
      "href",
      /^https:\/\/wa\.me\/55\d+\?text=/,
    );
  });

  test("o botão flutuante do WhatsApp continua na tela ao rolar", async ({
    page,
  }) => {
    await page
      .getByRole("heading", { name: "O que costumam perguntar" })
      .scrollIntoViewIfNeeded();

    await expect(
      page.getByRole("link", {
        name: "Conversar pelo WhatsApp (abre em nova aba)",
      }),
    ).toBeInViewport();
  });

  test("mostra as redes sociais e os dados de contato", async ({ page }) => {
    const contact = page.locator("#contato");

    await expect(
      contact.getByRole("link", { name: /Instagram/ }),
    ).toHaveAttribute("href", /^https:\/\/www\.instagram\.com\//);
    await expect(
      contact.getByRole("link", { name: /Facebook/ }),
    ).toHaveAttribute("href", /^https:\/\/www\.facebook\.com\//);
    await expect(contact.getByRole("link", { name: /E-mail/ })).toHaveAttribute(
      "href",
      /^mailto:/,
    );
    await expect(
      contact.getByText("Altamira, Pará · envio para todo o Brasil"),
    ).toBeVisible();
  });

  test("as respostas das dúvidas estão no HTML e abrem uma de cada vez", async ({
    page,
  }) => {
    const first = page.locator("details", {
      hasText: "Qual é o tamanho do sousplat?",
    });
    const second = page.locator("details", { hasText: "O que vem no kit?" });

    // Mesmo fechada, a resposta precisa estar no HTML para o buscador ler.
    await expect(first.locator("p")).toHaveText(/Tem 15 cm de diâmetro/);
    await expect(first.locator("p")).toBeHidden();

    await first.locator("summary").click();
    await expect(first.locator("p")).toBeVisible();

    await second.locator("summary").click();
    await expect(second.locator("p")).toBeVisible();
    await expect(first.locator("p")).toBeHidden();
  });

  test("não tem rolagem horizontal", async ({ page }) => {
    const overflow = await page.evaluate(
      () =>
        document.documentElement.scrollWidth -
        document.documentElement.clientWidth,
    );

    expect(overflow).toBeLessThanOrEqual(0);
  });

  test("não registra erro no console", async ({ page }) => {
    const errors: string[] = [];
    page.on("console", (message) => {
      if (message.type() === "error") errors.push(message.text());
    });
    page.on("pageerror", (error) => errors.push(error.message));

    await page.reload();
    await page
      .getByRole("heading", { name: "Conte o que você procura" })
      .scrollIntoViewIfNeeded();

    expect(errors).toEqual([]);
  });
});
