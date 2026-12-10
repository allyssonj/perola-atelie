import { redirect } from "next/navigation";
import { z } from "zod";
import { getApi } from "./api";
import { type ApiResult, call, type ServerApi } from "./api-client";
import { SESSION_EXPIRED_PATH } from "./paths";

/** O que uma Server Action de escrita devolve à tela. */
export type MutationResult =
  | { ok: true; id?: string }
  | { ok: false; message: string; fieldErrors: Record<string, string> };

export function toMutationResult(result: ApiResult<unknown>): MutationResult {
  if (!result.ok) {
    const { message, fieldErrors } = result.failure;
    return { ok: false, message, fieldErrors };
  }
  const id = (result.data as { id?: unknown } | undefined)?.id;
  return typeof id === "string" ? { ok: true, id } : { ok: true };
}

type Run = (api: ServerApi) => Promise<{
  data?: unknown;
  error?: unknown;
  response: Response;
}>;

/** Executa uma escrita com a sessão atual. A autorização é a da API. */
export async function mutate(run: Run): Promise<MutationResult> {
  const api = await getApi();
  const result = await call(() => run(api));
  if (!result.ok && result.failure.status === 401) {
    redirect(SESSION_EXPIRED_PATH);
  }
  return toMutationResult(result);
}

/** Ids vêm do navegador e entram no caminho da URL: só UUID. */
export const uuid = (value: string) => z.uuid().parse(value);
