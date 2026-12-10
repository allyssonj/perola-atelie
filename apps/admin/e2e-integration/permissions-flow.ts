import { randomUUID } from "node:crypto";
import { type Browser, expect, type Page } from "@playwright/test";
import {
  expectAccessible,
  linkFrom,
  randomPassword,
  randomVisitorIp,
  waitForMail,
} from "./helpers";

const apiUrl = process.env.E2E_API_URL ?? "http://127.0.0.1:8080";
const apiToken = process.env.E2E_API_TOKEN ?? process.env.INTERNAL_TOKEN ?? "";

/** Uma mensagem pelo formulário público, direto na API. */
async function sendMessage(name: string) {
  const response = await fetch(`${apiUrl}/v1/contact-messages`, {
    method: "POST",
    headers: {
      "content-type": "application/json",
      "x-internal-token": apiToken,
      "x-forwarded-for": randomVisitorIp(),
    },
    body: JSON.stringify({
      name,
      phone: "93999990000",
      interest: "avulso",
      message: "Quero um terço na cor cru, por favor.",
      consent: true,
      consentTextVersion: "2026-12-10",
    }),
  });
  expect(response.status).toBe(201);
}

/**
 * "Pronto quando" da Fase 3: o super admin cria uma role e uma pessoa; quem não
 * tem a permission não vê o botão, não abre a página e leva 403 da API.
 * `admin` já precisa estar logado como super admin.
 */
export async function permissionsFlow(admin: Page, browser: Browser) {
  const stamp = randomUUID().slice(0, 8);
  const roleName = `Atendimento ${stamp}`;
  const person = { name: `Ana ${stamp}`, email: `ana-${stamp}@exemplo.test` };
  const customer = `Cliente ${stamp}`;
  await sendMessage(customer);

  // Role só com listar e ver mensagens.
  await admin.goto("/roles/novo");
  await admin.getByLabel("Nome").fill(roleName);
  await admin.getByRole("checkbox", { name: "Listar mensagens" }).check();
  await admin.getByRole("checkbox", { name: "Ver mensagem" }).check();
  await expectAccessible(admin);
  await admin.getByRole("button", { name: "Salvar" }).click();
  await expect(
    admin.getByRole("heading", { level: 1, name: roleName }),
  ).toBeVisible();

  // Pessoa com essa role.
  await admin.goto("/usuarios/novo");
  await admin.getByRole("button", { name: "Salvar" }).click();
  await expect(admin.getByText("Escolha ao menos uma role.")).toBeVisible();
  await admin.getByLabel("Nome").fill(person.name);
  await admin.getByLabel("E-mail").fill(person.email);
  await admin.getByRole("checkbox", { name: roleName }).check();
  await admin.getByRole("button", { name: "Salvar" }).click();
  await expect(
    admin.getByRole("heading", { level: 1, name: person.name }),
  ).toBeVisible();

  // A pessoa aceita o convite e entra.
  const context = await browser.newContext({
    extraHTTPHeaders: { "x-forwarded-for": randomVisitorIp() },
  });
  const page = await context.newPage();
  const mail = await waitForMail(
    person.email,
    "Convite para o painel da Pérola Ateliê",
    new Set(),
  );
  const password = randomPassword();
  await page.goto(linkFrom(mail.Text, "/convite"));
  await page.getByLabel("Nova senha", { exact: true }).fill(password);
  await page.getByLabel("Repita a nova senha").fill(password);
  await page.getByRole("button", { name: "Definir senha" }).click();
  await page.getByRole("link", { name: "Ir para a entrada" }).click();
  await page.getByLabel("E-mail").fill(person.email);
  await page.getByLabel("Senha", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Entrar" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText("Ana");

  // Menu só com o que a role permite.
  const menu = page.getByRole("navigation").first();
  await expect(menu.getByRole("link", { name: "Mensagens" })).toBeVisible();
  for (const name of ["Usuários", "Roles", "Permissões", "Auditoria"]) {
    await expect(page.getByRole("link", { name })).toHaveCount(0);
  }

  // Sem o botão de excluir, na lista e nos detalhes.
  await menu.getByRole("link", { name: "Mensagens" }).click();
  await page.getByRole("searchbox").fill(customer);
  await expect(page).toHaveURL(/[?&]q=/);
  await expect(
    page.getByRole("cell", { name: customer, exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: `Ações de ${customer}` }),
  ).toHaveCount(0);
  await page.getByRole("link", { name: `Ver detalhes de ${customer}` }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: customer }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Excluir" })).toHaveCount(0);
  const messageId = new URL(page.url()).pathname.split("/").pop() as string;

  // Nem pela URL...
  for (const path of ["/usuarios", "/roles/novo", "/auditoria"]) {
    await page.goto(path);
    await expect(
      page.getByRole("heading", { name: "Sem permissão" }),
    ).toBeVisible();
  }

  // ...nem pela API.
  const cookie = (await context.cookies()).find((item) =>
    item.name.endsWith("pa_session"),
  );
  const forbidden = await fetch(
    `${apiUrl}/v1/admin/contact-messages/${messageId}`,
    {
      method: "DELETE",
      headers: {
        "x-internal-token": apiToken,
        authorization: `Bearer ${cookie?.value}`,
      },
    },
  );
  expect(forbidden.status).toBe(403);
  await context.close();

  // O super admin trata e exclui pela lista, com confirmação.
  await admin.goto(`/mensagens?q=${encodeURIComponent(customer)}`);
  await expectAccessible(admin);
  const actions = admin.getByRole("button", { name: `Ações de ${customer}` });
  await actions.click();
  await admin.getByRole("menuitem", { name: "Marcar como respondida" }).click();
  await expect(
    admin.getByRole("cell", { name: "Respondida", exact: true }),
  ).toBeVisible();
  await actions.click();
  await admin.getByRole("menuitem", { name: "Excluir" }).click();
  await expect(admin.getByRole("alertdialog")).toBeVisible();
  await expectAccessible(admin);
  await admin
    .getByRole("alertdialog")
    .getByRole("button", { name: "Excluir" })
    .click();
  await expect(admin.getByText("Nenhuma mensagem")).toBeVisible();

  // Role em uso não sai; depois de excluir a pessoa, sai.
  await admin.goto(`/roles?q=${encodeURIComponent(roleName)}`);
  await admin
    .getByRole("link", { name: `Ver detalhes de ${roleName}` })
    .click();
  await admin.getByRole("button", { name: "Excluir" }).click();
  const dialog = admin.getByRole("alertdialog");
  await dialog.getByRole("button", { name: "Excluir" }).click();
  await expect(dialog.getByRole("alert")).toBeVisible();
  await dialog.getByRole("button", { name: "Cancelar" }).click();

  await admin.goto(`/usuarios?q=${encodeURIComponent(person.email)}`);
  await expectAccessible(admin);
  await admin
    .getByRole("link", { name: `Ver detalhes de ${person.name}` })
    .click();
  await admin.getByRole("button", { name: "Excluir" }).click();
  await dialog.getByRole("button", { name: "Excluir" }).click();
  await expect(admin).toHaveURL(/\/usuarios$/);

  await admin.goto(`/roles?q=${encodeURIComponent(roleName)}`);
  await admin
    .getByRole("link", { name: `Ver detalhes de ${roleName}` })
    .click();
  await admin.getByRole("button", { name: "Excluir" }).click();
  await dialog.getByRole("button", { name: "Excluir" }).click();
  await expect(admin).toHaveURL(/\/roles$/);

  for (const path of ["/permissoes", "/auditoria"]) {
    await admin.goto(path);
    await admin
      .getByRole("link", { name: /^Ver detalhes de/ })
      .first()
      .click();
    await expect(admin.getByRole("heading", { level: 1 })).toBeVisible();
    await expectAccessible(admin);
  }
}
