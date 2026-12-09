import { z } from "zod";

const optionalUrl = z
  .string()
  .trim()
  .url()
  .optional()
  .or(z.literal("").transform(() => undefined));

const serverEnvSchema = z.object({
  /** URL base da API em Go (ex.: https://api.perolaatelie.com.br). Sem ela, o site usa o catálogo local. */
  API_URL: optionalUrl,
  /** URL pública do site, usada em canonical, sitemap e Open Graph. */
  NEXT_PUBLIC_SITE_URL: optionalUrl,
});

export type ServerEnv = z.infer<typeof serverEnvSchema>;

export function parseServerEnv(
  source: Record<string, string | undefined>,
): ServerEnv {
  const parsed = serverEnvSchema.safeParse({
    API_URL: source.API_URL,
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
