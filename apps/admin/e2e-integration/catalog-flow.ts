import { randomUUID } from "node:crypto";
import { type Browser, expect, type Page } from "@playwright/test";
import { expectAccessible } from "./helpers";

const webUrl = process.env.E2E_WEB_URL;

// PNG liso de 64x64. Menor que isso, o `naturalWidth` da imagem responsiva do
// site arredonda para zero.
const PHOTO = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAEAAAABACAIAAAAlC+aJAAAAUElEQVR42u3PQQkAAAgEsOufwhCGMoYRfAuDFVim+rUICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICFwW/GPCDn6Q5cUAAAAASUVORK5CYII=",
  "base64",
);

/** Abre o site até a lista ter (ou deixar de ter) o produto: o aviso é assíncrono. */
async function expectOnSite(page: Page, name: string, visible: boolean) {
  await expect
    .poll(
      async () => {
        await page.goto(webUrl as string);
        return page.getByRole("heading", { name }).count();
      },
      { timeout: 30_000, message: `"${name}" no site: esperado ${visible}` },
    )
    .toBe(visible ? 1 : 0);
}

/**
 * "Pronto quando" da Fase 4: cadastrar e publicar um produto com preço no painel
 * faz ele aparecer com preço na landing, sem novo deploy. `admin` já precisa
 * estar logado como super admin.
 */
export async function catalogFlow(admin: Page, browser: Browser) {
  const stamp = randomUUID().slice(0, 8);
  const color = `Cor ${stamp}`;
  const product = `Kit ${stamp}`;
  const dialog = admin.getByRole("alertdialog");

  // Atributo que gera variação.
  await admin.goto("/atributos/novo");
  await admin.getByLabel("Nome", { exact: true }).fill(color);
  await admin.getByRole("checkbox", { name: "Gera variação" }).check();
  for (const [index, label] of ["Rosa", "Azul"].entries()) {
    await admin.getByRole("button", { name: "Adicionar opção" }).click();
    await admin
      .getByLabel(`Opção ${index + 1}`, { exact: true })
      .fill(`${label} ${stamp}`);
  }
  await expectAccessible(admin);
  await admin.getByRole("button", { name: "Salvar" }).click();
  await expect(
    admin.getByRole("heading", { level: 1, name: color }),
  ).toBeVisible();

  // Produto com grade de duas variações.
  await admin.goto("/produtos/novo");
  await admin.getByLabel("Nome", { exact: true }).fill(product);
  await admin.getByLabel("Situação", { exact: true }).selectOption("active");
  await admin.getByLabel("Resumo").fill("Sousplat de crochê com xícara.");
  await admin.getByLabel("Preço (R$)").fill("129,90");
  await admin.getByRole("checkbox", { name: `Rosa ${stamp}` }).check();
  await admin.getByRole("checkbox", { name: `Azul ${stamp}` }).check();
  await expectAccessible(admin);
  await admin.getByRole("button", { name: "Salvar" }).click();

  // Salvar leva à edição, onde as fotos são enviadas.
  await expect(admin).toHaveURL(/\/produtos\/[0-9a-f-]+\/editar$/);
  const editUrl = new URL(admin.url()).pathname;
  await admin.getByLabel("Nova foto", { exact: true }).setInputFiles({
    name: "kit.png",
    mimeType: "image/png",
    buffer: PHOTO,
  });
  await admin
    .getByLabel("Texto alternativo da nova foto")
    .fill(`Foto do ${product}`);
  await admin.getByRole("button", { name: "Enviar foto" }).click();
  await expect(
    admin.getByRole("img", { name: `Foto do ${product}` }),
  ).toBeVisible();
  await expectAccessible(admin);

  // Publica.
  await admin.goto(editUrl.replace(/\/editar$/, ""));
  await expect(
    admin.getByRole("cell", { name: `Rosa ${stamp}` }),
  ).toBeVisible();
  await admin.getByRole("button", { name: "Publicar no site" }).click();
  await dialog.getByRole("button", { name: "Publicar" }).click();
  await expect(
    admin.getByRole("button", { name: "Tirar do site" }),
  ).toBeVisible();
  await expectAccessible(admin);

  const context = await browser.newContext();
  const site = await context.newPage();
  if (webUrl) {
    await expectOnSite(site, product, true);
    const card = site
      .getByRole("article")
      .filter({ has: site.getByRole("heading", { name: product }) });
    await expect(card).toContainText(/R\$\s*129,90/);
    const photo = card.getByRole("img", { name: `Foto do ${product}` });
    await photo.scrollIntoViewIfNeeded();
    await expect
      .poll(() => photo.evaluate((el: HTMLImageElement) => el.naturalWidth))
      .toBeGreaterThan(0);
  }

  // Tira do site, exclui o produto e o atributo.
  await admin.getByRole("button", { name: "Tirar do site" }).click();
  await dialog.getByRole("button", { name: "Tirar do site" }).click();
  await expect(
    admin.getByRole("button", { name: "Publicar no site" }),
  ).toBeVisible();
  if (webUrl) await expectOnSite(site, product, false);
  await context.close();

  await admin.goto(`/produtos?q=${encodeURIComponent(product)}`);
  await expectAccessible(admin);
  await admin.getByRole("button", { name: `Ações de ${product}` }).click();
  await admin.getByRole("menuitem", { name: "Excluir" }).click();
  await dialog.getByRole("button", { name: "Excluir" }).click();
  await expect(admin.getByText("Nenhum produto encontrado.")).toBeVisible();

  await admin.goto(`/atributos?q=${encodeURIComponent(color)}`);
  await expectAccessible(admin);
  await admin.getByRole("button", { name: `Ações de ${color}` }).click();
  await admin.getByRole("menuitem", { name: "Excluir" }).click();
  await dialog.getByRole("button", { name: "Excluir" }).click();
  await expect(admin.getByRole("link", { name: color })).toHaveCount(0);
}
