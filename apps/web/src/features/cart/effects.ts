/**
 * Efeitos visuais do "adicionar ao carrinho". Tudo aqui é enfeite: o item já
 * entrou no carrinho antes de qualquer animação começar.
 */

export type BurstParticle = {
  id: string;
  shape: "heart" | "pearl" | "flower";
  /** Deslocamento final em px. */
  dx: number;
  dy: number;
  rotate: number;
  scale: number;
  delay: number;
};

const SHAPES: BurstParticle["shape"][] = ["heart", "pearl", "flower"];

/** Gera as partículas da explosão de corações em volta do botão. */
export function createBurst(
  count = 14,
  random: () => number = Math.random,
): BurstParticle[] {
  const seed = Math.round(random() * 1e6);

  return Array.from({ length: count }, (_, index) => {
    // Espalha em leque para cima, com um pouco de variação.
    const angle =
      (-160 + (140 / (count - 1)) * index + (random() - 0.5) * 18) *
      (Math.PI / 180);
    const distance = 56 + random() * 64;

    return {
      id: `${seed}-${index}`,
      shape: SHAPES[index % SHAPES.length],
      dx: Math.round(Math.cos(angle) * distance),
      dy: Math.round(Math.sin(angle) * distance),
      rotate: Math.round((random() - 0.5) * 120),
      scale: Number((0.7 + random() * 0.7).toFixed(2)),
      delay: Math.round(random() * 90),
    };
  });
}

export function prefersReducedMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

/**
 * Faz um coração voar do botão até o ícone do carrinho.
 * Sem alvo visível, sem Web Animations ou com movimento reduzido, não faz nada.
 */
export function flyToCart(origin: HTMLElement): void {
  if (prefersReducedMotion()) return;

  const targets = document.querySelectorAll<HTMLElement>("[data-cart-target]");
  const target = Array.from(targets).find(
    (element) => element.getClientRects().length > 0,
  );
  if (!target) return;

  const from = origin.getBoundingClientRect();
  const to = target.getBoundingClientRect();
  const size = 28;

  const flyer = document.createElement("span");
  flyer.setAttribute("aria-hidden", "true");
  flyer.className = "cart-flyer";
  flyer.style.left = `${from.left + from.width / 2 - size / 2}px`;
  flyer.style.top = `${from.top + from.height / 2 - size / 2}px`;
  document.body.appendChild(flyer);

  if (typeof flyer.animate !== "function") {
    flyer.remove();
    return;
  }

  const dx = to.left + to.width / 2 - (from.left + from.width / 2);
  const dy = to.top + to.height / 2 - (from.top + from.height / 2);

  const animation = flyer.animate(
    [
      { transform: "translate(0, 0) scale(0.6)", opacity: 0 },
      { transform: "translate(0, -36px) scale(1.25)", opacity: 1, offset: 0.2 },
      {
        transform: `translate(${dx * 0.6}px, ${dy * 0.6 - 60}px) scale(1) rotate(160deg)`,
        opacity: 1,
        offset: 0.65,
      },
      {
        transform: `translate(${dx}px, ${dy}px) scale(0.3) rotate(320deg)`,
        opacity: 0.2,
      },
    ],
    { duration: 780, easing: "cubic-bezier(0.22, 1, 0.36, 1)" },
  );

  animation.onfinish = () => flyer.remove();
  animation.oncancel = () => flyer.remove();
}
