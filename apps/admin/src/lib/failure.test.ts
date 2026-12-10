import { describe, expect, it } from "vitest";
import {
  failureFrom,
  fieldErrorsFrom,
  GENERIC_ERROR_MESSAGE,
  parseRetryAfter,
  rateLimitMessage,
  unavailableFailure,
} from "./failure";

const problem = (status: number, extra = {}) => ({
  type: "https://x.test/e",
  title: "Dados inválidos",
  status,
  ...extra,
});

describe("rateLimitMessage", () => {
  it.each([
    [undefined, "Muitas tentativas. Aguarde um pouco e tente de novo."],
    [1, "Muitas tentativas. Tente de novo em 1 segundo."],
    [45, "Muitas tentativas. Tente de novo em 45 segundos."],
    [60, "Muitas tentativas. Tente de novo em 1 minuto."],
    [181, "Muitas tentativas. Tente de novo em 4 minutos."],
    [3600, "Muitas tentativas. Tente de novo em 1 hora."],
    [7300, "Muitas tentativas. Tente de novo em 3 horas."],
  ])("%s s → %s", (seconds, expected) => {
    expect(rateLimitMessage(seconds)).toBe(expected);
  });
});

describe("parseRetryAfter", () => {
  it.each([
    ["120", 120],
    [null, undefined],
    ["abc", undefined],
    ["0", undefined],
    ["-5", undefined],
  ])("%s", (value, expected) => {
    expect(parseRetryAfter(value)).toBe(expected);
  });
});

describe("fieldErrorsFrom", () => {
  it("usa a primeira mensagem de cada campo", () => {
    expect(
      fieldErrorsFrom(
        problem(422, {
          errors: [
            { field: "password", code: "too_short", message: "Curta." },
            { field: "password", code: "common", message: "Comum." },
            { field: "token", code: "invalid_token", message: "Inválido." },
          ],
        }),
      ),
    ).toEqual({ password: "Curta.", token: "Inválido." });
  });

  it("devolve vazio sem problem", () => {
    expect(fieldErrorsFrom(undefined)).toEqual({});
  });
});

describe("failureFrom", () => {
  it("429 usa Retry-After na mensagem", () => {
    const response = new Response(null, {
      status: 429,
      headers: { "Retry-After": "300" },
    });

    expect(failureFrom(response, problem(429))).toMatchObject({
      status: 429,
      retryAfterSeconds: 300,
      message: "Muitas tentativas. Tente de novo em 5 minutos.",
    });
  });

  it("5xx não repete detalhes internos", () => {
    const response = new Response(null, { status: 500 });

    expect(
      failureFrom(
        response,
        problem(500, { detail: "senha do banco: hunter2" }),
      ),
    ).toMatchObject({ status: 500, message: GENERIC_ERROR_MESSAGE });
  });

  it("422 mantém título e erros por campo", () => {
    const response = new Response(null, { status: 422 });
    const failure = failureFrom(
      response,
      problem(422, {
        errors: [{ field: "code", code: "invalid", message: "Errado." }],
      }),
    );

    expect(failure).toMatchObject({
      status: 422,
      message: "Dados inválidos",
      fieldErrors: { code: "Errado." },
    });
  });

  it("corpo que não é problem+json cai na mensagem genérica", () => {
    expect(
      failureFrom(new Response(null, { status: 400 }), "lixo").message,
    ).toBe(GENERIC_ERROR_MESSAGE);
  });
});

describe("unavailableFailure", () => {
  it("tem status 0", () => {
    expect(unavailableFailure().status).toBe(0);
  });
});
