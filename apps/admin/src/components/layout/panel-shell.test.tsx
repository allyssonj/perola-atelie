import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

const pathname = vi.hoisted(() => ({ value: "/" }));
vi.mock("next/navigation", () => ({ usePathname: () => pathname.value }));

import { PanelShell } from "./panel-shell";

const signOut = <button type="button">Sair</button>;

describe("PanelShell", () => {
  it("mostra o nome, o menu completo e marca a página atual", () => {
    pathname.value = "/conta";
    render(
      <PanelShell userName="Maria Silva" restricted={false} signOut={signOut}>
        <p>conteúdo</p>
      </PanelShell>,
    );

    expect(screen.getByTestId("user-name")).toHaveTextContent("Maria Silva");
    expect(
      screen.getAllByRole("link", { name: "Minha conta" })[0],
    ).toHaveAttribute("aria-current", "page");
    expect(
      screen.getAllByRole("link", { name: "Dashboard" })[0],
    ).not.toHaveAttribute("aria-current");
    expect(screen.getByRole("button", { name: "Sair" })).toBeInTheDocument();
    expect(screen.getByText("conteúdo")).toBeInTheDocument();
  });

  it("sessão restrita só vê a configuração do 2FA", () => {
    pathname.value = "/conta/2fa";
    render(
      <PanelShell userName="Maria" restricted signOut={signOut}>
        <p>x</p>
      </PanelShell>,
    );

    expect(
      screen.queryByRole("link", { name: "Dashboard" }),
    ).not.toBeInTheDocument();
    expect(
      screen.getAllByRole("link", { name: "Configurar 2FA" })[0],
    ).toHaveAttribute("aria-current", "page");
  });

  it("o botão do menu abre e fecha o menu recolhível", async () => {
    pathname.value = "/";
    const user = userEvent.setup();
    render(
      <PanelShell userName="Maria" restricted={false} signOut={signOut}>
        <p>x</p>
      </PanelShell>,
    );

    const toggle = screen.getByRole("button", { name: "Abrir menu" });
    expect(toggle).toHaveAttribute("aria-expanded", "false");

    await user.click(toggle);
    expect(screen.getByRole("button", { name: "Fechar menu" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
    expect(
      document.getElementById(toggle.getAttribute("aria-controls") ?? ""),
    ).toBeVisible();
  });
});
