import { describe, expect, it, vi } from "vitest";
import { localCatalog } from "./catalog";
import { loadProducts, PRODUCTS_ENDPOINT } from "./load-products";
import type { Product } from "./schema";

const apiProduct = {
  id: "p1",
  slug: "kit-sousplat-xicara",
  name: "Kit sousplat + xícara",
  kind: "kit",
  summary: "Sousplat de crochê com xícara de louça.",
  includes: ["1 sousplat", "1 xícara"],
  priceCents: 8990,
  imageUrl: "https://cdn.exemplo.com.br/kit.jpg",
  imageAlt: "Kit sobre a mesa",
  madeToOrder: false,
  available: true,
};

const api = {
  baseUrl: "https://api.exemplo.com.br",
  internalToken: "0123456789abcdef0123456789abcdef",
};

function jsonResponse(body: unknown, ok = true, status = 200) {
  return { ok, status, json: async () => body };
}

describe("loadProducts", () => {
  it("sem API configurada devolve o catálogo local e não faz requisição", async () => {
    const fetcher = vi.fn();

    const products = await loadProducts({ fallback: localCatalog, fetcher });

    expect(products).toEqual(localCatalog);
    expect(fetcher).not.toHaveBeenCalled();
  });

  it("busca os produtos no endpoint da API e devolve o que ela mandar", async () => {
    const fetcher = vi
      .fn()
      .mockResolvedValue(jsonResponse({ data: [apiProduct] }));

    const products = await loadProducts({
      api,
      fallback: localCatalog,
      fetcher,
    });

    expect(fetcher).toHaveBeenCalledWith(
      `https://api.exemplo.com.br${PRODUCTS_ENDPOINT}`,
      expect.objectContaining({
        headers: {
          Accept: "application/json",
          "X-Internal-Token": api.internalToken,
        },
      }),
    );
    expect(products).toEqual([apiProduct]);
  });

  it("aplica os valores padrão do contrato quando a API omite campos opcionais", async () => {
    const {
      priceCents,
      imageUrl,
      imageAlt,
      includes,
      madeToOrder,
      available,
      ...minimal
    } = apiProduct;
    const fetcher = vi
      .fn()
      .mockResolvedValue(jsonResponse({ data: [minimal] }));

    const [product] = await loadProducts({
      api,
      fallback: [],
      fetcher,
    });

    expect(product).toMatchObject({
      priceCents: null,
      imageUrl: null,
      imageAlt: "",
      includes: [],
      madeToOrder: true,
      available: true,
    });
  });

  it("esconde produtos indisponíveis", async () => {
    const fetcher = vi.fn().mockResolvedValue(
      jsonResponse({
        data: [
          apiProduct,
          { ...apiProduct, id: "p2", slug: "outro", available: false },
        ],
      }),
    );

    const products = await loadProducts({
      api,
      fallback: [],
      fetcher,
    });

    expect(products.map((product) => product.slug)).toEqual([
      "kit-sousplat-xicara",
    ]);
  });

  it.each([
    [
      "a API responde com erro",
      () => Promise.resolve(jsonResponse({}, false, 500)),
    ],
    ["a rede falha", () => Promise.reject(new Error("ECONNREFUSED"))],
    [
      "o JSON foge do contrato",
      () => Promise.resolve(jsonResponse({ data: [{ id: 1 }] })),
    ],
    [
      "o preço vem negativo",
      () =>
        Promise.resolve(
          jsonResponse({ data: [{ ...apiProduct, priceCents: -5 }] }),
        ),
    ],
  ])("cai para o catálogo local quando %s", async (_case, respond) => {
    const onError = vi.fn();

    const products = await loadProducts({
      api,
      fallback: localCatalog,
      fetcher: vi.fn().mockImplementation(respond),
      onError,
    });

    expect(products).toEqual(localCatalog);
    expect(onError).toHaveBeenCalledOnce();
  });

  it("cai para o catálogo local quando a API devolve lista vazia", async () => {
    const products = await loadProducts({
      api,
      fallback: localCatalog,
      fetcher: vi.fn().mockResolvedValue(jsonResponse({ data: [] })),
    });

    expect(products).toEqual(localCatalog);
  });
});

describe("localCatalog", () => {
  it("tem o kit e o avulso, sem preço inventado", () => {
    const kinds = localCatalog.map((product: Product) => product.kind);

    expect(kinds).toEqual(["kit", "avulso"]);
    expect(localCatalog.every((product) => product.priceCents === null)).toBe(
      true,
    );
  });

  it("tem slugs únicos", () => {
    const slugs = localCatalog.map((product) => product.slug);
    expect(new Set(slugs).size).toBe(slugs.length);
  });
});
