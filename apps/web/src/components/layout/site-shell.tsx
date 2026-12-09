import { ScrollEffects } from "@/components/shared/scroll-effects";
import { CartProvider } from "@/features/cart/cart-provider";
import { CartSheet } from "@/features/cart/cart-sheet";
import { getProducts } from "@/features/products/get-products";
import { getCurrentYear } from "@/lib/current-year";
import { SiteFooter } from "./site-footer";
import { SiteHeader } from "./site-header";
import { SkipLink } from "./skip-link";
import { WhatsAppFloat } from "./whatsapp-float";

/** Moldura de todas as páginas: cabeçalho, carrinho, rodapé e WhatsApp flutuante. */
export async function SiteShell({ children }: { children: React.ReactNode }) {
  const [products, year] = await Promise.all([getProducts(), getCurrentYear()]);

  return (
    <CartProvider products={products}>
      <SkipLink />
      <ScrollEffects />
      <SiteHeader />
      <main id="conteudo" tabIndex={-1} className="flex-1 outline-none">
        {children}
      </main>
      <SiteFooter year={year} />
      <WhatsAppFloat />
      <CartSheet />
    </CartProvider>
  );
}
