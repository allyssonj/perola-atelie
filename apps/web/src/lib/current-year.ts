import { cacheLife } from "next/cache";

/** Ano do rodapé. Fica em cache para a página continuar estática. */
export async function getCurrentYear(): Promise<number> {
  "use cache";
  cacheLife("days");

  return new Date().getFullYear();
}
