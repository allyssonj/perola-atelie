import { randomUUID } from "node:crypto";
import { expect, type Page } from "@playwright/test";
import { expectAccessible } from "./helpers";

/**
 * "Pronto quando" das Fases 5 a 7 no navegador: cadastrar fornecedor, comprar,
 * vender, estornar e conferir a posição e o dashboard. `admin` já precisa estar
 * logado como super admin.
 */
export async function stockFlow(admin: Page) {
  const stamp = randomUUID().slice(0, 8);
  const supplier = `Linhas ${stamp}`;
  const product = `Sousplat ${stamp}`;
  const sku = `E2E-${stamp.toUpperCase()}`;
  const option = (balance: number) => `${product} (${sku}) · saldo ${balance}`;
  const save = () => admin.getByRole("button", { name: "Salvar" }).click();
  const movementHeading = admin.getByRole("heading", {
    level: 1,
    name: /^Movimentação nº \d+$/,
  });

  await admin.goto("/fornecedores/novo");
  await admin.getByLabel("Razão social ou nome").fill(supplier);
  await admin.getByLabel("CPF ou CNPJ").fill("111.111.111-11");
  await save();
  // Documento inválido volta no campo, sem perder o que foi digitado.
  await expect(admin.getByLabel("CPF ou CNPJ")).toHaveAttribute(
    "aria-invalid",
    "true",
  );
  await expectAccessible(admin);
  await admin.getByLabel("CPF ou CNPJ").fill("");
  await save();
  await expect(
    admin.getByRole("heading", { level: 1, name: supplier }),
  ).toBeVisible();
  await expectAccessible(admin);
  await admin.goto(`${new URL(admin.url()).pathname}/editar`);
  await admin.getByLabel("Cidade").fill("Altamira");
  await admin.getByLabel("UF").selectOption("PA");
  await save();
  await expect(admin.getByText("Altamira")).toBeVisible();
  await admin.goto(`/fornecedores?q=${stamp}`);
  await expect(
    admin.getByRole("link", { name: supplier, exact: true }),
  ).toBeVisible();
  await expectAccessible(admin);

  await admin.goto("/produtos/novo");
  await admin.getByLabel("Nome", { exact: true }).fill(product);
  await admin.getByLabel("Resumo").fill("Sousplat de crochê.");
  await admin.getByRole("checkbox", { name: "Controla estoque" }).check();
  await admin.getByLabel("SKU", { exact: true }).fill(sku);
  await admin.getByLabel("Estoque mínimo", { exact: true }).fill("3");
  await save();
  await expect(admin).toHaveURL(/\/produtos\/[0-9a-f-]+\/editar$/);

  // Compra de 4 unidades a R$ 10,00.
  await admin.goto("/estoque/movimentacoes/nova/entrada");
  await admin
    .getByLabel("Fornecedor", { exact: true })
    .selectOption({ label: supplier });
  await admin.getByLabel("Produto 1").selectOption({ label: option(0) });
  await admin.getByLabel("Quantidade 1").fill("4");
  await admin.getByLabel("Custo unitário 1 (R$)").fill("10,00");
  await expectAccessible(admin);
  // No celular, a opção longa do produto não pode alargar a página.
  const desktop = admin.viewportSize();
  await admin.setViewportSize({ width: 390, height: 844 });
  expect(
    await admin.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  if (desktop) await admin.setViewportSize(desktop);
  await save();
  await expect(movementHeading).toBeVisible();
  await expectAccessible(admin);

  // Vender mais do que há é recusado; vender 2 passa.
  await admin.goto("/estoque/movimentacoes/nova/saida");
  await admin.getByLabel("Produto 1").selectOption({ label: option(4) });
  await admin.getByLabel("Quantidade 1").fill("5");
  await save();
  await expect(admin.getByText(/Estoque insuficiente/)).toBeVisible();
  await admin.getByLabel("Quantidade 1").fill("2");
  await save();
  await expect(movementHeading).toBeVisible();
  const exitUrl = new URL(admin.url()).pathname;

  await admin.goto(`/estoque?q=${sku}`);
  const row = admin.getByRole("row", { name: new RegExp(sku) });
  await expect(row).toContainText("Abaixo do mínimo");
  await expect(row).toContainText(/R\$\s*20,00/);
  await expectAccessible(admin);

  // O cache do dashboard dura 30 s: espera o saldo novo aparecer.
  await expect
    .poll(
      async () => {
        await admin.goto("/?days=7");
        return admin.getByRole("link", { name: product, exact: true }).count();
      },
      { timeout: 45_000, message: `"${product}" no estoque baixo` },
    )
    .toBe(1);
  await expect(
    admin.getByRole("img", { name: /Gráfico de entradas e saídas/ }),
  ).toBeVisible();
  await expectAccessible(admin);

  await admin.goto(exitUrl);
  await admin.getByRole("button", { name: "Estornar" }).click();
  await admin
    .getByRole("alertdialog")
    .getByRole("button", { name: "Estornar" })
    .click();
  await expect(admin.getByText("Estornada", { exact: true })).toBeVisible();

  // O extrato guarda as três linhas e o saldo volta a 4.
  await admin.goto(`/estoque?q=${sku}`);
  await admin.getByRole("link", { name: product, exact: true }).click();
  await expect(
    admin.getByRole("heading", { level: 1, name: product }),
  ).toBeVisible();
  await expect(admin.getByRole("row")).toHaveCount(4);
  await expect(admin.getByRole("row").nth(1)).toContainText("(estorno)");
  await expectAccessible(admin);

  await admin.goto("/estoque/movimentacoes");
  await expect(
    admin.getByRole("table", { name: "Movimentações de estoque" }),
  ).toBeVisible();
  await expectAccessible(admin);
}
