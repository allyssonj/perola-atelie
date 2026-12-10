import { cn } from "@perola-atelie/ui/lib/utils";
import Image from "next/image";
import { Bow, Heart, Sparkle } from "@/components/shared/ornaments";
import { SousplatArt } from "@/components/shared/sousplat-art";
import { WhatsAppLink } from "@/components/shared/whatsapp-link";
import { AddToCartButton } from "@/features/cart/add-to-cart-button";
import { buildOrderMessage } from "@/features/products/order-message";
import type { Product } from "@/features/products/schema";
import { formatBRL } from "@/lib/format";

const tags: Record<Product["kind"], string> = {
  kit: "Pronto para presentear",
  avulso: "Só o crochê",
};

export function ProductCard({ product }: { product: Product }) {
  const isKit = product.kind === "kit";
  const headingId = `produto-${product.slug}`;

  return (
    <article
      aria-labelledby={headingId}
      className="group relative flex h-full flex-col overflow-hidden rounded-4xl border-2 border-border bg-card shadow-soft transition-transform duration-300 hover:-translate-y-1.5"
    >
      <div
        className={cn(
          "relative flex items-center justify-center px-8 pt-12 pb-8",
          isKit ? "bg-accent" : "bg-secondary",
        )}
      >
        <Sparkle className="absolute top-6 left-6 size-6 animate-twinkle text-gold" />
        <Sparkle className="absolute right-8 bottom-10 size-4 animate-twinkle text-gold [animation-delay:1.4s]" />
        {isKit ? (
          <Bow className="absolute top-4 right-5 w-16 rotate-12 text-primary" />
        ) : null}

        <div className="relative aspect-square w-full max-w-64 transition-transform duration-500 group-hover:rotate-6 group-hover:scale-105">
          {product.imageUrl ? (
            <Image
              src={product.imageUrl}
              alt={product.imageAlt || product.name}
              fill
              sizes="(min-width: 1024px) 256px, 60vw"
              className="rounded-full object-cover ring-4 ring-card"
            />
          ) : (
            <SousplatArt
              tone={isKit ? "rosa" : "perola"}
              withCup={isKit}
              className="drop-shadow-[0_18px_22px_rgb(122_20_68/0.25)]"
              title={
                isKit
                  ? "Ilustração do kit: sousplat de crochê rosa com xícara de louça branca"
                  : "Ilustração do sousplat de crochê avulso, em tom pérola com bico rosa"
              }
            />
          )}
        </div>
      </div>

      <div className="flex flex-1 flex-col gap-5 p-7 md:p-8">
        <p className="eyebrow self-start rounded-full bg-accent px-3 py-1.5 text-accent-foreground">
          {tags[product.kind]}
        </p>

        <div className="flex flex-col gap-2">
          <h3 id={headingId} className="text-3xl">
            {product.name}
          </h3>
          <p className="text-muted-foreground">{product.summary}</p>
        </div>

        {product.includes.length > 0 ? (
          <ul className="flex flex-col gap-2">
            {product.includes.map((item) => (
              <li key={item} className="flex items-start gap-2.5">
                <Heart className="mt-1.5 size-3.5 text-primary" />
                {item}
              </li>
            ))}
          </ul>
        ) : null}

        <div className="mt-auto flex flex-col gap-4 pt-2">
          <p className="flex flex-col">
            {product.priceCents === null ? (
              <>
                <span className="font-heading text-2xl">
                  Valor sob consulta
                </span>
                <span className="text-small text-muted-foreground">
                  A gente confirma no WhatsApp, junto com as cores.
                </span>
              </>
            ) : (
              <>
                <span className="sr-only">Preço: </span>
                <span className="font-heading text-4xl text-primary-deep">
                  {formatBRL(product.priceCents)}
                </span>
                <span className="text-small text-muted-foreground">
                  Frete calculado pelo CEP.
                </span>
              </>
            )}
          </p>

          <AddToCartButton product={product} className="w-full" />
          <WhatsAppLink
            variant="link"
            size="default"
            message={buildOrderMessage(product)}
            className="self-center"
          >
            Tirar dúvida sobre este produto
          </WhatsAppLink>
        </div>
      </div>
    </article>
  );
}
