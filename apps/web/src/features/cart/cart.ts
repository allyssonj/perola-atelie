import { z } from "zod";
import type { Product } from "@/features/products/schema";
import { formatBRL } from "@/lib/format";

export const MAX_QUANTITY = 99;
export const CART_STORAGE_KEY = "perola:carrinho:v1";

/** Guardamos só o produto e a quantidade; nome e preço vêm sempre do catálogo atual. */
export type CartLine = { slug: string; quantity: number };

const storedCartSchema = z.array(
  z.object({
    slug: z.string().min(1),
    quantity: z.number().int().min(1).max(MAX_QUANTITY),
  }),
);

function clampQuantity(quantity: number): number {
  return Math.min(MAX_QUANTITY, Math.max(0, Math.trunc(quantity)));
}

export function addLine(
  lines: readonly CartLine[],
  slug: string,
  quantity = 1,
): CartLine[] {
  const existing = lines.find((line) => line.slug === slug);

  if (!existing) {
    return [...lines, { slug, quantity: clampQuantity(quantity) || 1 }];
  }

  return lines.map((line) =>
    line.slug === slug
      ? { ...line, quantity: clampQuantity(line.quantity + quantity) }
      : line,
  );
}

/** Quantidade zero (ou menor) remove o item. */
export function setLineQuantity(
  lines: readonly CartLine[],
  slug: string,
  quantity: number,
): CartLine[] {
  const next = clampQuantity(quantity);

  if (next === 0) return removeLine(lines, slug);

  return lines.map((line) =>
    line.slug === slug ? { ...line, quantity: next } : line,
  );
}

export function removeLine(
  lines: readonly CartLine[],
  slug: string,
): CartLine[] {
  return lines.filter((line) => line.slug !== slug);
}

export function countItems(lines: readonly CartLine[]): number {
  return lines.reduce((total, line) => total + line.quantity, 0);
}

/** Lê o carrinho salvo no navegador; qualquer coisa fora do formato vira carrinho vazio. */
export function parseStoredCart(raw: string | null): CartLine[] {
  if (!raw) return [];

  try {
    const parsed = storedCartSchema.safeParse(JSON.parse(raw));
    return parsed.success ? parsed.data : [];
  } catch {
    return [];
  }
}

export type CartItem = {
  product: Product;
  quantity: number;
  /** `null` quando o produto ainda não tem preço cadastrado. */
  lineTotalCents: number | null;
};

export type ResolvedCart = {
  items: CartItem[];
  count: number;
  /** `null` se algum item ainda não tem preço: o total fecha no WhatsApp. */
  totalCents: number | null;
};

/** Junta as linhas salvas com o catálogo atual. Produtos que saíram do catálogo são ignorados. */
export function resolveCart(
  lines: readonly CartLine[],
  products: readonly Product[],
): ResolvedCart {
  const items: CartItem[] = [];

  for (const line of lines) {
    const product = products.find((candidate) => candidate.slug === line.slug);
    if (!product) continue;

    items.push({
      product,
      quantity: line.quantity,
      lineTotalCents:
        product.priceCents === null ? null : product.priceCents * line.quantity,
    });
  }

  const hasUnknownPrice = items.some((item) => item.lineTotalCents === null);
  const totalCents =
    items.length === 0 || hasUnknownPrice
      ? null
      : items.reduce((total, item) => total + (item.lineTotalCents ?? 0), 0);

  return {
    items,
    count: items.reduce((total, item) => total + item.quantity, 0),
    totalCents,
  };
}

/** Texto do pedido enviado pelo WhatsApp ao finalizar o carrinho. */
export function buildCartWhatsAppMessage(cart: ResolvedCart): string {
  const lines = cart.items.map((item) => {
    const price =
      item.lineTotalCents === null
        ? ""
        : ` (${formatBRL(item.lineTotalCents)})`;
    return `• ${item.quantity}x ${item.product.name}${price}`;
  });

  const total =
    cart.totalCents === null
      ? "Pode me passar os valores, as cores disponíveis e o prazo?"
      : `Total dos produtos: ${formatBRL(cart.totalCents)}. Pode me passar o frete, as cores disponíveis e o prazo?`;

  return [
    "Olá! Quero fazer este pedido pelo site:",
    "",
    ...lines,
    "",
    total,
  ].join("\n");
}
