import { describe, expect, it } from "vitest";
import type { Product } from "@/features/products/schema";
import {
  buildFaqJsonLd,
  buildProductListJsonLd,
  buildStoreJsonLd,
  buildWebSiteJsonLd,
} from "./structured-data";

const site = {
  name: "Pérola Ateliê",
  description: "Sousplat de crochê.",
  url: "https://www.exemplo.com.br",
  locale: "pt-BR",
  contact: {
    whatsapp: { number: "5593991234567" },
    email: "contato@exemplo.com.br",
  },
  address: { city: "Altamira", state: "PA", country: "BR" },
  social: [{ url: "https://www.instagram.com/exemplo" }],
};

const kit: Product = {
  id: "1",
  slug: "kit-sousplat-xicara",
  name: "Kit sousplat + xícara",
  kind: "kit",
  summary: "Sousplat com xícara.",
  includes: [],
  priceCents: null,
  imageUrl: null,
  imageAlt: "",
  madeToOrder: false,
  available: true,
};

describe("buildStoreJsonLd", () => {
  it("descreve a loja com endereço, telefone e redes", () => {
    expect(buildStoreJsonLd(site)).toMatchObject({
      "@type": "Store",
      "@id": "https://www.exemplo.com.br/#loja",
      url: "https://www.exemplo.com.br/",
      telephone: "+5593991234567",
      address: {
        addressLocality: "Altamira",
        addressRegion: "PA",
        addressCountry: "BR",
      },
      sameAs: ["https://www.instagram.com/exemplo"],
    });
  });
});

describe("buildWebSiteJsonLd", () => {
  it("informa o idioma do site", () => {
    expect(buildWebSiteJsonLd(site)).toMatchObject({
      "@type": "WebSite",
      inLanguage: "pt-BR",
    });
  });
});

describe("buildProductListJsonLd", () => {
  it("não publica oferta enquanto o produto não tem preço", () => {
    const list = buildProductListJsonLd(site, [kit]);

    expect(list.itemListElement[0]).toMatchObject({
      position: 1,
      item: { name: kit.name },
    });
    expect(list.itemListElement[0].item).not.toHaveProperty("offers");
    expect(list.itemListElement[0].item).not.toHaveProperty("image");
  });

  it("publica preço em reais, disponibilidade e imagem quando existem", () => {
    const list = buildProductListJsonLd(site, [
      {
        ...kit,
        priceCents: 8990,
        imageUrl: "https://cdn.exemplo.com.br/kit.jpg",
      },
      { ...kit, slug: "avulso", priceCents: 2500, madeToOrder: true },
    ]);

    expect(list.itemListElement[0].item).toMatchObject({
      image: "https://cdn.exemplo.com.br/kit.jpg",
      offers: {
        price: "89.90",
        priceCurrency: "BRL",
        availability: "https://schema.org/InStock",
      },
    });
    expect(list.itemListElement[1].item).toMatchObject({
      offers: {
        price: "25.00",
        availability: "https://schema.org/MadeToOrder",
      },
    });
  });
});

describe("buildFaqJsonLd", () => {
  it("transforma perguntas e respostas em FAQPage", () => {
    expect(
      buildFaqJsonLd([{ question: "Qual o tamanho?", answer: "15 cm." }]),
    ).toEqual({
      "@context": "https://schema.org",
      "@type": "FAQPage",
      mainEntity: [
        {
          "@type": "Question",
          name: "Qual o tamanho?",
          acceptedAnswer: { "@type": "Answer", text: "15 cm." },
        },
      ],
    });
  });
});
