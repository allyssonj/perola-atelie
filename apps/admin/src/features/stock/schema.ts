import { z } from "zod";
import { parseMoney } from "@/lib/format";

/**
 * Forma dos campos. As regras por tipo (fornecedor na compra, saldo suficiente)
 * são da API, que devolve o erro no campo certo.
 */
export const movementSchema = z.object({
  reason: z.string(),
  supplierId: z.string(),
  documentNumber: z.string().trim().max(60, "Use até 60 caracteres."),
  occurredOn: z.iso.date("Informe a data."),
  notes: z.string().trim().max(2000, "Use até 2000 caracteres."),
  items: z
    .array(
      z.object({
        variantId: z.string().min(1, "Escolha o produto."),
        quantity: z
          .string()
          .trim()
          .regex(/^\d{1,7}$/, "Informe um número inteiro."),
        unitCostCents: z
          .string()
          .trim()
          .refine(
            (text) => text === "" || parseMoney(text) !== null,
            "Informe um valor como 12,50.",
          ),
      }),
    )
    .min(1, "Adicione ao menos um item.")
    .max(200, "Use até 200 itens."),
});

export type MovementValues = z.infer<typeof movementSchema>;

export const notesSchema = z.object({
  notes: z.string().trim().max(2000, "Use até 2000 caracteres."),
});

export type NotesValues = z.infer<typeof notesSchema>;
