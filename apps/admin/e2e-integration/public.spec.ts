import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

// Telas que não dependem da API: valem com ela fora do ar.

test.describe("telas públicas do painel", () => {
  test("a entrada renderiza, é noindex e tem CSP com nonce", async ({
    page,
  }) => {
    const response = await page.goto("/entrar");

    expect(response?.headers()["x-robots-tag"]).toContain("noindex");
    const csp = response?.headers()["content-security-policy"] ?? "";
    expect(csp).toMatch(/script-src 'self' 'nonce-[^']+' 'strict-dynamic'/);
    expect(csp).toContain("frame-ancestors 'none'");
    expect(response?.headers()["cache-control"]).toContain("no-store");

    await expect(page.locator('meta[name="robots"]')).toHaveAttribute(
      "content",
      /noindex/,
    );
    await expect(page.getByRole("heading", { name: "Entrar" })).toBeVisible();
    await expect(page.getByLabel("E-mail")).toBeVisible();
    await expect(page.getByLabel("Senha", { exact: true })).toBeVisible();
  });

  test("a hidratação funciona sob o CSP (botão de mostrar senha)", async ({
    page,
  }) => {
    const violations: string[] = [];
    page.on("console", (message) => {
      if (message.text().includes("Content Security Policy")) {
        violations.push(message.text());
      }
    });

    await page.goto("/entrar");
    await page.getByRole("button", { name: "Mostrar senha" }).click();

    await expect(page.getByLabel("Senha", { exact: true })).toHaveAttribute(
      "type",
      "text",
    );
    expect(violations).toEqual([]);
  });

  for (const path of ["/", "/conta", "/conta/2fa"]) {
    test(`${path} sem sessão redireciona para a entrada`, async ({ page }) => {
      await page.goto(path);

      await expect(page).toHaveURL(/\/entrar$/);
    });
  }

  test("a verificação em duas etapas sem desafio volta para a entrada", async ({
    page,
  }) => {
    await page.goto("/entrar/verificacao");

    await expect(page).toHaveURL(/\/entrar$/);
  });

  test("convite e redefinição sem token avisam do link", async ({ page }) => {
    await page.goto("/convite");
    await expect(
      page.getByRole("alert").filter({ hasText: "Link incompleto" }),
    ).toBeVisible();

    await page.goto("/redefinir-senha");
    await expect(
      page.getByRole("alert").filter({ hasText: "Link incompleto" }),
    ).toBeVisible();
  });

  test("a entrada valida os campos antes de chamar a API", async ({ page }) => {
    await page.goto("/entrar");
    await page.getByRole("button", { name: "Entrar" }).click();

    await expect(page.getByText("Informe o e-mail.")).toBeVisible();
    await expect(page.getByText("Informe a senha.")).toBeVisible();
    await expect(page.getByLabel("E-mail")).toHaveAttribute(
      "aria-invalid",
      "true",
    );
  });

  test("página inexistente mostra o 404 do painel", async ({ page }) => {
    const response = await page.goto("/nao-existe");

    expect(response?.status()).toBe(404);
    await expect(
      page.getByRole("heading", { name: "Página não encontrada" }),
    ).toBeVisible();
  });

  for (const path of ["/entrar", "/esqueci-a-senha"]) {
    test(`${path} não tem violações sérias de acessibilidade`, async ({
      page,
    }) => {
      await page.goto(path);

      const results = await new AxeBuilder({ page }).analyze();
      const serious = results.violations.filter(
        (item) => item.impact === "serious" || item.impact === "critical",
      );

      expect(serious).toEqual([]);
    });
  }
});
