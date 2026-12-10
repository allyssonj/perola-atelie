import { z } from "zod";

/** Aviso na hora; quem decide é a API. */
export const userSchema = z.object({
  name: z
    .string()
    .trim()
    .min(2, "Use ao menos 2 caracteres.")
    .max(80, "Use até 80 caracteres."),
  email: z.string().trim().pipe(z.email("Informe um e-mail válido.")),
  roleIds: z.array(z.string()).min(1, "Escolha ao menos uma role."),
  active: z.boolean(),
});

export type UserValues = z.infer<typeof userSchema>;
