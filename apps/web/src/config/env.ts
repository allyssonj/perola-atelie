import { z } from "zod";

const optionalUrl = z
  .string()
  .trim()
  .url()
  .optional()
  .or(z.literal("").transform(() => undefined));

const optionalSecret = z
  .string()
  .trim()
  .transform((value) => value || undefined)
  .optional();

/** Mesmo mínimo que a API exige para o `INTERNAL_TOKEN`. */
export const MIN_INTERNAL_TOKEN_LENGTH = 32;

const serverEnvSchema = z
  .object({
    /** URL base da API em Go (ex.: https://api.perolaatelie.com.br). Sem ela, o site usa o catálogo local. */
    API_URL: optionalUrl,
    /** Segredo compartilhado com a API (`INTERNAL_TOKEN` de lá). Nunca vai para o navegador. */
    API_INTERNAL_TOKEN: optionalSecret,
    /** Segredo do aviso que a API manda para `/api/revalidate` (`WEB_REVALIDATE_TOKEN` de lá). */
    WEB_REVALIDATE_TOKEN: optionalSecret,
    /** URL pública do site, usada em canonical, sitemap e Open Graph. */
    NEXT_PUBLIC_SITE_URL: optionalUrl,
  })
  .superRefine((value, ctx) => {
    if (
      value.WEB_REVALIDATE_TOKEN &&
      value.WEB_REVALIDATE_TOKEN.length < MIN_INTERNAL_TOKEN_LENGTH
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["WEB_REVALIDATE_TOKEN"],
        message: `precisa ter ao menos ${MIN_INTERNAL_TOKEN_LENGTH} caracteres`,
      });
    }

    if (!value.API_URL) return;

    if (!value.API_INTERNAL_TOKEN) {
      ctx.addIssue({
        code: "custom",
        path: ["API_INTERNAL_TOKEN"],
        message: "obrigatória quando API_URL está definida",
      });
    } else if (value.API_INTERNAL_TOKEN.length < MIN_INTERNAL_TOKEN_LENGTH) {
      ctx.addIssue({
        code: "custom",
        path: ["API_INTERNAL_TOKEN"],
        message: `precisa ter ao menos ${MIN_INTERNAL_TOKEN_LENGTH} caracteres`,
      });
    }
  });

export type ServerEnv = z.infer<typeof serverEnvSchema>;

export function parseServerEnv(
  source: Record<string, string | undefined>,
): ServerEnv {
  const parsed = serverEnvSchema.safeParse({
    API_URL: source.API_URL,
    API_INTERNAL_TOKEN: source.API_INTERNAL_TOKEN,
    WEB_REVALIDATE_TOKEN: source.WEB_REVALIDATE_TOKEN,
    NEXT_PUBLIC_SITE_URL: source.NEXT_PUBLIC_SITE_URL,
  });

  if (!parsed.success) {
    const details = parsed.error.issues
      .map((issue) => `${issue.path.join(".")}: ${issue.message}`)
      .join("; ");
    throw new Error(`Variáveis de ambiente inválidas — ${details}`);
  }

  return parsed.data;
}

export const env = parseServerEnv(process.env);
