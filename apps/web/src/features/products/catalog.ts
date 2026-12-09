import type { Product } from "./schema";

/**
 * Catálogo local: é o que a landing page mostra enquanto a API em Go não
 * existe (ou quando ela falha). Sem preço de propósito — os valores serão
 * cadastrados na área administrativa.
 */
export const localCatalog: Product[] = [
  {
    id: "local-kit-sousplat-xicara",
    slug: "kit-sousplat-xicara",
    name: "Kit sousplat + xícara",
    kind: "kit",
    summary:
      "O sousplat de crochê já com a xícara de louça. É só passar o café — ou entregar o presente.",
    includes: [
      "Sousplat de crochê de 15 cm",
      "Xícara de louça",
      "Embalagem para presente, se você quiser",
    ],
    priceCents: null,
    imageUrl: null,
    imageAlt: "",
    madeToOrder: false,
    available: true,
  },
  {
    id: "local-sousplat-avulso",
    slug: "sousplat-avulso",
    name: "Sousplat avulso",
    kind: "avulso",
    summary:
      "Só a peça de crochê, para vestir as xícaras que você já tem em casa.",
    includes: [
      "Sousplat de crochê de 15 cm",
      "Barbante de algodão",
      "Uma peça ou jogos de 4 e 6",
    ],
    priceCents: null,
    imageUrl: null,
    imageAlt: "",
    madeToOrder: false,
    available: true,
  },
];
