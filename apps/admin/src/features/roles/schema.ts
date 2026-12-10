import { z } from "zod";

export const roleSchema = z.object({
  label: z
    .string()
    .trim()
    .min(2, "Use ao menos 2 caracteres.")
    .max(60, "Use até 60 caracteres."),
  slug: z.string().trim().max(60, "Use até 60 caracteres."),
  description: z.string().max(300, "Use até 300 caracteres."),
  status: z.enum(["active", "inactive"]),
  require2fa: z.boolean(),
  permissionIds: z.array(z.string()),
});

export type RoleValues = z.infer<typeof roleSchema>;
