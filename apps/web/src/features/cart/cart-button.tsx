"use client";

import { Button } from "@perola-atelie/ui/components/button";
import { cn } from "@perola-atelie/ui/lib/utils";
import { ShoppingBagIcon } from "lucide-react";
import { useCart } from "./cart-provider";

/** Ícone do carrinho no cabeçalho, com contador e animação a cada item novo. */
export function CartButton({ className }: { className?: string }) {
  const { cart, bump, setOpen } = useCart();
  const label =
    cart.count === 0
      ? "Abrir carrinho (vazio)"
      : `Abrir carrinho (${cart.count} ${cart.count === 1 ? "item" : "itens"})`;

  return (
    <Button
      type="button"
      variant="ghost"
      size="icon"
      className={cn("relative", className)}
      aria-label={label}
      aria-haspopup="dialog"
      onClick={() => setOpen(true)}
      data-cart-target=""
    >
      {/* A key reinicia a animação toda vez que um item entra. */}
      <span
        key={bump}
        className={cn(
          "relative inline-flex",
          bump > 0 && "animate-cart-wiggle",
        )}
      >
        <ShoppingBagIcon aria-hidden="true" className="size-6" />
        {cart.count > 0 ? (
          <span
            aria-hidden="true"
            className="absolute -top-2 -right-2.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-primary px-1 text-xs leading-none font-bold text-primary-foreground ring-2 ring-background"
          >
            {cart.count}
          </span>
        ) : null}
      </span>
    </Button>
  );
}
