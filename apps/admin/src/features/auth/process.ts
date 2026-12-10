import type { components } from "@perola-atelie/api-client";
import { call, type ServerApi } from "@/lib/api-client";
import type { SessionCookies } from "@/lib/cookies";
import type { Failure } from "@/lib/failure";
import { SESSION_EXPIRED_PATH } from "@/lib/paths";
import {
  changePasswordSchema,
  confirmTwoFactorSchema,
  fieldErrorsFromZod,
  forgotPasswordSchema,
  loginSchema,
  readFields,
  reauthTwoFactorSchema,
  revokeSessionSchema,
  setPasswordSchema,
  twoFactorLoginSchema,
} from "./schemas";
import { errorState, type Outcome } from "./state";

/**
 * Regras de cada fluxo de autenticação, separadas das Server Actions para
 * poderem ser testadas com uma API falsa e sem o runtime do Next.
 */
export type Deps = { api: ServerApi; cookies: SessionCookies };

type TwoFactorSetup = components["schemas"]["TwoFactorSetup"];
type RecoveryCodes = components["schemas"]["RecoveryCodes"];

export const INVALID_CREDENTIALS_MESSAGE =
  "E-mail ou senha incorretos, ou acesso temporariamente bloqueado.";
export const INVALID_CODE_MESSAGE = "Código inválido ou expirado.";
export const INVALID_LINK_MESSAGE =
  "Este link é inválido ou já expirou. Peça um novo.";
export const FORGOT_PASSWORD_MESSAGE =
  "Se existir uma conta com esse e-mail, enviamos um link para redefinir a senha. Ele vale por 30 minutos.";

const redirectTo = (to: string): Outcome<never> => ({ kind: "redirect", to });
const state = <T>(
  s: Extract<Outcome<T>, { kind: "state" }>["state"],
): Outcome<T> => ({
  kind: "state",
  state: s,
});

/** Falha geral (rede, 429, 5xx): mensagem sem erros por campo. */
function failureState(failure: Failure, values: Record<string, string> = {}) {
  return errorState({ message: failure.message, values });
}

/**
 * Chamada que exige sessão e uma senha digitada: um 401 pode ser "senha errada"
 * ou "sessão caiu". Consulta `/me` para saber qual dos dois.
 */
async function sessionStillValid(api: ServerApi): Promise<boolean> {
  const me = await call(() => api.GET("/v1/auth/me"));
  return me.ok;
}

// ------------------------------------------------------------------ entrada

export async function processLogin(
  formData: FormData,
  { api, cookies }: Deps,
): Promise<Outcome> {
  const fields = readFields(formData);
  const values = { email: fields.email ?? "" };

  const parsed = loginSchema.safeParse(fields);
  if (!parsed.success) {
    return state(
      errorState({ fieldErrors: fieldErrorsFromZod(parsed.error), values }),
    );
  }

  const result = await call(() =>
    api.POST("/v1/auth/login", { body: parsed.data }),
  );

  if (!result.ok) {
    const { failure } = result;
    if (failure.status === 401 || failure.status === 422) {
      return state(
        errorState({ message: INVALID_CREDENTIALS_MESSAGE, values }),
      );
    }
    return state(failureState(failure, values));
  }

  const login = result.data;
  switch (login.status) {
    case "authenticated":
      if (!login.session) break;
      cookies.setSession(
        login.session.token,
        new Date(login.session.expiresAt),
      );
      return redirectTo("/");
    case "two_factor_required":
      if (!login.challengeId) break;
      cookies.setChallenge(login.challengeId);
      return redirectTo("/entrar/verificacao");
    case "two_factor_setup_required":
      if (!login.session) break;
      cookies.setSession(
        login.session.token,
        new Date(login.session.expiresAt),
      );
      return redirectTo("/conta/2fa");
  }

  return state(
    errorState({
      message: "Resposta inesperada do servidor. Tente de novo.",
      values,
    }),
  );
}

export async function processLoginTwoFactor(
  formData: FormData,
  { api, cookies }: Deps,
): Promise<Outcome> {
  const challengeId = cookies.getChallenge();
  if (!challengeId) return redirectTo("/entrar");

  const parsed = twoFactorLoginSchema.safeParse(readFields(formData));
  if (!parsed.success) {
    return state(errorState({ fieldErrors: fieldErrorsFromZod(parsed.error) }));
  }

  const result = await call(() =>
    api.POST("/v1/auth/login/2fa", {
      body: { challengeId, code: parsed.data.code },
    }),
  );

  if (!result.ok) {
    const { failure } = result;
    if (failure.status === 401 || failure.status === 422) {
      return state(errorState({ message: INVALID_CODE_MESSAGE }));
    }
    return state(failureState(failure));
  }

  const login = result.data;
  if (login.status !== "authenticated" || !login.session) {
    return state(
      errorState({
        message: "Resposta inesperada do servidor. Tente de novo.",
      }),
    );
  }

  cookies.clearChallenge();
  cookies.setSession(login.session.token, new Date(login.session.expiresAt));
  return redirectTo("/");
}

export async function processLogout({ api, cookies }: Deps): Promise<Outcome> {
  // Melhor esforço: o cookie sai de qualquer jeito, mesmo se a API estiver fora.
  if (cookies.getSession()) await call(() => api.POST("/v1/auth/logout"));
  cookies.clearSession();
  cookies.clearChallenge();
  return redirectTo("/entrar");
}

// ------------------------------------------------------------ senha e convite

export async function processForgotPassword(
  formData: FormData,
  { api }: Deps,
): Promise<Outcome<undefined>> {
  const fields = readFields(formData);
  const values = { email: fields.email ?? "" };

  const parsed = forgotPasswordSchema.safeParse(fields);
  if (!parsed.success) {
    return state(
      errorState({ fieldErrors: fieldErrorsFromZod(parsed.error), values }),
    );
  }

  const result = await call(() =>
    api.POST("/v1/auth/password/forgot", { body: parsed.data }),
  );

  if (!result.ok) {
    const { failure } = result;
    if (failure.status === 422) {
      return state(
        errorState({
          fieldErrors: { email: "Informe um e-mail válido." },
          values,
        }),
      );
    }
    return state(failureState(failure, values));
  }

  // Mesma resposta exista a conta ou não.
  return state({
    status: "success",
    message: FORGOT_PASSWORD_MESSAGE,
    data: undefined,
  });
}

/** Redefinir a senha (`reset`) e aceitar o convite (`invite`) são o mesmo formulário. */
export async function processSetPassword(
  kind: "reset" | "invite",
  formData: FormData,
  { api }: Deps,
): Promise<Outcome<undefined>> {
  const fields = readFields(formData);
  const values = { token: fields.token ?? "" };

  const parsed = setPasswordSchema.safeParse(fields);
  if (!parsed.success) {
    const fieldErrors = fieldErrorsFromZod(parsed.error);
    if (fieldErrors.token) {
      return state(errorState({ message: INVALID_LINK_MESSAGE, values }));
    }
    return state(errorState({ fieldErrors, values }));
  }

  const body = { token: parsed.data.token, password: parsed.data.password };
  const result = await call(() =>
    kind === "reset"
      ? api.POST("/v1/auth/password/reset", { body })
      : api.POST("/v1/auth/invite/accept", { body }),
  );

  if (!result.ok) {
    const { failure } = result;
    if (failure.fieldErrors.token) {
      return state(errorState({ message: INVALID_LINK_MESSAGE, values }));
    }
    if (failure.status === 422 || failure.status === 400) {
      return state(
        errorState({
          fieldErrors: failure.fieldErrors.password
            ? { password: failure.fieldErrors.password }
            : {},
          message: failure.fieldErrors.password
            ? undefined
            : INVALID_LINK_MESSAGE,
          values,
        }),
      );
    }
    return state(failureState(failure, values));
  }

  return state({
    status: "success",
    message:
      kind === "reset"
        ? "Senha redefinida. Entre com a nova senha."
        : "Senha definida. Sua conta está ativa.",
    data: undefined,
  });
}

export async function processChangePassword(
  formData: FormData,
  { api }: Deps,
): Promise<Outcome> {
  const parsed = changePasswordSchema.safeParse(readFields(formData));
  if (!parsed.success) {
    return state(errorState({ fieldErrors: fieldErrorsFromZod(parsed.error) }));
  }

  const result = await call(() =>
    api.PUT("/v1/auth/me/password", {
      body: {
        currentPassword: parsed.data.currentPassword,
        newPassword: parsed.data.newPassword,
      },
    }),
  );

  if (!result.ok) {
    const { failure } = result;
    if (failure.status === 401) {
      if (!(await sessionStillValid(api)))
        return redirectTo(SESSION_EXPIRED_PATH);
      return state(
        errorState({
          fieldErrors: { currentPassword: "Senha atual incorreta." },
        }),
      );
    }
    if (failure.status === 422) {
      return state(
        errorState({
          fieldErrors: pick(failure.fieldErrors, [
            "currentPassword",
            "newPassword",
          ]),
          message: Object.keys(failure.fieldErrors).length
            ? undefined
            : failure.message,
        }),
      );
    }
    return state(failureState(failure));
  }

  return state({
    status: "success",
    message: "Senha trocada. As outras sessões foram encerradas.",
    data: undefined,
  });
}

// ---------------------------------------------------------------------- 2FA

export async function processSetupTwoFactor({
  api,
}: Deps): Promise<Outcome<TwoFactorSetup>> {
  const result = await call(() => api.POST("/v1/auth/me/2fa/setup"));

  if (!result.ok) {
    const { failure } = result;
    if (failure.status === 401) return redirectTo(SESSION_EXPIRED_PATH);
    if (failure.status === 409) {
      return state(
        errorState({ message: "O 2FA já está ligado nesta conta." }),
      );
    }
    return state(failureState(failure));
  }

  return state({ status: "success", data: result.data });
}

export async function processConfirmTwoFactor(
  formData: FormData,
  { api }: Deps,
): Promise<Outcome<RecoveryCodes>> {
  const parsed = confirmTwoFactorSchema.safeParse(readFields(formData));
  if (!parsed.success) {
    return state(errorState({ fieldErrors: fieldErrorsFromZod(parsed.error) }));
  }

  const result = await call(() =>
    api.POST("/v1/auth/me/2fa/confirm", { body: parsed.data }),
  );

  if (!result.ok) {
    const { failure } = result;
    if (failure.status === 401) return redirectTo(SESSION_EXPIRED_PATH);
    if (failure.status === 422 || failure.status === 400) {
      return state(
        errorState({
          fieldErrors: {
            code: "Código incorreto. Confira o aplicativo e tente de novo.",
          },
        }),
      );
    }
    if (failure.status === 409) {
      return state(
        errorState({
          message: "Configure o 2FA de novo: gere um novo QR Code.",
        }),
      );
    }
    return state(failureState(failure));
  }

  return state({ status: "success", data: result.data });
}

async function processReauth<T>(
  path: "/v1/auth/me/2fa/disable" | "/v1/auth/me/2fa/recovery-codes",
  formData: FormData,
  { api }: Deps,
  onOk: (data: unknown) => T,
  conflictMessage: string,
): Promise<Outcome<T>> {
  const parsed = reauthTwoFactorSchema.safeParse(readFields(formData));
  if (!parsed.success) {
    return state(errorState({ fieldErrors: fieldErrorsFromZod(parsed.error) }));
  }

  const result = await call(() => api.POST(path, { body: parsed.data }));

  if (!result.ok) {
    const { failure } = result;
    if (failure.status === 401) {
      if (!(await sessionStillValid(api)))
        return redirectTo(SESSION_EXPIRED_PATH);
      return state(
        errorState({ fieldErrors: { password: "Senha incorreta." } }),
      );
    }
    if (failure.status === 409)
      return state(errorState({ message: conflictMessage }));
    if (failure.status === 422 || failure.status === 400) {
      const fieldErrors = pick(failure.fieldErrors, ["password", "code"]);
      return state(
        errorState({
          fieldErrors,
          message: Object.keys(fieldErrors).length
            ? undefined
            : "Senha ou código incorretos.",
        }),
      );
    }
    return state(failureState(failure));
  }

  return state({
    status: "success",
    data: onOk(result.data),
  });
}

export function processDisableTwoFactor(formData: FormData, deps: Deps) {
  return processReauth(
    "/v1/auth/me/2fa/disable",
    formData,
    deps,
    () => undefined,
    "O 2FA é obrigatório para o seu acesso e não pode ser desligado.",
  );
}

export function processRegenerateRecoveryCodes(formData: FormData, deps: Deps) {
  return processReauth(
    "/v1/auth/me/2fa/recovery-codes",
    formData,
    deps,
    (data) => data as RecoveryCodes,
    "Ligue o 2FA antes de gerar códigos de recuperação.",
  );
}

// ------------------------------------------------------------------ sessões

export async function processRevokeSession(
  formData: FormData,
  { api }: Deps,
): Promise<Outcome> {
  const parsed = revokeSessionSchema.safeParse(readFields(formData));
  if (!parsed.success) {
    return state(errorState({ message: "Sessão inválida." }));
  }

  const result = await call(() =>
    api.DELETE("/v1/auth/me/sessions/{id}", {
      params: { path: { id: parsed.data.id } },
    }),
  );

  if (!result.ok) {
    const { failure } = result;
    if (failure.status === 401) return redirectTo(SESSION_EXPIRED_PATH);
    // Já tinha sido encerrada: o resultado que a pessoa queria já vale.
    if (failure.status !== 404) return state(failureState(failure));
  }

  return state({
    status: "success",
    message: "Sessão encerrada.",
    data: undefined,
  });
}

function pick(source: Record<string, string>, keys: string[]) {
  const out: Record<string, string> = {};
  for (const key of keys) {
    if (source[key]) out[key] = source[key];
  }
  return out;
}
