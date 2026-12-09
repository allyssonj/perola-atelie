"use client";

import { useEffect } from "react";

/**
 * Publica a posição da rolagem em variáveis CSS no <html>:
 * `--scroll-y` (px) e `--scroll-progress` (0 a 1).
 * A barra de progresso, a paralaxe e o giro do sousplat são só CSS em cima disso.
 */
export function ScrollEffects() {
  useEffect(() => {
    const root = document.documentElement;
    let frame = 0;

    function update() {
      frame = 0;
      const scrollable = root.scrollHeight - window.innerHeight;
      const progress = scrollable > 0 ? window.scrollY / scrollable : 0;

      root.style.setProperty("--scroll-y", window.scrollY.toFixed(0));
      root.style.setProperty(
        "--scroll-progress",
        Math.min(1, Math.max(0, progress)).toFixed(4),
      );
    }

    function schedule() {
      if (frame === 0) frame = window.requestAnimationFrame(update);
    }

    update();
    window.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("resize", schedule);

    return () => {
      window.removeEventListener("scroll", schedule);
      window.removeEventListener("resize", schedule);
      if (frame !== 0) window.cancelAnimationFrame(frame);
    };
  }, []);

  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-x-0 top-0 z-60 h-1"
    >
      <div className="scroll-thread h-full w-full rounded-r-full" />
    </div>
  );
}
