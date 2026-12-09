import { expect, test } from "@playwright/test";

test.describe("SEO", () => {
  test("título, descrição, canonical e idioma", async ({ page, baseURL }) => {
    await page.goto("/");

    await expect(page).toHaveTitle(
      "Sousplat de crochê para xícara feito à mão | Pérola Ateliê",
    );
    await expect(page.locator("html")).toHaveAttribute("lang", "pt-BR");

    const description = await page
      .locator('meta[name="description"]')
      .getAttribute("content");
    expect(description).toContain("Sousplat de crochê de 15 cm para xícara");
    expect(description?.length).toBeGreaterThan(110);
    expect(description?.length).toBeLessThanOrEqual(200);

    await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
      "href",
      `${baseURL}`,
    );
    await expect(page.locator('meta[name="robots"]')).toHaveAttribute(
      "content",
      /index, follow/,
    );
  });

  test("Open Graph completo, com imagem que carrega", async ({
    page,
    request,
  }) => {
    await page.goto("/");

    await expect(page.locator('meta[property="og:type"]')).toHaveAttribute(
      "content",
      "website",
    );
    await expect(page.locator('meta[property="og:locale"]')).toHaveAttribute(
      "content",
      "pt_BR",
    );
    await expect(page.locator('meta[property="og:site_name"]')).toHaveAttribute(
      "content",
      "Pérola Ateliê",
    );
    await expect(page.locator('meta[name="twitter:card"]')).toHaveAttribute(
      "content",
      "summary_large_image",
    );

    const image = await page
      .locator('meta[property="og:image"]')
      .getAttribute("content");
    expect(image).toBeTruthy();

    const response = await request.get(image ?? "");
    expect(response.status()).toBe(200);
    expect(response.headers()["content-type"]).toContain("image/png");
  });

  test("dados estruturados: loja, site, produtos e FAQ", async ({ page }) => {
    await page.goto("/");

    const blocks = await page
      .locator('script[type="application/ld+json"]')
      .allTextContents();
    const data = blocks.map((block) => JSON.parse(block));
    const byType = Object.fromEntries(
      data.map((item) => [item["@type"], item]),
    );

    expect(Object.keys(byType).sort()).toEqual([
      "FAQPage",
      "ItemList",
      "Store",
      "WebSite",
    ]);
    expect(byType.Store.address).toMatchObject({
      addressLocality: "Altamira",
      addressRegion: "PA",
      addressCountry: "BR",
    });
    expect(byType.ItemList.itemListElement).toHaveLength(2);
    expect(byType.ItemList.itemListElement[0].item.name).toBe(
      "Kit sousplat + xícara",
    );
    // Sem preço cadastrado, não publicamos oferta.
    expect(byType.ItemList.itemListElement[0].item.offers).toBeUndefined();
    expect(byType.FAQPage.mainEntity.length).toBeGreaterThanOrEqual(6);
  });

  test("o FAQ do JSON-LD é o mesmo que aparece na página", async ({ page }) => {
    await page.goto("/");

    const blocks = await page
      .locator('script[type="application/ld+json"]')
      .allTextContents();
    const faq = blocks
      .map((block) => JSON.parse(block))
      .find((item) => item["@type"] === "FAQPage");
    const visible = await page.locator("#duvidas summary").allTextContents();

    expect(faq.mainEntity.map((item: { name: string }) => item.name)).toEqual(
      visible.map((text) => text.trim()),
    );
  });

  test("robots.txt libera o site e aponta o sitemap", async ({
    request,
    baseURL,
  }) => {
    const response = await request.get("/robots.txt");
    const body = await response.text();

    expect(response.status()).toBe(200);
    expect(body).toMatch(/User-Agent: \*/i);
    expect(body).toMatch(/Allow: \//);
    expect(body).toContain(`Sitemap: ${baseURL}/sitemap.xml`);
  });

  test("sitemap.xml lista as páginas públicas", async ({
    request,
    baseURL,
  }) => {
    const response = await request.get("/sitemap.xml");
    const body = await response.text();

    expect(response.status()).toBe(200);
    expect(body).toContain(`<loc>${baseURL}/</loc>`);
    expect(body).toContain(`<loc>${baseURL}/politica-de-privacidade</loc>`);
  });

  test("manifest e ícone respondem", async ({ request }) => {
    const manifest = await request.get("/manifest.webmanifest");
    expect(manifest.status()).toBe(200);
    expect(await manifest.json()).toMatchObject({
      name: "Pérola Ateliê",
      lang: "pt-BR",
    });

    const icon = await request.get("/icon.svg");
    expect(icon.status()).toBe(200);
  });

  test("a política de privacidade tem título e canonical próprios", async ({
    page,
    baseURL,
  }) => {
    await page.goto("/politica-de-privacidade");

    await expect(page).toHaveTitle("Política de privacidade | Pérola Ateliê");
    await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
      "href",
      `${baseURL}/politica-de-privacidade`,
    );
  });

  test("cabeçalhos de segurança estão ativos", async ({ request }) => {
    const headers = (await request.get("/")).headers();

    expect(headers["x-content-type-options"]).toBe("nosniff");
    expect(headers["x-frame-options"]).toBe("DENY");
    expect(headers["referrer-policy"]).toBe("strict-origin-when-cross-origin");
    expect(headers["x-powered-by"]).toBeUndefined();
  });
});
