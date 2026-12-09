import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

const WCAG_TAGS = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"];

/** Rola a página inteira para que todos os blocos já tenham entrado antes da auditoria. */
async function revealEverything(page: Page) {
  await page.evaluate(async () => {
    for (let y = 0; y < document.documentElement.scrollHeight; y += 400) {
      window.scrollTo({ top: y, behavior: "instant" });
      await new Promise((resolve) => setTimeout(resolve, 40));
    }
    window.scrollTo({ top: 0, behavior: "instant" });
  });
  await page.waitForTimeout(900);
}

async function audit(page: Page) {
  const results = await new AxeBuilder({ page }).withTags(WCAG_TAGS).analyze();

  return results.violations.map((violation) => ({
    id: violation.id,
    impact: violation.impact,
    nodes: violation.nodes.map((node) => node.target.join(" ")),
  }));
}

test.describe("acessibilidade (axe, WCAG 2.2 AA)", () => {
  test("página inicial", async ({ page }) => {
    await page.goto("/");
    await revealEverything(page);

    expect(await audit(page)).toEqual([]);
  });

  test("página inicial com uma dúvida aberta e erros no formulário", async ({
    page,
  }) => {
    await page.goto("/");
    await revealEverything(page);
    await page.locator("#duvidas summary").first().click();
    await page.getByRole("button", { name: "Enviar mensagem" }).click();
    await expect(page.getByText("Conte pra gente o seu nome.")).toBeVisible();

    expect(await audit(page)).toEqual([]);
  });

  test("carrinho aberto com itens", async ({ page }) => {
    await page.goto("/");
    await page
      .getByRole("article", { name: "Kit sousplat + xícara" })
      .getByRole("button")
      .click();
    await page.getByRole("button", { name: "Abrir carrinho (1 item)" }).click();
    await expect(
      page.getByRole("dialog", { name: "Seu carrinho" }),
    ).toBeVisible();
    await page.waitForTimeout(500);

    expect(await audit(page)).toEqual([]);
  });

  test("menu do celular aberto", async ({ page, isMobile }) => {
    test.skip(!isMobile, "menu lateral só existe no celular");
    await page.goto("/");
    await revealEverything(page);
    await page.getByRole("button", { name: "Abrir menu" }).click();
    await expect(page.getByRole("dialog", { name: "Menu" })).toBeVisible();
    await page.waitForTimeout(500);

    expect(await audit(page)).toEqual([]);
  });

  test("política de privacidade", async ({ page }) => {
    await page.goto("/politica-de-privacidade");

    expect(await audit(page)).toEqual([]);
  });

  test("alvos de toque têm pelo menos 44px no celular", async ({
    page,
    isMobile,
  }) => {
    test.skip(!isMobile, "medida de toque vale para o celular");
    await page.goto("/");
    await revealEverything(page);

    const small = await page
      .locator(
        "main a, main button, header a, header button, main summary, main label:has(input[type=radio])",
      )
      .evaluateAll((elements) =>
        elements
          .filter((element) => {
            const rect = element.getBoundingClientRect();
            const style = getComputedStyle(element);
            const visible =
              rect.width > 0 &&
              rect.height > 0 &&
              style.visibility !== "hidden";
            // Links dentro de frase seguem a exceção "inline" da WCAG 2.5.8.
            const inline = style.display === "inline";
            return visible && !inline && (rect.height < 44 || rect.width < 44);
          })
          .map(
            (element) =>
              `${element.tagName} "${element.textContent?.trim().slice(0, 30)}" ${Math.round(element.getBoundingClientRect().width)}x${Math.round(element.getBoundingClientRect().height)}`,
          ),
      );

    expect(small).toEqual([]);
  });
});
