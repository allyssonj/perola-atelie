import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("@/features/auth/actions", () => {
  const action = async () => ({ status: "idle" });
  return {
    loginAction: action,
    loginTwoFactorAction: action,
    forgotPasswordAction: action,
    resetPasswordAction: action,
    acceptInviteAction: action,
  };
});

import { ForgotPasswordForm } from "./forgot-password-form";
import { LoginForm } from "./login-form";
import { SetPasswordForm } from "./set-password-form";
import { TwoFactorLoginForm } from "./two-factor-login-form";

describe("formulários de entrada", () => {
  it("login tem e-mail, senha e o link de esqueci a senha", () => {
    render(<LoginForm />);

    expect(screen.getByLabelText("E-mail")).toHaveAttribute(
      "autocomplete",
      "username",
    );
    expect(screen.getByLabelText("Senha")).toHaveAttribute(
      "autocomplete",
      "current-password",
    );
    expect(screen.getByRole("button", { name: "Entrar" })).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Esqueci minha senha" }),
    ).toHaveAttribute("href", "/esqueci-a-senha");
  });

  it("verificação aceita código do aplicativo ou de recuperação", () => {
    render(<TwoFactorLoginForm />);

    expect(screen.getByLabelText("Código")).toHaveAttribute(
      "autocomplete",
      "one-time-code",
    );
    expect(screen.getByText(/código de recuperação/i)).toBeInTheDocument();
  });

  it("esqueci a senha pede só o e-mail", () => {
    render(<ForgotPasswordForm />);

    expect(screen.getByLabelText("E-mail")).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Enviar link" }),
    ).toBeInTheDocument();
  });

  it.each([
    ["invite", "Definir senha"],
    ["reset", "Redefinir senha"],
  ] as const)("%s mostra regras, confirmação e leva o token escondido", (kind, button) => {
    const { container } = render(
      <SetPasswordForm kind={kind} token="tok-123" />,
    );

    expect(container.querySelector('input[name="token"]')).toHaveValue(
      "tok-123",
    );
    expect(screen.getByLabelText("Nova senha")).toHaveAttribute(
      "autocomplete",
      "new-password",
    );
    expect(screen.getByLabelText("Repita a nova senha")).toBeInTheDocument();
    expect(screen.getByText(/ao menos 12 caracteres/i)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: button })).toBeInTheDocument();
  });
});
