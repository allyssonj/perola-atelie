import { afterEach, describe, expect, it, vi } from "vitest";
import { createBurst, flyToCart, prefersReducedMotion } from "./effects";

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

function stubReducedMotion(matches: boolean) {
  vi.stubGlobal(
    "matchMedia",
    vi.fn().mockReturnValue({
      matches,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }),
  );
}

describe("createBurst", () => {
  it("gera a quantidade pedida, com ids únicos e as três formas", () => {
    const particles = createBurst(12);

    expect(particles).toHaveLength(12);
    expect(new Set(particles.map((particle) => particle.id)).size).toBe(12);
    expect(new Set(particles.map((particle) => particle.shape))).toEqual(
      new Set(["heart", "pearl", "flower"]),
    );
  });

  it("espalha as partículas para cima do botão", () => {
    const particles = createBurst(14, () => 0.5);

    expect(particles.every((particle) => particle.dy < 0)).toBe(true);
    expect(particles.some((particle) => particle.dx < 0)).toBe(true);
    expect(particles.some((particle) => particle.dx > 0)).toBe(true);
  });
});

describe("prefersReducedMotion", () => {
  it("segue a preferência do sistema", () => {
    stubReducedMotion(true);
    expect(prefersReducedMotion()).toBe(true);

    stubReducedMotion(false);
    expect(prefersReducedMotion()).toBe(false);
  });
});

describe("flyToCart", () => {
  it("não cria nada quando a pessoa pediu menos movimento", () => {
    stubReducedMotion(true);
    document.body.innerHTML =
      '<button id="origem"></button><button data-cart-target></button>';

    flyToCart(document.getElementById("origem") as HTMLElement);

    expect(document.querySelector(".cart-flyer")).toBeNull();
  });

  it("não cria nada quando não há ícone de carrinho visível", () => {
    stubReducedMotion(false);
    document.body.innerHTML = '<button id="origem"></button>';

    flyToCart(document.getElementById("origem") as HTMLElement);

    expect(document.querySelector(".cart-flyer")).toBeNull();
  });
});
