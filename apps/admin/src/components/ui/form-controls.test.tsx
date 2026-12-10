import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { Alert } from "./alert";
import { PasswordInput } from "./password-input";
import { PasswordRules } from "./password-rules";
import { TextField } from "./text-field";

describe("TextField", () => {
  it("liga rótulo, dica e erro ao campo", () => {
    render(
      <TextField
        name="email"
        label="E-mail"
        hint="Use o da empresa."
        error="Informe um e-mail válido."
      />,
    );

    const input = screen.getByLabelText("E-mail");
    expect(input).toHaveAttribute("name", "email");
    expect(input).toHaveAttribute("aria-invalid", "true");

    const describedBy =
      input.getAttribute("aria-describedby")?.split(" ") ?? [];
    expect(describedBy).toHaveLength(2);
    expect(document.getElementById(describedBy[0])).toHaveTextContent(
      "Use o da empresa.",
    );
    expect(document.getElementById(describedBy[1])).toHaveTextContent(
      "Informe um e-mail válido.",
    );
  });

  it("sem erro não marca o campo como inválido", () => {
    render(<TextField name="nome" label="Nome" />);

    expect(screen.getByLabelText("Nome")).not.toHaveAttribute("aria-invalid");
    expect(screen.getByLabelText("Nome")).not.toHaveAttribute(
      "aria-describedby",
    );
  });

  it("junta o aria-describedby de fora com o próprio", () => {
    render(
      <TextField
        name="senha"
        label="Senha"
        aria-describedby="regras"
        error="Curta."
      />,
    );

    expect(
      screen.getByLabelText("Senha").getAttribute("aria-describedby"),
    ).toMatch(/^regras /);
  });

  it("usa o campo de senha com botão de mostrar para type=password", () => {
    render(<TextField name="senha" label="Senha" type="password" />);

    expect(screen.getByLabelText("Senha")).toHaveAttribute("type", "password");
    expect(
      screen.getByRole("button", { name: "Mostrar senha" }),
    ).toBeInTheDocument();
  });
});

describe("PasswordInput", () => {
  it("alterna entre ocultar e mostrar", async () => {
    const user = userEvent.setup();
    render(<PasswordInput aria-label="Senha" />);

    const input = screen.getByLabelText("Senha");
    expect(input).toHaveAttribute("type", "password");

    await user.click(screen.getByRole("button", { name: "Mostrar senha" }));
    expect(input).toHaveAttribute("type", "text");
    expect(
      screen.getByRole("button", { name: "Ocultar senha" }),
    ).toHaveAttribute("aria-pressed", "true");

    await user.click(screen.getByRole("button", { name: "Ocultar senha" }));
    expect(input).toHaveAttribute("type", "password");
  });
});

describe("Alert", () => {
  it("erro é anunciado como alerta e o resto como status", () => {
    render(
      <>
        <Alert tone="error">Deu ruim</Alert>
        <Alert tone="success">Deu bom</Alert>
      </>,
    );

    expect(screen.getByRole("alert")).toHaveTextContent("Deu ruim");
    expect(screen.getByRole("status")).toHaveTextContent("Deu bom");
  });
});

describe("PasswordRules", () => {
  it("lista as regras de senha", () => {
    render(<PasswordRules id="regras" />);

    expect(screen.getByText(/ao menos 12 caracteres/i)).toBeInTheDocument();
    expect(screen.getByText(/senhas comuns/i)).toBeInTheDocument();
  });
});
