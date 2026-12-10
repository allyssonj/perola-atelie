import { z } from "zod";

export const optionSchema = z.object({
  /** Vazio em opção nova. */
  optionId: z.string(),
  inUse: z.boolean(),
  label: z
    .string()
    .trim()
    .min(1, "Informe o nome da opção.")
    .max(60, "Use até 60 caracteres."),
  colorHex: z
    .string()
    .trim()
    .regex(/^(#[0-9a-fA-F]{6})?$/, "Use o formato #rrggbb."),
  status: z.enum(["active", "inactive"]),
});

export const positionSchema = z
  .string()
  .trim()
  .regex(/^\d{1,4}$/, "Informe um número de 0 a 9999.");

export const attributeSchema = z.object({
  name: z
    .string()
    .trim()
    .min(2, "Use ao menos 2 caracteres.")
    .max(60, "Use até 60 caracteres."),
  slug: z.string().trim().max(60, "Use até 60 caracteres."),
  inputType: z.enum(["select", "text", "number"]),
  isVariant: z.boolean(),
  status: z.enum(["active", "inactive"]),
  position: positionSchema,
  options: z.array(optionSchema).max(100, "Use até 100 opções."),
});

export type AttributeValues = z.infer<typeof attributeSchema>;
