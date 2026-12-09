import type { Product } from "./schema";

/** Mensagem que abre o WhatsApp já dizendo de qual produto é a dúvida. */
export function buildOrderMessage(product: Pick<Product, "name">): string {
  return `Olá! Vi no site e tenho uma dúvida sobre o ${product.name}.`;
}
