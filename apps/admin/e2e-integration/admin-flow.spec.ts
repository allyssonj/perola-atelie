import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";
import { catalogFlow } from "./catalog-flow";
import {
  linkFrom,
  randomPassword,
  switchVisitorIp,
  TotpClock,
  waitForMail,
} from "./helpers";
import { permissionsFlow } from "./permissions-flow";
import { stockFlow } from "./stock-flow";

/**
 * "Pronto quando" da Fase 2: o super admin do seed define a senha, ativa o 2FA,
 * sai, entra com 2FA e recupera a senha por e-mail. Um fluxo só, em ordem.
 *
 * Precisa do super admin já semeado como convite pendente (`api seed`) e do
 * convite no Mailpit: E2E_ADMIN_EMAIL e E2E_ADMIN_NAME.
 */
const email = process.env.E2E_ADMIN_EMAIL;
const name = process.env.E2E_ADMIN_NAME ?? "Super Admin";
const firstName = name.split(" ")[0];

test.skip(!email, "defina E2E_ADMIN_EMAIL (o scripts/e2e-api.sh faz o seed)");

async function signIn(page: Page, password: string) {
  await page.goto("/entrar");
  await page.getByLabel("E-mail").fill(email as string);
  await page.getByLabel("Senha", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Entrar" }).click();
}

async function signOut(page: Page) {
  await page.getByRole("button", { name: "Sair" }).click();
  await expect(page).toHaveURL(/\/entrar$/);
}

async function submitTwoFactor(page: Page, code: string) {
  await page.getByLabel("Código", { exact: true }).fill(code);
  await page.getByRole("button", { name: "Verificar e entrar" }).click();
}

test.describe
  .serial("acesso do super admin", () => {
    const seenMails = new Set<string>();
    let password = randomPassword();
    let clock: TotpClock;
    let recoveryCodes: string[] = [];

    test("aceita o convite do e-mail e define a senha", async ({ page }) => {
      const mail = await waitForMail(
        email as string,
        "Convite para o painel da Pérola Ateliê",
        seenMails,
      );

      await page.goto(linkFrom(mail.Text, "/convite"));
      await page.getByLabel("Nova senha", { exact: true }).fill(password);
      await page.getByLabel("Repita a nova senha").fill(password);
      await page.getByRole("button", { name: "Definir senha" }).click();

      await expect(page.getByRole("status")).toContainText(
        "Senha definida. Sua conta está ativa.",
      );
      await page.getByRole("link", { name: "Ir para a entrada" }).click();
      await expect(page).toHaveURL(/\/entrar$/);
    });

    test("o convite só vale uma vez", async ({ page }) => {
      // O link já foi usado: abrir de novo e tentar outra senha é recusado.
      const mailResponse = await fetch(
        `${process.env.E2E_MAILPIT_URL ?? "http://127.0.0.1:8025"}/api/v1/search?query=${encodeURIComponent(`to:${email}`)}`,
      );
      const { messages } = (await mailResponse.json()) as {
        messages: { ID: string; Subject: string }[];
      };
      const invite = messages.find((m) => m.Subject.includes("Convite"));
      const detail = await fetch(
        `${process.env.E2E_MAILPIT_URL ?? "http://127.0.0.1:8025"}/api/v1/message/${invite?.ID}`,
      );
      const { Text } = (await detail.json()) as { Text: string };

      await page.goto(linkFrom(Text, "/convite"));
      const other = randomPassword();
      await page.getByLabel("Nova senha", { exact: true }).fill(other);
      await page.getByLabel("Repita a nova senha").fill(other);
      await page.getByRole("button", { name: "Definir senha" }).click();

      await expect(
        page.getByRole("alert").filter({ hasText: "inválido ou já expirou" }),
      ).toBeVisible();
    });

    test("super admin sem 2FA entra com sessão restrita e só vê a configuração", async ({
      page,
    }) => {
      await switchVisitorIp(page);
      await signIn(page, password);

      await expect(page).toHaveURL(/\/conta\/2fa$/);
      await expect(page.getByText(/2FA é obrigatório/i)).toBeVisible();

      for (const path of ["/", "/conta"]) {
        await page.goto(path);
        await expect(page).toHaveURL(/\/conta\/2fa$/);
      }
      await expect(page.getByRole("link", { name: "Dashboard" })).toHaveCount(
        0,
      );
    });

    test("configura o 2FA e recebe 10 códigos de recuperação", async ({
      page,
    }) => {
      await switchVisitorIp(page);
      await signIn(page, password);
      await expect(page).toHaveURL(/\/conta\/2fa$/);

      await page
        .getByRole("button", {
          name: "Configurar autenticação em dois fatores",
        })
        .click();
      await expect(page.getByAltText(/QR Code/)).toBeVisible();

      const secret =
        (await page.getByTestId("totp-secret").textContent()) ?? "";
      expect(secret.length).toBeGreaterThanOrEqual(16);
      clock = new TotpClock(secret);

      await page
        .getByLabel("Código do aplicativo")
        .fill(await clock.next(page));
      await page.getByRole("button", { name: "Confirmar e ativar" }).click();

      await expect(page.getByText(/guarde agora/i)).toBeVisible();
      const items = page
        .getByRole("list", { name: "Códigos de recuperação" })
        .getByRole("listitem");
      recoveryCodes = (await items.allTextContents()).map((code) =>
        code.trim(),
      );
      expect(recoveryCodes).toHaveLength(10);
      expect(new Set(recoveryCodes).size).toBe(10);

      // Sessão liberada: o painel abre e o menu volta ao normal.
      await page.getByRole("link", { name: "Ir para o painel" }).click();
      await expect(
        page.getByRole("heading", { name: `Olá, ${firstName}!` }),
      ).toBeVisible();
      await expect(
        page.getByRole("link", { name: "Minha conta" }).first(),
      ).toBeVisible();

      await signOut(page);
    });

    test("entra com senha e código do aplicativo", async ({ page }) => {
      await switchVisitorIp(page);
      await signIn(page, password);

      await expect(page).toHaveURL(/\/entrar\/verificacao$/);

      // Código errado não entra.
      await submitTwoFactor(page, "000000");
      await expect(
        page
          .getByRole("alert")
          .filter({ hasText: "Código inválido ou expirado." }),
      ).toBeVisible();

      await submitTwoFactor(page, await clock.next(page));
      await expect(
        page.getByRole("heading", { name: `Olá, ${firstName}!` }),
      ).toBeVisible();

      await signOut(page);
    });

    test("recupera a senha pelo e-mail (o 2FA continua exigido)", async ({
      page,
    }) => {
      await switchVisitorIp(page);
      await page.goto("/esqueci-a-senha");
      await page.getByLabel("E-mail").fill(email as string);
      await page.getByRole("button", { name: "Enviar link" }).click();
      await expect(page.getByRole("status")).toContainText(
        "Se existir uma conta",
      );

      const mail = await waitForMail(
        email as string,
        "Redefinição de senha — Pérola Ateliê",
        seenMails,
      );
      const oldPassword = password;
      password = randomPassword();

      await page.goto(linkFrom(mail.Text, "/redefinir-senha"));
      await page.getByLabel("Nova senha", { exact: true }).fill(password);
      await page.getByLabel("Repita a nova senha").fill(password);
      await page.getByRole("button", { name: "Redefinir senha" }).click();
      await expect(page.getByRole("status")).toContainText("Senha redefinida.");

      // A senha antiga deixou de valer...
      await switchVisitorIp(page);
      await signIn(page, oldPassword);
      await expect(
        page
          .getByRole("alert")
          .filter({ hasText: "E-mail ou senha incorretos" }),
      ).toBeVisible();

      // ...a nova vale, e ainda pede o código do 2FA.
      await signIn(page, password);
      await expect(page).toHaveURL(/\/entrar\/verificacao$/);
      await submitTwoFactor(page, await clock.next(page));
      await expect(
        page.getByRole("heading", { name: `Olá, ${firstName}!` }),
      ).toBeVisible();

      await signOut(page);
    });

    // A API limita as tentativas de login por e-mail: a área logada é verificada
    // na mesma entrada deste teste, sem abrir outra sessão.
    test("código de recuperação entra uma vez; Minha conta, 2FA obrigatório, permissões, catálogo e acessibilidade", async ({
      page,
      browser,
    }) => {
      test.slow();
      await switchVisitorIp(page);
      await signIn(page, password);
      await expect(page).toHaveURL(/\/entrar\/verificacao$/);
      await submitTwoFactor(page, recoveryCodes[0]);
      await expect(
        page.getByRole("heading", { name: `Olá, ${firstName}!` }),
      ).toBeVisible();
      await signOut(page);

      await signIn(page, password);
      await expect(page).toHaveURL(/\/entrar\/verificacao$/);
      await submitTwoFactor(page, recoveryCodes[0]);
      await expect(
        page
          .getByRole("alert")
          .filter({ hasText: "Código inválido ou expirado." }),
      ).toBeVisible();

      // Fecha o ciclo com o aplicativo.
      await submitTwoFactor(page, await clock.next(page));
      await expect(
        page.getByRole("heading", { name: `Olá, ${firstName}!` }),
      ).toBeVisible();

      await test.step("senha atual errada é recusada e a sessão aparece na lista", async () => {
        await page.goto("/conta");
        await expect(
          page.getByRole("heading", { name: "Minha conta" }),
        ).toBeVisible();
        await expect(page.getByText("Esta sessão")).toBeVisible();

        const next = randomPassword();
        await page
          .getByLabel("Senha atual")
          .fill("senha-que-nao-e-a-minha-123");
        await page.getByLabel("Nova senha", { exact: true }).fill(next);
        await page.getByLabel("Repita a nova senha").fill(next);
        await page.getByRole("button", { name: "Trocar senha" }).click();

        await expect(page.getByText(/incorret/i)).toBeVisible();
        // E continua logada.
        await page.goto("/conta");
        await expect(
          page.getByRole("heading", { name: "Minha conta" }),
        ).toBeVisible();
      });

      await test.step("2FA obrigatório: não oferece desligar", async () => {
        await page.goto("/conta/2fa");
        await expect(
          page.getByText(/obrigatório para o seu acesso/i),
        ).toBeVisible();
        await expect(
          page.getByRole("button", { name: "Desligar 2FA" }),
        ).toHaveCount(0);
        await expect(
          page.getByRole("button", { name: "Gerar novos códigos" }),
        ).toBeVisible();
      });

      await test.step("permissões: role, pessoa convidada e 403", async () => {
        await permissionsFlow(page, browser);
      });

      await test.step("catálogo: cadastrar, publicar e ver no site", async () => {
        await catalogFlow(page, browser);
      });

      await test.step("fornecedor, estoque e dashboard", async () => {
        await stockFlow(page);
      });

      await test.step("sem violações sérias de acessibilidade", async () => {
        const serious = async () => {
          const results = await new AxeBuilder({ page }).analyze();
          return results.violations.filter(
            (item) => item.impact === "serious" || item.impact === "critical",
          );
        };

        await page.goto("/conta");
        expect(await serious()).toEqual([]);

        await page.goto("/conta/2fa");
        expect(await serious()).toEqual([]);

        await signOut(page);
        expect(await serious()).toEqual([]);
      });
    });
  });
