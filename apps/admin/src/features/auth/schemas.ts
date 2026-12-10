import { z } from "zod";

/** Regras de senha mostradas ao usuário. A API é quem decide (inclui a lista de senhas comuns). */
export const PASSWORD_MIN_LENGTH = 12;
export const PASSWORD_MAX_LENGTH = 128;

export const passwordRules = [
  `Ao menos ${PASSWORD_MIN_LENGTH} caracteres (frases longas são ótimas)`,
  "Nada de senhas comuns, como 123456789012 ou palavra-passe",
  "Não use o seu nome nem o seu e-mail",
] as const;

const email = z
  .string()
  .trim()
  .min(1, "Informe o e-mail.")
  .max(254, "Use até 254 caracteres.")
  .pipe(z.email("Informe um e-mail válido."));

const newPassword = z
  .string()
  .min(
    PASSWORD_MIN_LENGTH,
    `A senha precisa de ao menos ${PASSWORD_MIN_LENGTH} caracteres.`,
  )
  .max(PASSWORD_MAX_LENGTH, `Use até ${PASSWORD_MAX_LENGTH} caracteres.`);

/** Senha digitada para conferir: só exige algo preenchido. */
const currentPassword = z
  .string()
  .min(1, "Informe a senha.")
  .max(256, "Senha longa demais.");

const code = z
  .string()
  .transform((value) => value.trim())
  .pipe(z.string().min(6, "Informe o código.").max(32, "Código longo demais."));

const token = z.string().trim().min(1, "Link inválido.").max(128);

export const loginSchema = z.object({
  email,
  password: currentPassword,
});

export const twoFactorLoginSchema = z.object({ code });

export const forgotPasswordSchema = z.object({ email });

/** Redefinição de senha e aceite de convite. */
export const setPasswordSchema = z
  .object({
    token,
    password: newPassword,
    confirmPassword: z.string(),
  })
  .refine((value) => value.password === value.confirmPassword, {
    path: ["confirmPassword"],
    message: "As senhas não são iguais.",
  });

export const changePasswordSchema = z
  .object({
    currentPassword,
    newPassword,
    confirmPassword: z.string(),
  })
  .refine((value) => value.newPassword === value.confirmPassword, {
    path: ["confirmPassword"],
    message: "As senhas não são iguais.",
  });

export const confirmTwoFactorSchema = z.object({ code });

export const reauthTwoFactorSchema = z.object({
  password: currentPassword,
  code,
});

export const revokeSessionSchema = z.object({ id: z.uuid() });

/** Lê só os campos de texto de um FormData (ignora arquivos). */
export function readFields(formData: FormData): Record<string, string> {
  const fields: Record<string, string> = {};
  for (const [key, value] of formData.entries()) {
    if (typeof value === "string") fields[key] = value;
  }
  return fields;
}

/** Erros de um `safeParse` como mapa campo → primeira mensagem. */
export function fieldErrorsFromZod(error: z.ZodError): Record<string, string> {
  const map: Record<string, string> = {};
  for (const issue of error.issues) {
    const key = issue.path.join(".");
    map[key] ??= issue.message;
  }
  return map;
}
