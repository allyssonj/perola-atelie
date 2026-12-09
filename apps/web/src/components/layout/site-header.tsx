import { Logo } from "@/components/shared/logo";
import { WhatsAppLink } from "@/components/shared/whatsapp-link";
import { navigation } from "@/content/navigation";
import { CartButton } from "@/features/cart/cart-button";
import { MobileNav } from "./mobile-nav";

export function SiteHeader() {
  return (
    <header className="sticky top-0 z-50 border-b border-border bg-background/90 backdrop-blur-md">
      <div className="mx-auto flex h-18 max-w-6xl items-center justify-between gap-4 px-5 md:px-8">
        <Logo />

        <nav aria-label="Principal" className="hidden lg:block">
          <ul className="flex items-center gap-1">
            {navigation.map((item) => (
              <li key={item.href}>
                <a
                  href={item.href}
                  className="inline-flex h-11 items-center rounded-full px-4 font-medium outline-none transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
                >
                  {item.label}
                </a>
              </li>
            ))}
          </ul>
        </nav>

        <div className="flex items-center gap-1 sm:gap-2">
          <CartButton />
          <WhatsAppLink size="default" className="hidden md:inline-flex">
            Pedir pelo WhatsApp
          </WhatsAppLink>
          <MobileNav />
        </div>
      </div>
    </header>
  );
}
