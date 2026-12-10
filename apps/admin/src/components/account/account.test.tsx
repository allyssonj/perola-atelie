import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

// As Server Actions precisam do runtime do Next; aqui só interessa a tela.
vi.mock("@/features/auth/actions", () => {
  const action = async () => ({ status: "idle" });
  return {
    changePasswordAction: action,
    revokeSessionAction: action,
    confirmTwoFactorAction: action,
    setupTwoFactorAction: action,
    disableTwoFactorAction: action,
    regenerateRecoveryCodesAction: action,
  };
});

import { RecoveryCodesPanel } from "./recovery-codes";
import { SessionsList } from "./sessions-list";
import { TwoFactorManage } from "./two-factor-manage";
import { TwoFactorSetup } from "./two-factor-setup";

const session = (over: Record<string, unknown>) => ({
  id: "0197f0a8-0000-7000-8000-000000000001",
  createdAt: "2026-12-10T12:00:00Z",
  lastSeenAt: "2026-12-10T13:00:00Z",
  expiresAt: "2026-12-17T12:00:00Z",
  ip: "203.0.113.9",
  userAgent: "Firefox",
  current: false,
  ...over,
});

describe("SessionsList", () => {
  it("marca a sessão atual e só oferece encerrar as outras", () => {
    render(
      <SessionsList
        sessions={[
          session({
            id: "0197f0a8-0000-7000-8000-00000000000a",
            current: true,
            userAgent: "Chrome",
          }),
          session({
            id: "0197f0a8-0000-7000-8000-00000000000b",
            userAgent: "Safari",
          }),
        ]}
      />,
    );

    expect(screen.getByText("Esta sessão")).toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Encerrar" })).toHaveLength(1);
    expect(screen.getByText("Safari").closest("li")).toContainElement(
      screen.getByRole("button", { name: "Encerrar" }),
    );
  });

  it("não quebra sem navegador nem IP", () => {
    render(
      <SessionsList sessions={[session({ ip: null, userAgent: null })]} />,
    );

    expect(screen.getByText("Aparelho desconhecido")).toBeInTheDocument();
  });
});

describe("RecoveryCodesPanel", () => {
  it("mostra os códigos com o aviso para guardar", () => {
    render(<RecoveryCodesPanel codes={["aaaa-bbbb-cccc", "dddd-eeee-ffff"]} />);

    expect(screen.getByText(/guarde agora/i)).toBeInTheDocument();
    expect(screen.getAllByRole("listitem").map((li) => li.textContent)).toEqual(
      ["aaaa-bbbb-cccc", "dddd-eeee-ffff"],
    );
  });

  it("copia os códigos", async () => {
    const user = userEvent.setup();
    const writeText = vi
      .spyOn(navigator.clipboard, "writeText")
      .mockResolvedValue();
    render(<RecoveryCodesPanel codes={["a", "b"]} />);

    await user.click(screen.getByRole("button", { name: "Copiar códigos" }));

    expect(writeText).toHaveBeenCalledWith("a\nb");
    expect(
      await screen.findByRole("button", { name: "Copiados" }),
    ).toBeInTheDocument();
  });
});

describe("TwoFactorSetup", () => {
  it("começa só com o botão de configurar", () => {
    render(<TwoFactorSetup />);

    expect(
      screen.getByRole("button", {
        name: "Configurar autenticação em dois fatores",
      }),
    ).toBeInTheDocument();
    expect(
      screen.queryByLabelText("Código do aplicativo"),
    ).not.toBeInTheDocument();
  });
});

describe("TwoFactorManage", () => {
  it("quando o 2FA é obrigatório não oferece desligar", () => {
    render(<TwoFactorManage required />);

    expect(
      screen.getByText(/obrigatório para o seu acesso/i),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Desligar 2FA" }),
    ).not.toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Gerar novos códigos" }),
    ).toBeInTheDocument();
  });

  it("quando é opcional oferece desligar", () => {
    render(<TwoFactorManage required={false} />);

    expect(
      screen.getByRole("button", { name: "Desligar 2FA" }),
    ).toBeInTheDocument();
  });
});
