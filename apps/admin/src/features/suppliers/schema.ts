import { z } from "zod";

const optional = (max: number) =>
  z.string().trim().max(max, `Use até ${max} caracteres.`);

/** A API confere os dígitos do CPF/CNPJ, o telefone, o e-mail, o CEP e a UF. */
export const supplierSchema = z.object({
  legalName: z
    .string()
    .trim()
    .min(2, "Use ao menos 2 caracteres.")
    .max(150, "Use até 150 caracteres."),
  tradeName: optional(150),
  document: optional(20),
  contactName: optional(100),
  phone: optional(30),
  email: optional(254),
  zip: optional(10),
  street: optional(150),
  number: optional(20),
  complement: optional(100),
  district: optional(100),
  city: optional(100),
  state: optional(2),
  notes: optional(2000),
  status: z.enum(["active", "inactive"]),
});

export type SupplierValues = z.infer<typeof supplierSchema>;
