import { z } from "zod";
import { positionSchema } from "@/features/attributes/schema";
import { parseMoney } from "@/lib/format";

const price = z
  .string()
  .trim()
  .refine((value) => {
    if (value === "") return true;
    const cents = parseMoney(value);
    return cents !== null && cents > 0 && cents <= 100_000_000;
  }, "Informe um valor como 129,90.");

export const variantSchema = z.object({
  optionIds: z.array(z.string()),
  sku: z.string().trim().max(80, "Use até 80 caracteres."),
  price,
  minStock: z
    .string()
    .trim()
    .regex(/^\d{1,6}$/, "Informe um número."),
  status: z.enum(["active", "inactive"]),
});

export const productSchema = z.object({
  name: z
    .string()
    .trim()
    .min(2, "Use ao menos 2 caracteres.")
    .max(120, "Use até 120 caracteres."),
  slug: z.string().trim().max(60, "Use até 60 caracteres."),
  kind: z.enum(["kit", "avulso"]),
  status: z.enum(["draft", "active", "inactive"]),
  summary: z
    .string()
    .trim()
    .min(1, "Escreva o resumo que aparece no site.")
    .max(300, "Use até 300 caracteres."),
  description: z.string().max(5000, "Use até 5000 caracteres."),
  /** Um item por linha. */
  includes: z.string().max(2400, "Lista longa demais."),
  price,
  madeToOrder: z.boolean(),
  trackStock: z.boolean(),
  position: positionSchema,
  /** Atributos descritivos: id do atributo → id da opção ou texto. */
  values: z.record(z.string(), z.string().max(120, "Use até 120 caracteres.")),
  variants: z.array(variantSchema).max(100, "Use até 100 variações."),
});

export type VariantValues = z.infer<typeof variantSchema>;
export type ProductValues = z.infer<typeof productSchema>;
