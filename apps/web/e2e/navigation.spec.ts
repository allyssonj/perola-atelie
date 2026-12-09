import { expect, test } from "@playwright/test";

test.describe("navegação", () => {
  test("o menu leva até a seção escolhida", async ({ page, isMobile }) => {
    await page.goto("/");

    if (isMobile) {
      await page.getByRole("button", { name: "Abrir menu" }).click();
      const menu = page.getByRole("dialog", { name: "Menu" });
      await expect(menu).toBeVisible();

      await menu.getByRole("link", { name: "Dúvidas" }).click();
      await expect(menu).toBeHidden();
    } else {
      await page
        .getByRole("navigation", { name: "Principal" })
        .getByRole("link", { name: "Dúvidas" })
        .click();
    }

    await expect(page).toHaveURL(/#duvidas$/);
    await expect(
      page.getByRole("heading", { name: "O que costumam perguntar" }),
    ).toBeInViewport();
  });

  test("no celular o menu fecha com Esc e devolve o foco ao botão", async ({
    page,
    isMobile,
  }) => {
    test.skip(!isMobile, "menu lateral só existe no celular");
    await page.goto("/");

    const trigger = page.getByRole("button", { name: "Abrir menu" });
    await trigger.click();
    await expect(page.getByRole("dialog", { name: "Menu" })).toBeVisible();

    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog", { name: "Menu" })).toBeHidden();
    await expect(trigger).toBeFocused();
  });

  test("o primeiro Tab mostra o atalho para pular ao conteúdo", async ({
    page,
    isMobile,
  }) => {
    test.skip(isMobile, "navegação por teclado é verificada no desktop");
    await page.goto("/");

    await page.keyboard.press("Tab");
    const skip = page.getByRole("link", { name: "Pular para o conteúdo" });
    await expect(skip).toBeFocused();
    await expect(skip).toBeInViewport();

    await page.keyboard.press("Enter");
    await expect(page.locator("#conteudo")).toBeFocused();
  });

  test("dá para percorrer o cabeçalho só com o teclado, com foco visível", async ({
    page,
    isMobile,
  }) => {
    test.skip(isMobile, "navegação por teclado é verificada no desktop");
    await page.goto("/");

    const visited: string[] = [];
    for (let step = 0; step < 9; step++) {
      await page.keyboard.press("Tab");
      const info = await page.evaluate(() => {
        const element = document.activeElement as HTMLElement;
        const style = getComputedStyle(element);
        return {
          label:
            element.getAttribute("aria-label") ??
            element.textContent?.trim() ??
            "",
          // Anel de foco do Tailwind é box-shadow; o atalho inicial usa o próprio fundo.
          hasFocusStyle:
            style.boxShadow !== "none" || style.outlineStyle !== "none",
        };
      });

      expect(info.hasFocusStyle, `foco visível em "${info.label}"`).toBe(true);
      visited.push(info.label);
    }

    expect(visited.join(" | ")).toContain("Produtos");
    expect(visited.join(" | ")).toContain("Abrir carrinho (vazio)");
    expect(visited.join(" | ")).toContain("Pedir pelo WhatsApp");
  });

  test("a política de privacidade abre pelo rodapé e explica a LGPD", async ({
    page,
  }) => {
    await page.goto("/");
    await page
      .getByRole("contentinfo")
      .getByRole("link", { name: "Política de privacidade" })
      .click();

    await expect(page).toHaveURL(/\/politica-de-privacidade$/);
    await expect(
      page.getByRole("heading", { level: 1, name: "Política de privacidade" }),
    ).toBeVisible();
    await expect(page.getByText(/Lei 13\.709\/2018/)).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Seus direitos" }),
    ).toBeVisible();
  });

  test("endereço inexistente mostra a página 404 com caminho de volta", async ({
    page,
  }) => {
    const response = await page.goto("/pagina-que-nao-existe");

    expect(response?.status()).toBe(404);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(
      "Esse ponto escapou da agulha",
    );
    await page.getByRole("link", { name: "Voltar para o início" }).click();
    await expect(page).toHaveURL(/\/$/);
  });
});
