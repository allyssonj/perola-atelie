import { Care } from "@/components/sections/care";
import { ClosingCta } from "@/components/sections/closing-cta";
import { Contact } from "@/components/sections/contact";
import { Craft } from "@/components/sections/craft";
import { Faq } from "@/components/sections/faq";
import { Gift } from "@/components/sections/gift";
import { Hero } from "@/components/sections/hero";
import { HowToOrder } from "@/components/sections/how-to-order";
import { Marquee } from "@/components/sections/marquee";
import { Products } from "@/components/sections/products";
import { JsonLd } from "@/components/shared/json-ld";
import { siteConfig } from "@/config/site";
import { faqSection } from "@/content/landing";
import { getProducts } from "@/features/products/get-products";
import {
  buildFaqJsonLd,
  buildProductListJsonLd,
  buildStoreJsonLd,
  buildWebSiteJsonLd,
} from "@/lib/seo/structured-data";

export default async function HomePage() {
  const products = await getProducts();

  return (
    <>
      <JsonLd data={buildStoreJsonLd(siteConfig)} />
      <JsonLd data={buildWebSiteJsonLd(siteConfig)} />
      <JsonLd data={buildProductListJsonLd(siteConfig, products)} />
      <JsonLd data={buildFaqJsonLd(faqSection.items)} />

      <Hero />
      <Marquee />
      <Products products={products} />
      <Craft />
      <Gift />
      <HowToOrder />
      <Care />
      <Faq />
      <Contact />
      <ClosingCta />
    </>
  );
}
