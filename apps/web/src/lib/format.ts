const brlFormatter = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "BRL",
});

/** Formata centavos em reais: 12990 → "R$ 129,90". */
export function formatBRL(cents: number): string {
  return brlFormatter.format(cents / 100).replace(/ /g, " ");
}

/**
 * Máscara progressiva de telefone brasileiro para uso em `onChange`.
 * Aceita fixo (10 dígitos) e celular (11 dígitos).
 */
export function formatPhoneBR(value: string): string {
  const digits = value.replace(/\D/g, "").slice(0, 11);

  if (digits.length === 0) return "";
  if (digits.length <= 2) return `(${digits}`;

  const ddd = digits.slice(0, 2);
  const rest = digits.slice(2);

  if (rest.length <= 4) return `(${ddd}) ${rest}`;
  if (rest.length <= 8) return `(${ddd}) ${rest.slice(0, 4)}-${rest.slice(4)}`;

  return `(${ddd}) ${rest.slice(0, 5)}-${rest.slice(5)}`;
}
