import type { VariantValues } from "./schema";

/** Mesmo limite da API. */
export const MAX_VARIANTS = 100;

export const variantKey = (optionIds: readonly string[]) =>
  [...optionIds].sort().join(",");

/**
 * Grade de variações: todas as combinações das opções escolhidas (uma lista por
 * atributo). As linhas que já existiam mantêm o que foi preenchido. Sem opção
 * escolhida, sobra a variação padrão.
 */
export function buildGrid(
  groups: readonly (readonly string[])[],
  current: readonly VariantValues[],
): VariantValues[] {
  const combos = groups
    .filter((group) => group.length > 0)
    .reduce<string[][]>(
      (rows, group) =>
        rows.flatMap((row) => group.map((optionId) => [...row, optionId])),
      [[]],
    );
  const known = new Map(
    current.map((variant) => [variantKey(variant.optionIds), variant]),
  );
  return combos.map(
    (optionIds) =>
      known.get(variantKey(optionIds)) ?? {
        optionIds,
        sku: "",
        price: "",
        minStock: "0",
        status: "active",
      },
  );
}
