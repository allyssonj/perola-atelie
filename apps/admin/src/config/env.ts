import { z } from "zod";

/** Mesmo mínimo que a API exige para o `INTERNAL_TOKEN`. */
export const MIN_INTERNAL_TOKEN_LENGTH = 32;

const serverEnvSchema = z.object({
  /** URL base da API em Go (rede privada). */
  API_URL: z.string().trim().url("deve ser uma URL válida"),
  /** Segredo compartilhado com a API. Nunca vai para o navegador. */
  API_INTERNAL_TOKEN: z
    .string()
    .trim()
    .min(
      MIN_INTERNAL_TOKEN_LENGTH,
      `precisa ter ao menos ${MIN_INTERNAL_TOKEN_LENGTH} caracteres`,
    ),
});

export type ServerEnv = z.infer<typeof serverEnvSchema>;

export function parseServerEnv(
  source: Record<string, string | undefined>,
): ServerEnv {
  const parsed = serverEnvSchema.safeParse({
    API_URL: source.API_URL,
    API_INTERNAL_TOKEN: source.API_INTERNAL_TOKEN,
  });

  if (!parsed.success) {
    const details = parsed.error.issues
      .map((issue) => `${issue.path.join(".")}: ${issue.message}`)
      .join("; ");
    throw new Error(`Variáveis de ambiente inválidas — ${details}`);
  }

  return parsed.data;
}

let cached: ServerEnv | undefined;

/**
 * Lê e valida o ambiente uma vez. É chamada na partida do servidor
 * (`instrumentation.ts`), então um valor ruim derruba o processo na hora e não
 * na primeira requisição. Não é avaliada no `next build`.
 */
export function getEnv(): ServerEnv {
  cached ??= parseServerEnv(process.env);
  return cached;
}
