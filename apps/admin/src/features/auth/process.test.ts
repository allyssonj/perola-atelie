import { describe, expect, it } from "vitest";
import { fakeApi, fakeCookies, form, problem } from "@/test/fake-api";
import {
  FORGOT_PASSWORD_MESSAGE,
  INVALID_CODE_MESSAGE,
  INVALID_CREDENTIALS_MESSAGE,
  INVALID_LINK_MESSAGE,
  processChangePassword,
  processConfirmTwoFactor,
  processDisableTwoFactor,
  processForgotPassword,
  processLogin,
  processLoginTwoFactor,
  processLogout,
  processRegenerateRecoveryCodes,
  processRevokeSession,
  processSetPassword,
  processSetupTwoFactor,
} from "./process";
import type { Outcome } from "./state";

const strong = "uma frase bem longa e boa";
const user = {
  id: "0197f0a8-0000-7000-8000-000000000001",
  name: "Maria Silva",
  email: "maria@exemplo.com",
  isSuperAdmin: true,
  twoFactorEnabled: false,
  twoFactorRequired: true,
};
const grant = { token: "token-novo", expiresAt: "2026-12-17T12:00:00Z" };

function deps(routes: Parameters<typeof fakeApi>[0], cookies = fakeCookies()) {
  const { api, calls, fetcher } = fakeApi(routes);
  return { deps: { api, cookies: cookies.cookies }, calls, fetcher, cookies };
}

function stateOf<T>(outcome: Outcome<T>) {
  if (outcome.kind !== "state")
    throw new Error(`esperava estado, veio ${JSON.stringify(outcome)}`);
  return outcome.state;
}

describe("processLogin", () => {
  const credentials = { email: "maria@exemplo.com", password: "segredo" };

  it("com sessão criada grava o cookie e vai para o painel", async () => {
    const {
      deps: d,
      cookies,
      calls,
    } = deps({
      "POST /v1/auth/login": {
        body: { status: "authenticated", session: grant, user },
      },
    });

    const outcome = await processLogin(form(credentials), d);

    expect(outcome).toEqual({ kind: "redirect", to: "/" });
    expect(cookies.state.session).toBe("token-novo");
    expect(cookies.expiry.session).toEqual(new Date("2026-12-17T12:00:00Z"));
    expect(calls[0].body).toEqual(credentials);
  });

  it("com 2FA pedido guarda o desafio e vai para a verificação", async () => {
    const { deps: d, cookies } = deps({
      "POST /v1/auth/login": {
        body: { status: "two_factor_required", challengeId: "desafio-1" },
      },
    });

    expect(await processLogin(form(credentials), d)).toEqual({
      kind: "redirect",
      to: "/entrar/verificacao",
    });
    expect(cookies.state.challenge).toBe("desafio-1");
    expect(cookies.state.session).toBeUndefined();
  });

  it("2FA obrigatório e não configurado: sessão restrita, direto para a configuração", async () => {
    const { deps: d, cookies } = deps({
      "POST /v1/auth/login": {
        body: { status: "two_factor_setup_required", session: grant, user },
      },
    });

    expect(await processLogin(form(credentials), d)).toEqual({
      kind: "redirect",
      to: "/conta/2fa",
    });
    expect(cookies.state.session).toBe("token-novo");
  });

  it("credencial recusada dá mensagem genérica e devolve só o e-mail digitado", async () => {
    const { deps: d, cookies } = deps({
      "POST /v1/auth/login": { status: 401, body: problem(401) },
    });

    const state = stateOf(await processLogin(form(credentials), d));

    expect(state).toMatchObject({
      status: "error",
      message: INVALID_CREDENTIALS_MESSAGE,
      values: { email: "maria@exemplo.com" },
    });
    expect(JSON.stringify(state)).not.toContain("segredo");
    expect(cookies.state.session).toBeUndefined();
  });

  it("limite de tentativas mostra o tempo de espera", async () => {
    const { deps: d } = deps({
      "POST /v1/auth/login": {
        status: 429,
        body: problem(429),
        headers: { "Retry-After": "600" },
      },
    });

    expect(stateOf(await processLogin(form(credentials), d))).toMatchObject({
      message: "Muitas tentativas. Tente de novo em 10 minutos.",
    });
  });

  it("valida no servidor antes de chamar a API", async () => {
    const { deps: d, fetcher } = deps({});

    const state = stateOf(
      await processLogin(form({ email: "x", password: "" }), d),
    );

    expect(state).toMatchObject({
      status: "error",
      fieldErrors: {
        email: "Informe um e-mail válido.",
        password: "Informe a senha.",
      },
    });
    expect(fetcher).not.toHaveBeenCalled();
  });

  it("API fora do ar não derruba a tela", async () => {
    const { api } = fakeApi({});
    const cookies = fakeCookies();

    const state = stateOf(
      await processLogin(form(credentials), { api, cookies: cookies.cookies }),
    );

    expect(state).toMatchObject({
      status: "error",
      message: expect.stringContaining("servidor"),
    });
  });
});

describe("processLoginTwoFactor", () => {
  it("troca o desafio por uma sessão", async () => {
    const {
      deps: d,
      cookies,
      calls,
    } = deps(
      {
        "POST /v1/auth/login/2fa": {
          body: { status: "authenticated", session: grant, user },
        },
      },
      fakeCookies({ challenge: "desafio-1" }),
    );

    const outcome = await processLoginTwoFactor(form({ code: " 123456 " }), d);

    expect(outcome).toEqual({ kind: "redirect", to: "/" });
    expect(calls[0].body).toEqual({ challengeId: "desafio-1", code: "123456" });
    expect(cookies.state.challenge).toBeUndefined();
    expect(cookies.state.session).toBe("token-novo");
  });

  it("sem desafio volta para a entrada", async () => {
    const { deps: d } = deps({});

    expect(await processLoginTwoFactor(form({ code: "123456" }), d)).toEqual({
      kind: "redirect",
      to: "/entrar",
    });
  });

  it("código errado mantém o desafio e avisa", async () => {
    const { deps: d, cookies } = deps(
      { "POST /v1/auth/login/2fa": { status: 401, body: problem(401) } },
      fakeCookies({ challenge: "desafio-1" }),
    );

    expect(
      stateOf(await processLoginTwoFactor(form({ code: "000000" }), d)),
    ).toMatchObject({
      message: INVALID_CODE_MESSAGE,
    });
    expect(cookies.state.challenge).toBe("desafio-1");
  });
});

describe("processLogout", () => {
  it("encerra na API e apaga os cookies", async () => {
    const {
      deps: d,
      cookies,
      calls,
    } = deps(
      { "POST /v1/auth/logout": { status: 204 } },
      fakeCookies({ session: "s", challenge: "c" }),
    );

    expect(await processLogout(d)).toEqual({ kind: "redirect", to: "/entrar" });
    expect(calls).toHaveLength(1);
    expect(cookies.state).toEqual({ session: undefined, challenge: undefined });
  });

  it("apaga os cookies mesmo com a API fora do ar", async () => {
    const { deps: d, cookies } = deps({}, fakeCookies({ session: "s" }));

    expect(await processLogout(d)).toEqual({ kind: "redirect", to: "/entrar" });
    expect(cookies.state.session).toBeUndefined();
  });
});

describe("processForgotPassword", () => {
  it("responde sempre a mesma mensagem", async () => {
    const { deps: d, calls } = deps({
      "POST /v1/auth/password/forgot": { status: 202 },
    });

    expect(
      stateOf(
        await processForgotPassword(form({ email: "ninguem@exemplo.com" }), d),
      ),
    ).toEqual({
      status: "success",
      message: FORGOT_PASSWORD_MESSAGE,
      data: undefined,
    });
    expect(calls[0].body).toEqual({ email: "ninguem@exemplo.com" });
  });

  it("e-mail inválido nem chega na API", async () => {
    const { deps: d, fetcher } = deps({});

    expect(
      stateOf(await processForgotPassword(form({ email: "abc" }), d)),
    ).toMatchObject({
      status: "error",
      fieldErrors: { email: "Informe um e-mail válido." },
    });
    expect(fetcher).not.toHaveBeenCalled();
  });

  it("limite de pedidos mostra o tempo de espera", async () => {
    const { deps: d } = deps({
      "POST /v1/auth/password/forgot": {
        status: 429,
        body: problem(429),
        headers: { "Retry-After": "3600" },
      },
    });

    expect(
      stateOf(
        await processForgotPassword(form({ email: "maria@exemplo.com" }), d),
      ),
    ).toMatchObject({ message: "Muitas tentativas. Tente de novo em 1 hora." });
  });
});

describe("processSetPassword", () => {
  const fields = { token: "tok", password: strong, confirmPassword: strong };

  it.each([
    [
      "reset",
      "/v1/auth/password/reset",
      "Senha redefinida. Entre com a nova senha.",
    ],
    [
      "invite",
      "/v1/auth/invite/accept",
      "Senha definida. Sua conta está ativa.",
    ],
  ] as const)("%s chama a rota certa", async (kind, path, message) => {
    const { deps: d, calls } = deps({ [`POST ${path}`]: { status: 204 } });

    expect(stateOf(await processSetPassword(kind, form(fields), d))).toEqual({
      status: "success",
      message,
      data: undefined,
    });
    expect(calls[0].body).toEqual({ token: "tok", password: strong });
  });

  it("confirmação diferente fica no formulário", async () => {
    const { deps: d, fetcher } = deps({});

    expect(
      stateOf(
        await processSetPassword(
          "reset",
          form({ ...fields, confirmPassword: "outra" }),
          d,
        ),
      ),
    ).toMatchObject({
      fieldErrors: { confirmPassword: "As senhas não são iguais." },
    });
    expect(fetcher).not.toHaveBeenCalled();
  });

  it("token inválido mostra o aviso do link", async () => {
    const { deps: d } = deps({
      "POST /v1/auth/password/reset": {
        status: 422,
        body: problem(422, {
          errors: [{ field: "token", code: "invalid_token", message: "x" }],
        }),
      },
    });

    expect(
      stateOf(await processSetPassword("reset", form(fields), d)),
    ).toMatchObject({
      message: INVALID_LINK_MESSAGE,
    });
  });

  it("senha fraca (lista da API) aparece no campo da senha", async () => {
    const { deps: d } = deps({
      "POST /v1/auth/invite/accept": {
        status: 422,
        body: problem(422, {
          errors: [
            {
              field: "password",
              code: "common_password",
              message: "Essa senha é comum demais.",
            },
          ],
        }),
      },
    });

    expect(
      stateOf(await processSetPassword("invite", form(fields), d)),
    ).toMatchObject({
      fieldErrors: { password: "Essa senha é comum demais." },
    });
  });

  it("sem token no formulário avisa do link", async () => {
    const { deps: d } = deps({});

    expect(
      stateOf(
        await processSetPassword("reset", form({ ...fields, token: "" }), d),
      ),
    ).toMatchObject({ message: INVALID_LINK_MESSAGE });
  });
});

describe("processChangePassword", () => {
  const fields = {
    currentPassword: "atual",
    newPassword: strong,
    confirmPassword: strong,
  };

  it("troca a senha", async () => {
    const { deps: d, calls } = deps({
      "PUT /v1/auth/me/password": { status: 204 },
    });

    expect(stateOf(await processChangePassword(form(fields), d))).toMatchObject(
      {
        status: "success",
      },
    );
    expect(calls[0].body).toEqual({
      currentPassword: "atual",
      newPassword: strong,
    });
  });

  it("senha atual errada (422) aparece no campo", async () => {
    const { deps: d } = deps({
      "PUT /v1/auth/me/password": {
        status: 422,
        body: problem(422, {
          errors: [
            {
              field: "currentPassword",
              code: "invalid",
              message: "Senha atual incorreta.",
            },
          ],
        }),
      },
    });

    expect(stateOf(await processChangePassword(form(fields), d))).toMatchObject(
      {
        fieldErrors: { currentPassword: "Senha atual incorreta." },
      },
    );
  });

  it("401 com sessão viva é senha atual errada", async () => {
    const { deps: d } = deps({
      "PUT /v1/auth/me/password": { status: 401, body: problem(401) },
      "GET /v1/auth/me": {
        body: {
          user,
          session: {
            id: "s",
            expiresAt: "2026-12-17T12:00:00Z",
            restricted: false,
          },
        },
      },
    });

    expect(stateOf(await processChangePassword(form(fields), d))).toMatchObject(
      {
        fieldErrors: { currentPassword: "Senha atual incorreta." },
      },
    );
  });

  it("401 com sessão caída manda limpar a sessão", async () => {
    const { deps: d } = deps({
      "PUT /v1/auth/me/password": { status: 401, body: problem(401) },
      "GET /v1/auth/me": { status: 401, body: problem(401) },
    });

    expect(await processChangePassword(form(fields), d)).toEqual({
      kind: "redirect",
      to: "/sessao-expirada",
    });
  });
});

describe("2FA", () => {
  it("setup devolve segredo e QR Code", async () => {
    const setup = {
      secret: "ABCD",
      otpauthUrl: "otpauth://totp/x",
      qrCodeDataUrl: "data:image/png;base64,AAA",
    };
    const { deps: d } = deps({ "POST /v1/auth/me/2fa/setup": { body: setup } });

    expect(stateOf(await processSetupTwoFactor(d))).toEqual({
      status: "success",
      data: setup,
    });
  });

  it("setup com 2FA já ligado avisa", async () => {
    const { deps: d } = deps({
      "POST /v1/auth/me/2fa/setup": { status: 409, body: problem(409) },
    });

    expect(stateOf(await processSetupTwoFactor(d))).toMatchObject({
      message: "O 2FA já está ligado nesta conta.",
    });
  });

  it("confirmação devolve os códigos de recuperação", async () => {
    const codes = { recoveryCodes: ["aaaa-bbbb-cccc", "dddd-eeee-ffff"] };
    const { deps: d, calls } = deps({
      "POST /v1/auth/me/2fa/confirm": { body: codes },
    });

    expect(
      stateOf(await processConfirmTwoFactor(form({ code: "123456" }), d)),
    ).toEqual({
      status: "success",
      data: codes,
    });
    expect(calls[0].body).toEqual({ code: "123456" });
  });

  it("código de confirmação errado aparece no campo", async () => {
    const { deps: d } = deps({
      "POST /v1/auth/me/2fa/confirm": { status: 422, body: problem(422) },
    });

    expect(
      stateOf(await processConfirmTwoFactor(form({ code: "000000" }), d)),
    ).toMatchObject({
      fieldErrors: { code: expect.stringContaining("incorreto") },
    });
  });

  it("desligar pede senha e código e explica quando é obrigatório", async () => {
    const { deps: d, calls } = deps({
      "POST /v1/auth/me/2fa/disable": { status: 409, body: problem(409) },
    });

    expect(
      stateOf(
        await processDisableTwoFactor(
          form({ password: "senha", code: "123456" }),
          d,
        ),
      ),
    ).toMatchObject({ message: expect.stringContaining("obrigatório") });
    expect(calls[0].body).toEqual({ password: "senha", code: "123456" });
  });

  it("desligar sem preencher não chama a API", async () => {
    const { deps: d, fetcher } = deps({});

    expect(
      stateOf(
        await processDisableTwoFactor(form({ password: "", code: "" }), d),
      ),
    ).toMatchObject({
      fieldErrors: { password: "Informe a senha.", code: "Informe o código." },
    });
    expect(fetcher).not.toHaveBeenCalled();
  });

  it("novos códigos de recuperação vêm no estado de sucesso", async () => {
    const codes = { recoveryCodes: ["x-y-z"] };
    const { deps: d } = deps({
      "POST /v1/auth/me/2fa/recovery-codes": { body: codes },
    });

    expect(
      stateOf(
        await processRegenerateRecoveryCodes(
          form({ password: "senha", code: "123456" }),
          d,
        ),
      ),
    ).toEqual({ status: "success", data: codes });
  });

  it("senha errada na reautenticação aparece no campo da senha", async () => {
    const { deps: d } = deps({
      "POST /v1/auth/me/2fa/recovery-codes": {
        status: 401,
        body: problem(401),
      },
      "GET /v1/auth/me": {
        body: {
          user,
          session: {
            id: "s",
            expiresAt: "2026-12-17T12:00:00Z",
            restricted: false,
          },
        },
      },
    });

    expect(
      stateOf(
        await processRegenerateRecoveryCodes(
          form({ password: "errada", code: "123456" }),
          d,
        ),
      ),
    ).toMatchObject({ fieldErrors: { password: "Senha incorreta." } });
  });
});

describe("processRevokeSession", () => {
  const id = "0197f0a8-0000-7000-8000-0000000000aa";

  it("encerra a sessão escolhida", async () => {
    const { deps: d, calls } = deps({
      [`DELETE /v1/auth/me/sessions/${id}`]: { status: 204 },
    });

    expect(stateOf(await processRevokeSession(form({ id }), d))).toMatchObject({
      status: "success",
    });
    expect(calls).toHaveLength(1);
  });

  it("sessão que já não existe conta como encerrada", async () => {
    const { deps: d } = deps({
      [`DELETE /v1/auth/me/sessions/${id}`]: {
        status: 404,
        body: problem(404),
      },
    });

    expect(stateOf(await processRevokeSession(form({ id }), d))).toMatchObject({
      status: "success",
    });
  });

  it("id que não é UUID nem chega na API", async () => {
    const { deps: d, fetcher } = deps({});

    expect(
      stateOf(await processRevokeSession(form({ id: "../x" }), d)),
    ).toMatchObject({ status: "error" });
    expect(fetcher).not.toHaveBeenCalled();
  });
});
