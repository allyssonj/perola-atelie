import { CrochetFlower } from "@/components/shared/ornaments";
import { Reveal } from "@/components/shared/reveal";
import { SectionHeading } from "@/components/shared/section-heading";
import { productsSection } from "@/content/landing";
import type { Product } from "@/features/products/schema";
import { ProductCard } from "./product-card";

export function Products({ products }: { products: Product[] }) {
  return (
    <section
      id="produtos"
      aria-labelledby="produtos-titulo"
      className="relative py-20 md:py-28"
    >
      <div className="mx-auto max-w-6xl px-5 md:px-8">
        <Reveal>
          <SectionHeading
            id="produtos-titulo"
            eyebrow={productsSection.eyebrow}
            title={productsSection.title}
            lead={productsSection.lead}
            align="center"
          />
        </Reveal>

        <ul className="mx-auto mt-14 grid max-w-4xl gap-8 md:grid-cols-2">
          {products.map((product, index) => (
            <Reveal
              as="li"
              key={product.id}
              from={index % 2 === 0 ? "left" : "right"}
              delay={index * 120}
            >
              <ProductCard product={product} />
            </Reveal>
          ))}
        </ul>

        <Reveal className="mt-12 flex justify-center">
          <p className="flex items-center gap-3 rounded-full border-2 border-dashed border-primary bg-card px-6 py-3 text-center font-medium">
            <CrochetFlower className="size-7 text-rose" />
            {productsSection.note}
          </p>
        </Reveal>
      </div>
    </section>
  );
}
