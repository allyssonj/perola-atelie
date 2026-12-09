import { expect, test } from "@playwright/test";

test.describe("efeitos de rolagem", () => {
  test("a linha de progresso acompanha a rolagem", async ({ page }) => {
    await page.goto("/");

    const progress = () =>
      page.evaluate(() =>
        Number(
          getComputedStyle(document.documentElement).getPropertyValue(
            "--scroll-progress",
          ),
        ),
      );

    expect(await progress()).toBe(0);

    await page.evaluate(() =>
      window.scrollTo({
        top: document.documentElement.scrollHeight,
        behavior: "instant",
      }),
    );
    await expect.poll(progress).toBeGreaterThan(0.95);
  });

  test("os blocos abaixo da dobra entram quando chegam na tela", async ({
    page,
  }) => {
    await page.goto("/");

    const block = page.locator("#duvidas .reveal").first();
    await expect(block).toHaveAttribute("data-reveal", "hidden");

    await block.scrollIntoViewIfNeeded();
    await expect(block).toHaveAttribute("data-reveal", "shown");
    await expect(block).toHaveCSS("opacity", "1");
  });

  test("o que já está na tela ao abrir nunca é escondido", async ({ page }) => {
    await page.goto("/");

    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expect(
      page.locator("[data-reveal='hidden']").first(),
    ).not.toBeInViewport();
  });

  test("com movimento reduzido, nada fica invisível esperando animação", async ({
    page,
  }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto("/");

    const hidden = await page
      .locator(".reveal")
      .evaluateAll(
        (elements) =>
          elements.filter(
            (element) => getComputedStyle(element).opacity !== "1",
          ).length,
      );

    expect(hidden).toBe(0);
  });

  test("sem JavaScript, todo o conteúdo continua visível", async ({
    browser,
  }) => {
    const context = await browser.newContext({ javaScriptEnabled: false });
    const page = await context.newPage();
    await page.goto("/");

    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "O que costumam perguntar" }),
    ).toBeVisible();
    await expect(
      page.getByRole("form", { name: "Formulário de contato" }),
    ).toBeVisible();
    expect(await page.locator("[data-reveal='hidden']").count()).toBe(0);

    await context.close();
  });
});
