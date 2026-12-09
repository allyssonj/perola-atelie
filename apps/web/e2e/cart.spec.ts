import { expect, test } from "@playwright/test";

test.describe("carrinho", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/");
  });

  test("adicionar ao carrinho dispara os efeitos e atualiza o contador", async ({
    page,
  }) => {
    const add = page
      .getByRole("article", { name: "Kit sousplat + xícara" })
      .getByRole("button");
    await add.scrollIntoViewIfNeeded();
    await add.click();

    // Efeitos: explosão de enfeites, coração voando até a sacola e botão confirmando.
    await expect(page.locator(".burst-particle").first()).toBeAttached();
    await expect(page.locator(".cart-flyer")).toBeAttached();
    await expect(add).toContainText("Adicionado!");

    await expect(
      page.getByRole("button", { name: "Abrir carrinho (1 item)" }),
    ).toBeVisible();

    // Os efeitos se limpam sozinhos e o botão volta ao normal.
    await expect(page.locator(".burst-particle")).toHaveCount(0);
    await expect(page.locator(".cart-flyer")).toHaveCount(0);
    await expect(add).toContainText("Adicionar ao carrinho");
  });

  test("com movimento reduzido, adiciona sem animação", async ({ page }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });

    const add = page
      .getByRole("article", { name: "Sousplat avulso" })
      .getByRole("button");
    await add.scrollIntoViewIfNeeded();
    await add.click();

    await expect(
      page.getByRole("button", { name: "Abrir carrinho (1 item)" }),
    ).toBeVisible();
    await expect(page.locator(".burst-particle")).toHaveCount(0);
    await expect(page.locator(".cart-flyer")).toHaveCount(0);
  });

  test("monta o pedido e finaliza pelo WhatsApp", async ({ page }) => {
    await page
      .getByRole("article", { name: "Kit sousplat + xícara" })
      .getByRole("button")
      .click();
    await page
      .getByRole("article", { name: "Sousplat avulso" })
      .getByRole("button")
      .click();
    await page
      .getByRole("button", { name: "Abrir carrinho (2 itens)" })
      .click();

    const cart = page.getByRole("dialog", { name: "Seu carrinho" });
    await expect(cart).toBeVisible();

    const plus = cart.getByRole("button", {
      name: "Aumentar quantidade de Sousplat avulso",
    });
    await plus.click();
    await plus.click();
    await plus.click();

    const checkout = cart.getByRole("link", {
      name: /Finalizar pelo WhatsApp/,
    });
    const href = await checkout.getAttribute("href");
    const message = new URL(href ?? "").searchParams.get("text") ?? "";

    expect(href).toMatch(/^https:\/\/wa\.me\/55\d+\?text=/);
    expect(message).toContain("• 1x Kit sousplat + xícara");
    expect(message).toContain("• 4x Sousplat avulso");
    await expect(cart.getByText("A confirmar")).toBeVisible();

    await cart
      .getByRole("button", {
        name: "Remover Kit sousplat + xícara do carrinho",
      })
      .click();
    await expect(cart.getByText("Kit sousplat + xícara")).toHaveCount(0);
  });

  test("o carrinho continua lá depois de recarregar a página", async ({
    page,
  }) => {
    await page
      .getByRole("article", { name: "Kit sousplat + xícara" })
      .getByRole("button")
      .click();
    await expect(
      page.getByRole("button", { name: "Abrir carrinho (1 item)" }),
    ).toBeVisible();

    await page.reload();

    await expect(
      page.getByRole("button", { name: "Abrir carrinho (1 item)" }),
    ).toBeVisible();
  });

  test("carrinho vazio aponta de volta para os produtos", async ({ page }) => {
    await page.getByRole("button", { name: "Abrir carrinho (vazio)" }).click();

    const cart = page.getByRole("dialog", { name: "Seu carrinho" });
    await expect(cart.getByText("Ainda está vazio")).toBeVisible();

    await cart.getByRole("link", { name: "Ver os produtos" }).click();
    await expect(cart).toBeHidden();
    await expect(page).toHaveURL(/#produtos$/);
  });
});
