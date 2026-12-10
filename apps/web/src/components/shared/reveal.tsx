"use client";

import { cn } from "@perola-atelie/ui/lib/utils";
import { useEffect, useRef } from "react";

type RevealProps = {
  children: React.ReactNode;
  className?: string;
  /** De onde o bloco entra. */
  from?: "up" | "left" | "right" | "zoom";
  /** Atraso em ms, para entradas em sequência. */
  delay?: number;
  as?: "div" | "li" | "section";
};

/**
 * Faz o bloco aparecer quando entra na tela.
 * O HTML já sai visível do servidor: só escondemos (depois da hidratação) o que
 * está abaixo da dobra, então sem JavaScript nada some e o topo nunca pisca.
 */
export function Reveal({
  children,
  className,
  from = "up",
  delay = 0,
  as: Tag = "div",
}: RevealProps) {
  const ref = useRef<HTMLElement>(null);

  useEffect(() => {
    const element = ref.current;
    if (!element || typeof IntersectionObserver === "undefined") return;

    const alreadyVisible =
      element.getBoundingClientRect().top < window.innerHeight * 0.92;
    if (alreadyVisible) return;

    element.dataset.reveal = "hidden";

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          element.dataset.reveal = "shown";
          observer.disconnect();
        }
      },
      { rootMargin: "0px 0px -8% 0px", threshold: 0.12 },
    );

    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  return (
    <Tag
      // biome-ignore lint/suspicious/noExplicitAny: a ref serve para div, li e section.
      ref={ref as any}
      data-reveal-from={from}
      className={cn("reveal", className)}
      style={
        delay > 0
          ? ({ "--reveal-delay": `${delay}ms` } as React.CSSProperties)
          : undefined
      }
    >
      {children}
    </Tag>
  );
}
