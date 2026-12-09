import { z } from "zod";

/**
 * Contrato do produto exposto pela API em Go (`GET /v1/products`).
 * Mantido em um único lugar para validar a resposta e tipar o front.
 */
export const productSchema = z.object({
  id: z.string().min(1),
  slug: z.string().min(1),
  name: z.string().min(1),
  /** "kit" = sousplat + xícara de louça; "avulso" = só o sousplat. */
  kind: z.enum(["kit", "avulso"]),
  summary: z.string().min(1),
  /** Itens que acompanham o produto, um por linha. */
  includes: z.array(z.string().min(1)).default([]),
  /** Preço em centavos. `null` enquanto o valor não estiver cadastrado. */
  priceCents: z.number().int().positive().nullable().default(null),
  imageUrl: z.string().url().nullable().default(null),
  imageAlt: z.string().default(""),
  /** Produzido sob encomenda (true) ou disponível a pronta entrega (false). */
  madeToOrder: z.boolean().default(true),
  /** Produtos indisponíveis não aparecem na landing page. */
  available: z.boolean().default(true),
});

export const productListResponseSchema = z.object({
  data: z.array(productSchema),
});

export type Product = z.infer<typeof productSchema>;
export type ProductKind = Product["kind"];
