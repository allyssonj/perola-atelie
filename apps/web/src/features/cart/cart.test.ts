import { describe, expect, it } from "vitest";
import type { Product } from "@/features/products/schema";
import {
  addLine,
  buildCartWhatsAppMessage,
  countItems,
  MAX_QUANTITY,
  parseStoredCart,
  removeLine,
  resolveCart,
  setLineQuantity,
} from "./cart";

function product(overrides: Partial<Product>): Product {
  return {
    id: "id",
    slug: "kit",
    name: "Kit sousplat + xícara",
    kind: "kit",
    summary: "Resumo",
    includes: [],
    priceCents: null,
    imageUrl: null,
    imageAlt: "",
    madeToOrder: false,
    available: true,
    ...overrides,
  };
}

describe("addLine", () => {
  it("cria a linha com quantidade 1", () => {
    expect(addLine([], "kit")).toEqual([{ slug: "kit", quantity: 1 }]);
  });

  it("soma quando o produto já está no carrinho, sem mexer nos outros", () => {
    const lines = [
      { slug: "kit", quantity: 1 },
      { slug: "avulso", quantity: 3 },
    ];

    expect(addLine(lines, "kit", 2)).toEqual([
      { slug: "kit", quantity: 3 },
      { slug: "avulso", quantity: 3 },
    ]);
  });

  it("não passa do limite por item", () => {
    expect(addLine([{ slug: "kit", quantity: MAX_QUANTITY }], "kit")).toEqual([
      { slug: "kit", quantity: MAX_QUANTITY },
    ]);
  });

  it("não altera o array original", () => {
    const lines = [{ slug: "kit", quantity: 1 }];
    addLine(lines, "kit");
    expect(lines).toEqual([{ slug: "kit", quantity: 1 }]);
  });
});

describe("setLineQuantity", () => {
  it("define a quantidade", () => {
    expect(setLineQuantity([{ slug: "kit", quantity: 1 }], "kit", 4)).toEqual([
      { slug: "kit", quantity: 4 },
    ]);
  });

  it.each([0, -1])("remove o item quando a quantidade é %i", (quantity) => {
    expect(
      setLineQuantity([{ slug: "kit", quantity: 1 }], "kit", quantity),
    ).toEqual([]);
  });

  it("respeita o limite máximo", () => {
    expect(setLineQuantity([{ slug: "kit", quantity: 1 }], "kit", 500)).toEqual(
      [{ slug: "kit", quantity: MAX_QUANTITY }],
    );
  });
});

describe("removeLine e countItems", () => {
  it("remove só o produto pedido", () => {
    expect(
      removeLine(
        [
          { slug: "kit", quantity: 1 },
          { slug: "avulso", quantity: 2 },
        ],
        "kit",
      ),
    ).toEqual([{ slug: "avulso", quantity: 2 }]);
  });

  it("conta unidades, não linhas", () => {
    expect(
      countItems([
        { slug: "kit", quantity: 2 },
        { slug: "avulso", quantity: 4 },
      ]),
    ).toBe(6);
  });
});

describe("parseStoredCart", () => {
  it("lê um carrinho válido", () => {
    expect(parseStoredCart('[{"slug":"kit","quantity":2}]')).toEqual([
      { slug: "kit", quantity: 2 },
    ]);
  });

  it.each([
    ["nulo", null],
    ["texto que não é JSON", "{{{"],
    ["formato errado", '{"slug":"kit"}'],
    ["quantidade inválida", '[{"slug":"kit","quantity":0}]'],
    ["quantidade acima do limite", '[{"slug":"kit","quantity":1000}]'],
  ])("devolve carrinho vazio para %s", (_case, raw) => {
    expect(parseStoredCart(raw)).toEqual([]);
  });
});

describe("resolveCart", () => {
  const kit = product({ slug: "kit", priceCents: 8990 });
  const avulso = product({
    slug: "avulso",
    name: "Sousplat avulso",
    kind: "avulso",
    priceCents: 2500,
  });

  it("calcula subtotais e total quando todos têm preço", () => {
    const cart = resolveCart(
      [
        { slug: "kit", quantity: 2 },
        { slug: "avulso", quantity: 4 },
      ],
      [kit, avulso],
    );

    expect(cart.count).toBe(6);
    expect(cart.items.map((item) => item.lineTotalCents)).toEqual([
      17980, 10000,
    ]);
    expect(cart.totalCents).toBe(27980);
  });

  it("deixa o total em aberto se algum item não tem preço", () => {
    const cart = resolveCart(
      [
        { slug: "kit", quantity: 1 },
        { slug: "avulso", quantity: 1 },
      ],
      [kit, product({ slug: "avulso", priceCents: null })],
    );

    expect(cart.totalCents).toBeNull();
  });

  it("ignora produtos que saíram do catálogo", () => {
    const cart = resolveCart(
      [
        { slug: "kit", quantity: 1 },
        { slug: "descontinuado", quantity: 3 },
      ],
      [kit],
    );

    expect(cart.items).toHaveLength(1);
    expect(cart.count).toBe(1);
  });

  it("carrinho vazio não tem total", () => {
    expect(resolveCart([], [kit])).toEqual({
      items: [],
      count: 0,
      totalCents: null,
    });
  });
});

describe("buildCartWhatsAppMessage", () => {
  it("lista os itens e pede valores quando não há preço", () => {
    const message = buildCartWhatsAppMessage(
      resolveCart(
        [
          { slug: "kit", quantity: 2 },
          { slug: "avulso", quantity: 4 },
        ],
        [
          product({ slug: "kit" }),
          product({ slug: "avulso", name: "Sousplat avulso" }),
        ],
      ),
    );

    expect(message).toContain("• 2x Kit sousplat + xícara");
    expect(message).toContain("• 4x Sousplat avulso");
    expect(message).toContain("Pode me passar os valores");
    expect(message).not.toContain("R$");
  });

  it("inclui subtotais e total quando os preços existem", () => {
    const message = buildCartWhatsAppMessage(
      resolveCart(
        [{ slug: "kit", quantity: 2 }],
        [product({ slug: "kit", priceCents: 8990 })],
      ),
    );

    expect(message).toContain("• 2x Kit sousplat + xícara (R$ 179,80)");
    expect(message).toContain("Total dos produtos: R$ 179,80");
  });
});
