import { notFound, redirect } from "next/navigation";
import type { ApiResult } from "./api-client";
import { SESSION_EXPIRED_PATH } from "./paths";

/** Dados de uma página de registro: 404 vira "não encontrada"; o resto, tela de erro. */
export function unwrap<T>(result: ApiResult<T>): T {
  if (result.ok) return result.data;
  const { status, message } = result.failure;
  if (status === 404 || status === 400) notFound();
  if (status === 401) redirect(SESSION_EXPIRED_PATH);
  throw new Error(message);
}
