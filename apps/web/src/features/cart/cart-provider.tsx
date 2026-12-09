"use client";

import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  useSyncExternalStore,
} from "react";
import type { Product } from "@/features/products/schema";
import { type ResolvedCart, resolveCart } from "./cart";
import { cartStore } from "./cart-store";

type CartContextValue = {
  cart: ResolvedCart;
  /** Aumenta a cada item adicionado; dispara a animação do ícone do carrinho. */
  bump: number;
  isOpen: boolean;
  setOpen: (open: boolean) => void;
  add: (product: Pick<Product, "slug" | "name">) => void;
  setQuantity: (slug: string, quantity: number) => void;
  remove: (slug: string) => void;
  clear: () => void;
};

const CartContext = createContext<CartContextValue | null>(null);

type CartProviderProps = {
  /** Catálogo atual, vindo do servidor. */
  products: Product[];
  children: React.ReactNode;
};

export function CartProvider({ products, children }: CartProviderProps) {
  const lines = useSyncExternalStore(
    cartStore.subscribe,
    cartStore.getSnapshot,
    cartStore.getServerSnapshot,
  );
  const [isOpen, setOpen] = useState(false);
  const [bump, setBump] = useState(0);
  const [announcement, setAnnouncement] = useState("");

  const cart = useMemo(() => resolveCart(lines, products), [lines, products]);

  const add = useCallback<CartContextValue["add"]>((product) => {
    cartStore.add(product.slug);
    setBump((value) => value + 1);

    const total = cartStore
      .getSnapshot()
      .reduce((sum, line) => sum + line.quantity, 0);
    setAnnouncement(
      `${product.name} adicionado ao carrinho. ${total} ${total === 1 ? "item" : "itens"} no carrinho.`,
    );
  }, []);

  const value = useMemo<CartContextValue>(
    () => ({
      cart,
      bump,
      isOpen,
      setOpen,
      add,
      setQuantity: cartStore.setQuantity,
      remove: cartStore.remove,
      clear: cartStore.clear,
    }),
    [cart, bump, isOpen, add],
  );

  return (
    <CartContext.Provider value={value}>
      {children}
      {/* Leitores de tela ficam sabendo do item adicionado sem depender da animação. */}
      <output aria-live="polite" className="sr-only">
        {announcement}
      </output>
    </CartContext.Provider>
  );
}

export function useCart(): CartContextValue {
  const context = useContext(CartContext);

  if (!context) {
    throw new Error("useCart precisa estar dentro de <CartProvider>.");
  }

  return context;
}
