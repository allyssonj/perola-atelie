import { isProblem, type Problem } from "@perola-atelie/api-client";

/** Resultado de uma chamada à API que não deu certo, já em linguagem de tela. */
export type Failure = {
  /** Status HTTP; 0 quando nem chegou resposta (rede, tempo esgotado). */
  status: number;
  /** Mensagem geral, pronta para mostrar. */
  message: string;
  /** Erros por campo (`field` da API → mensagem). */
  fieldErrors: Record<string, string>;
  /** Segundos até poder tentar de novo (429). */
  retryAfterSeconds?: number;
};

export const UNAVAILABLE_MESSAGE =
  "Não foi possível falar com o servidor. Tente de novo em instantes.";
export const GENERIC_ERROR_MESSAGE =
  "Algo deu errado do nosso lado. Tente de novo em instantes.";

/** "Muitas tentativas. Tente de novo em 3 minutos." */
export function rateLimitMessage(seconds: number | undefined): string {
  if (!seconds || seconds <= 0) {
    return "Muitas tentativas. Aguarde um pouco e tente de novo.";
  }
  if (seconds < 60) {
    return `Muitas tentativas. Tente de novo em ${seconds} ${seconds === 1 ? "segundo" : "segundos"}.`;
  }
  const minutes = Math.ceil(seconds / 60);
  if (minutes < 60) {
    return `Muitas tentativas. Tente de novo em ${minutes} ${minutes === 1 ? "minuto" : "minutos"}.`;
  }
  const hours = Math.ceil(minutes / 60);
  return `Muitas tentativas. Tente de novo em ${hours} ${hours === 1 ? "hora" : "horas"}.`;
}

/** Lê o `Retry-After` (em segundos). Datas HTTP não são usadas pela nossa API. */
export function parseRetryAfter(value: string | null): number | undefined {
  if (!value) return undefined;
  const seconds = Number.parseInt(value, 10);
  return Number.isFinite(seconds) && seconds > 0 ? seconds : undefined;
}

/** Converte `errors[]` do problem+json em um mapa campo → mensagem. */
export function fieldErrorsFrom(problem: Problem | undefined) {
  const map: Record<string, string> = {};
  for (const item of problem?.errors ?? []) {
    // Vale a primeira mensagem de cada campo.
    map[item.field] ??= item.message;
  }
  return map;
}

export function failureFrom(response: Response, body: unknown): Failure {
  const problem = isProblem(body) ? body : undefined;
  const fieldErrors = fieldErrorsFrom(problem);

  if (response.status === 429) {
    const retryAfterSeconds = parseRetryAfter(
      response.headers.get("Retry-After"),
    );
    return {
      status: 429,
      message: rateLimitMessage(retryAfterSeconds),
      fieldErrors,
      retryAfterSeconds,
    };
  }

  if (response.status >= 500) {
    return {
      status: response.status,
      message: GENERIC_ERROR_MESSAGE,
      fieldErrors,
    };
  }

  return {
    status: response.status,
    message: problem?.detail || problem?.title || GENERIC_ERROR_MESSAGE,
    fieldErrors,
  };
}

export function unavailableFailure(): Failure {
  return { status: 0, message: UNAVAILABLE_MESSAGE, fieldErrors: {} };
}
