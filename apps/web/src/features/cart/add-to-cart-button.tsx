"use client";

import { Button } from "@perola-atelie/ui/components/button";
import { cn } from "@perola-atelie/ui/lib/utils";
import { CheckIcon, ShoppingBagIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { CrochetFlower, Heart } from "@/components/shared/ornaments";
import type { Product } from "@/features/products/schema";
import { useCart } from "./cart-provider";
import {
  type BurstParticle,
  createBurst,
  flyToCart,
  prefersReducedMotion,
} from "./effects";

const ADDED_FEEDBACK_MS = 1800;
const BURST_MS = 950;

type AddToCartButtonProps = {
  product: Pick<Product, "slug" | "name">;
  className?: string;
  size?: "default" | "lg";
};

export function AddToCartButton({
  product,
  className,
  size = "lg",
}: AddToCartButtonProps) {
  const { add } = useCart();
  const buttonRef = useRef<HTMLButtonElement>(null);
  const [justAdded, setJustAdded] = useState(false);
  const [particles, setParticles] = useState<BurstParticle[]>([]);
  const timers = useRef<number[]>([]);

  useEffect(() => {
    const pending = timers.current;
    return () => {
      for (const timer of pending) window.clearTimeout(timer);
    };
  }, []);

  function handleClick() {
    add(product);
    setJustAdded(true);

    for (const timer of timers.current) window.clearTimeout(timer);
    timers.current = [
      window.setTimeout(() => setJustAdded(false), ADDED_FEEDBACK_MS),
    ];

    if (prefersReducedMotion()) return;

    setParticles(createBurst());
    timers.current.push(window.setTimeout(() => setParticles([]), BURST_MS));
    if (buttonRef.current) flyToCart(buttonRef.current);
  }

  return (
    <span className={cn("relative inline-flex", className)}>
      <Button
        ref={buttonRef}
        type="button"
        size={size}
        onClick={handleClick}
        data-added={justAdded || undefined}
        className="w-full data-added:animate-add-pop data-added:bg-primary-deep"
      >
        {justAdded ? (
          <>
            <CheckIcon aria-hidden="true" />
            Adicionado!
            <span className="sr-only">: {product.name}</span>
          </>
        ) : (
          <>
            <ShoppingBagIcon aria-hidden="true" />
            Adicionar ao carrinho
            <span className="sr-only">: {product.name}</span>
          </>
        )}
      </Button>

      <span
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-1/2 z-10"
      >
        {particles.map((particle) => (
          <span
            key={particle.id}
            className="burst-particle"
            style={
              {
                "--dx": `${particle.dx}px`,
                "--dy": `${particle.dy}px`,
                "--rotate": `${particle.rotate}deg`,
                "--scale": particle.scale,
                animationDelay: `${particle.delay}ms`,
              } as React.CSSProperties
            }
          >
            {particle.shape === "heart" ? (
              <Heart className="size-4 text-primary" />
            ) : particle.shape === "flower" ? (
              <CrochetFlower className="size-5 text-rose" />
            ) : (
              <span className="pearl block size-2.5" />
            )}
          </span>
        ))}
      </span>
    </span>
  );
}
