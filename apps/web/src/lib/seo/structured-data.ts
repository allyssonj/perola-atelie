import type { Product } from "@/features/products/schema";

type SiteInfo = {
  name: string;
  description: string;
  url: string;
  locale: string;
  contact: { whatsapp: { number: string }; email: string };
  address: { city: string; state: string; country: string };
  social: ReadonlyArray<{ url: string }>;
};

type FaqItem = { question: string; answer: string };

function absolute(siteUrl: string, path = "/"): string {
  return new URL(path, siteUrl).toString();
}

/** A loja em si: aparece para buscas locais ("crochê em Altamira"). */
export function buildStoreJsonLd(site: SiteInfo) {
  return {
    "@context": "https://schema.org",
    "@type": "Store",
    "@id": absolute(site.url, "/#loja"),
    name: site.name,
    description: site.description,
    url: absolute(site.url),
    image: absolute(site.url, "/opengraph-image"),
    telephone: `+${site.contact.whatsapp.number}`,
    email: site.contact.email,
    address: {
      "@type": "PostalAddress",
      addressLocality: site.address.city,
      addressRegion: site.address.state,
      addressCountry: site.address.country,
    },
    areaServed: { "@type": "Country", name: "Brasil" },
    sameAs: site.social.map((profile) => profile.url),
  };
}

export function buildWebSiteJsonLd(site: SiteInfo) {
  return {
    "@context": "https://schema.org",
    "@type": "WebSite",
    "@id": absolute(site.url, "/#site"),
    name: site.name,
    url: absolute(site.url),
    inLanguage: site.locale,
  };
}

/** Lista de produtos. A oferta só entra quando o preço está cadastrado. */
export function buildProductListJsonLd(site: SiteInfo, products: Product[]) {
  return {
    "@context": "https://schema.org",
    "@type": "ItemList",
    name: `Produtos da ${site.name}`,
    itemListElement: products.map((product, index) => ({
      "@type": "ListItem",
      position: index + 1,
      item: {
        "@type": "Product",
        "@id": absolute(site.url, `/#produto-${product.slug}`),
        name: product.name,
        description: product.summary,
        category: "Sousplat de crochê",
        material: "Barbante de algodão",
        brand: { "@type": "Brand", name: site.name },
        ...(product.imageUrl ? { image: product.imageUrl } : {}),
        ...(product.priceCents === null
          ? {}
          : {
              offers: {
                "@type": "Offer",
                price: (product.priceCents / 100).toFixed(2),
                priceCurrency: "BRL",
                availability: product.madeToOrder
                  ? "https://schema.org/MadeToOrder"
                  : "https://schema.org/InStock",
                url: absolute(site.url, "/#produtos"),
                seller: { "@id": absolute(site.url, "/#loja") },
              },
            }),
      },
    })),
  };
}

export function buildFaqJsonLd(items: ReadonlyArray<FaqItem>) {
  return {
    "@context": "https://schema.org",
    "@type": "FAQPage",
    mainEntity: items.map((item) => ({
      "@type": "Question",
      name: item.question,
      acceptedAnswer: { "@type": "Answer", text: item.answer },
    })),
  };
}
