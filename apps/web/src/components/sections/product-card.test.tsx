import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { CartProvider } from "@/features/cart/cart-provider";
import { cartStore } from "@/features/cart/cart-store";
import type { Product } from "@/features/products/schema";
import { ProductCard } from "./product-card";

const kit: Product = {
  id: "1",
  slug: "kit-sousplat-xicara",
  name: "Kit sousplat + xícara",
  kind: "kit",
  summary: "O sousplat de crochê já com a xícara de louça.",
  includes: ["Sousplat de crochê de 15 cm", "Xícara de louça"],
  priceCents: null,
  imageUrl: null,
  imageAlt: "",
  madeToOrder: false,
  available: true,
};

function renderCard(product: Product) {
  return render(
    <CartProvider products={[product]}>
      <ProductCard product={product} />
    </CartProvider>,
  );
}

describe("ProductCard", () => {
  beforeEach(() => {
    window.localStorage.clear();
    cartStore.resetForTests();
  });

  it("mostra nome, resumo e o que acompanha", () => {
    renderCard(kit);

    expect(
      screen.getByRole("article", { name: "Kit sousplat + xícara" }),
    ).toBeInTheDocument();
    expect(screen.getByText(kit.summary)).toBeInTheDocument();
    expect(
      screen.getAllByRole("listitem").map((item) => item.textContent),
    ).toEqual(kit.includes);
  });

  it("sem preço cadastrado, não inventa valor", () => {
    renderCard(kit);

    expect(screen.getByText("Valor sob consulta")).toBeInTheDocument();
    expect(screen.queryByText(/R\$/)).not.toBeInTheDocument();
  });

  it("com preço vindo do backend, mostra em reais", () => {
    renderCard({ ...kit, priceCents: 8990 });

    expect(screen.getByText("R$ 89,90")).toBeInTheDocument();
    expect(screen.queryByText("Valor sob consulta")).not.toBeInTheDocument();
  });

  it("usa a ilustração enquanto não há foto e descreve a imagem", () => {
    renderCard(kit);

    expect(
      screen.getByRole("img", { name: /Ilustração do kit/ }),
    ).toBeInTheDocument();
  });

  it("usa a foto do backend quando existe", () => {
    renderCard({
      ...kit,
      imageUrl: "https://cdn.exemplo.com.br/kit.jpg",
      imageAlt: "Kit sobre a mesa",
    });

    expect(
      screen.getByRole("img", { name: "Kit sobre a mesa" }),
    ).toBeInTheDocument();
  });

  it("tem botão de carrinho e link de dúvida com o produto na mensagem", () => {
    renderCard(kit);

    expect(
      screen.getByRole("button", {
        name: "Adicionar ao carrinho: Kit sousplat + xícara",
      }),
    ).toBeInTheDocument();

    const link = screen.getByRole("link", {
      name: /Tirar dúvida sobre este produto/,
    });
    expect(
      new URL(link.getAttribute("href") ?? "").searchParams.get("text"),
    ).toBe("Olá! Vi no site e tenho uma dúvida sobre o Kit sousplat + xícara.");
  });
});
