import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Product } from "@/features/products/schema";
import { AddToCartButton } from "./add-to-cart-button";
import { CART_STORAGE_KEY } from "./cart";
import { CartButton } from "./cart-button";
import { CartProvider } from "./cart-provider";
import { CartSheet } from "./cart-sheet";
import { cartStore } from "./cart-store";

const kit: Product = {
  id: "1",
  slug: "kit-sousplat-xicara",
  name: "Kit sousplat + xícara",
  kind: "kit",
  summary: "Resumo",
  includes: [],
  priceCents: null,
  imageUrl: null,
  imageAlt: "",
  madeToOrder: false,
  available: true,
};

const avulso: Product = {
  ...kit,
  id: "2",
  slug: "sousplat-avulso",
  name: "Sousplat avulso",
  kind: "avulso",
};

function renderCart(products: Product[] = [kit, avulso]) {
  return render(
    <CartProvider products={products}>
      <CartButton />
      {products.map((product) => (
        <AddToCartButton key={product.slug} product={product} />
      ))}
      <CartSheet />
    </CartProvider>,
  );
}

function stubMotion(reduced: boolean) {
  vi.stubGlobal(
    "matchMedia",
    vi.fn().mockReturnValue({
      matches: reduced,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }),
  );
}

describe("carrinho", () => {
  beforeEach(() => {
    window.localStorage.clear();
    cartStore.resetForTests();
    stubMotion(true);
  });

  it("começa vazio", () => {
    renderCart();

    expect(
      screen.getByRole("button", { name: "Abrir carrinho (vazio)" }),
    ).toBeInTheDocument();
  });

  it("adiciona o produto, atualiza o contador, confirma no botão e avisa o leitor de tela", async () => {
    const user = userEvent.setup();
    renderCart();

    const addKit = screen.getByRole("button", {
      name: "Adicionar ao carrinho: Kit sousplat + xícara",
    });
    await user.click(addKit);

    expect(addKit).toHaveTextContent("Adicionado!: Kit sousplat + xícara");
    expect(
      screen.getByRole("button", { name: "Abrir carrinho (1 item)" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent(
      "Kit sousplat + xícara adicionado ao carrinho. 1 item no carrinho.",
    );

    await user.click(addKit);
    expect(
      screen.getByRole("button", { name: "Abrir carrinho (2 itens)" }),
    ).toBeInTheDocument();
    expect(window.localStorage.getItem(CART_STORAGE_KEY)).toBe(
      '[{"slug":"kit-sousplat-xicara","quantity":2}]',
    );
  });

  it("solta a explosão de enfeites ao adicionar", async () => {
    stubMotion(false);
    const user = userEvent.setup();
    const { container } = renderCart();

    await user.click(
      screen.getByRole("button", {
        name: "Adicionar ao carrinho: Sousplat avulso",
      }),
    );

    expect(
      container.querySelectorAll(".burst-particle").length,
    ).toBeGreaterThan(8);
  });

  it("não anima para quem pediu menos movimento, mas adiciona do mesmo jeito", async () => {
    const user = userEvent.setup();
    const { container } = renderCart();

    await user.click(
      screen.getByRole("button", {
        name: "Adicionar ao carrinho: Sousplat avulso",
      }),
    );

    expect(container.querySelectorAll(".burst-particle")).toHaveLength(0);
    expect(document.querySelector(".cart-flyer")).toBeNull();
    expect(
      screen.getByRole("button", { name: "Abrir carrinho (1 item)" }),
    ).toBeInTheDocument();
  });

  it("mostra o carrinho vazio com caminho de volta aos produtos", async () => {
    const user = userEvent.setup();
    renderCart();

    await user.click(
      screen.getByRole("button", { name: "Abrir carrinho (vazio)" }),
    );

    const dialog = screen.getByRole("dialog", { name: "Seu carrinho" });
    expect(within(dialog).getByText("Ainda está vazio")).toBeInTheDocument();
    expect(
      within(dialog).getByRole("link", { name: "Ver os produtos" }),
    ).toHaveAttribute("href", "/#produtos");
  });

  it("permite ajustar quantidades, remover e finalizar pelo WhatsApp", async () => {
    const user = userEvent.setup();
    renderCart();

    await user.click(
      screen.getByRole("button", {
        name: "Adicionar ao carrinho: Kit sousplat + xícara",
      }),
    );
    await user.click(
      screen.getByRole("button", {
        name: "Adicionar ao carrinho: Sousplat avulso",
      }),
    );
    await user.click(
      screen.getByRole("button", { name: "Abrir carrinho (2 itens)" }),
    );

    const dialog = screen.getByRole("dialog", { name: "Seu carrinho" });
    await user.click(
      within(dialog).getByRole("button", {
        name: "Aumentar quantidade de Kit sousplat + xícara",
      }),
    );

    const checkout = within(dialog).getByRole("link", {
      name: /Finalizar pelo WhatsApp/,
    });
    const message = new URL(
      checkout.getAttribute("href") ?? "",
    ).searchParams.get("text");
    expect(message).toContain("• 2x Kit sousplat + xícara");
    expect(message).toContain("• 1x Sousplat avulso");
    expect(checkout).toHaveAttribute("target", "_blank");
    expect(checkout).toHaveAttribute("rel", "noopener noreferrer");
    expect(within(dialog).getByText("A confirmar")).toBeInTheDocument();

    await user.click(
      within(dialog).getByRole("button", {
        name: "Remover Sousplat avulso do carrinho",
      }),
    );
    expect(
      within(dialog).queryByText("Sousplat avulso"),
    ).not.toBeInTheDocument();

    await user.click(
      within(dialog).getByRole("button", {
        name: "Diminuir quantidade de Kit sousplat + xícara",
      }),
    );
    await user.click(
      within(dialog).getByRole("button", {
        name: "Diminuir quantidade de Kit sousplat + xícara",
      }),
    );
    expect(within(dialog).getByText("Ainda está vazio")).toBeInTheDocument();
  });

  it("soma o total quando os produtos têm preço", async () => {
    const user = userEvent.setup();
    renderCart([{ ...kit, priceCents: 8990 }]);

    const addKit = screen.getByRole("button", {
      name: "Adicionar ao carrinho: Kit sousplat + xícara",
    });
    await user.click(addKit);
    await user.click(addKit);
    await user.click(
      screen.getByRole("button", { name: "Abrir carrinho (2 itens)" }),
    );

    const dialog = screen.getByRole("dialog", { name: "Seu carrinho" });
    expect(within(dialog).getAllByText("R$ 179,80")).toHaveLength(2);
  });

  it("recupera o carrinho salvo no navegador", () => {
    window.localStorage.setItem(
      CART_STORAGE_KEY,
      '[{"slug":"sousplat-avulso","quantity":4}]',
    );

    renderCart();

    expect(
      screen.getByRole("button", { name: "Abrir carrinho (4 itens)" }),
    ).toBeInTheDocument();
  });
});
