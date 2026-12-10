import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Button } from "./button";

describe("Button", () => {
  it("renderiza um botão com a variante padrão", () => {
    render(<Button>Salvar</Button>);

    const button = screen.getByRole("button", { name: "Salvar" });
    expect(button).toHaveAttribute("data-variant", "default");
    expect(button).toHaveAttribute("data-size", "default");
  });

  it("aplica variante, tamanho e classes extras", () => {
    render(
      <Button variant="outline" size="sm" className="w-full">
        Cancelar
      </Button>,
    );

    const button = screen.getByRole("button", { name: "Cancelar" });
    expect(button).toHaveAttribute("data-variant", "outline");
    expect(button).toHaveAttribute("data-size", "sm");
    expect(button).toHaveClass("w-full");
  });

  it("vira outro elemento com asChild", () => {
    render(
      <Button asChild>
        <a href="/produtos">Ver produtos</a>
      </Button>,
    );

    expect(screen.getByRole("link", { name: "Ver produtos" })).toHaveAttribute(
      "href",
      "/produtos",
    );
  });

  it("não aceita clique quando desabilitado", () => {
    render(<Button disabled>Enviar</Button>);

    expect(screen.getByRole("button", { name: "Enviar" })).toBeDisabled();
  });
});
