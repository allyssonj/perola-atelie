/**
 * Estado devolvido pelas Server Actions aos formulários. Senhas e códigos
 * nunca voltam em `values`.
 */
export type FormState<Data = undefined> =
  | { status: "idle" }
  | {
      status: "error";
      /** Aviso geral (rede, limite de tentativas, credencial recusada). */
      message?: string;
      fieldErrors: Record<string, string>;
      /** Campos não sensíveis para repovoar o formulário. */
      values: Record<string, string>;
    }
  | { status: "success"; message?: string; data: Data };

export const idleState = { status: "idle" } as const satisfies FormState;

export function errorState(
  init: {
    message?: string;
    fieldErrors?: Record<string, string>;
    values?: Record<string, string>;
  } = {},
): Extract<FormState, { status: "error" }> {
  return {
    status: "error",
    message: init.message,
    fieldErrors: init.fieldErrors ?? {},
    values: init.values ?? {},
  };
}

/** Resultado de um fluxo que muda de página (o `redirect` é feito na Action). */
export type Outcome<Data = undefined> =
  | { kind: "redirect"; to: string }
  | { kind: "state"; state: FormState<Data> };
