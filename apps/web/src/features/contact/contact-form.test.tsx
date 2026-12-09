import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { ContactFormState } from "./state";

const submitContact =
  vi.fn<
    (state: ContactFormState, data: FormData) => Promise<ContactFormState>
  >();

vi.mock("./actions", () => ({
  submitContact: (state: ContactFormState, data: FormData) =>
    submitContact(state, data),
}));

const { ContactForm } = await import("./contact-form");

async function fillValidForm(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText("Seu nome"), "Maria Silva");
  await user.type(screen.getByLabelText("WhatsApp com DDD"), "93999990000");
  await user.click(
    screen.getByRole("radio", { name: "Kit sousplat + xícara" }),
  );
  await user.type(
    screen.getByLabelText("Mensagem"),
    "Quero 4 kits para presente.",
  );
  await user.click(
    screen.getByRole("checkbox", { name: /Aceito que a Pérola Ateliê/ }),
  );
}

describe("ContactForm", () => {
  beforeEach(() => {
    submitContact.mockReset();
  });

  it("tem rótulo em todos os campos e o aceite começa desmarcado", () => {
    render(<ContactForm />);

    expect(
      screen.getByRole("form", { name: "Formulário de contato" }),
    ).toBeInTheDocument();
    expect(screen.getByLabelText("Seu nome")).toBeRequired();
    expect(screen.getByLabelText("WhatsApp com DDD")).toHaveAttribute(
      "type",
      "tel",
    );
    expect(screen.getByLabelText(/E-mail/)).not.toBeRequired();
    expect(screen.getAllByRole("radio")).toHaveLength(4);
    expect(
      screen.getByRole("checkbox", { name: /Aceito que a Pérola Ateliê/ }),
    ).not.toBeChecked();
    expect(
      screen.getByRole("link", { name: "política de privacidade" }),
    ).toHaveAttribute("href", "/politica-de-privacidade");
  });

  it("mascara o telefone enquanto a pessoa digita", async () => {
    const user = userEvent.setup();
    render(<ContactForm />);

    const phone = screen.getByLabelText("WhatsApp com DDD");
    await user.type(phone, "93999990000");

    expect(phone).toHaveValue("(93) 99999-0000");
  });

  it("mostra os erros, liga cada um ao seu campo, foca o primeiro e não chama o servidor", async () => {
    const user = userEvent.setup();
    render(<ContactForm />);

    await user.click(screen.getByRole("button", { name: "Enviar mensagem" }));

    const name = screen.getByLabelText("Seu nome");
    expect(name).toHaveAttribute("aria-invalid", "true");
    expect(name).toHaveAccessibleDescription("Conte pra gente o seu nome.");
    expect(name).toHaveFocus();
    expect(
      screen.getByText("Informe o WhatsApp com DDD, ex.: (93) 99999-0000."),
    ).toBeInTheDocument();
    expect(
      screen.getByText("Escolha sobre o que você quer falar."),
    ).toBeInTheDocument();
    expect(
      screen.getByText("Precisamos do seu aceite para responder a mensagem."),
    ).toBeInTheDocument();
    expect(submitContact).not.toHaveBeenCalled();
  });

  it("envia os dados preenchidos e agradece pelo primeiro nome", async () => {
    submitContact.mockResolvedValue({ status: "success", name: "Maria Silva" });
    const user = userEvent.setup();
    render(<ContactForm />);

    await fillValidForm(user);
    await user.click(screen.getByRole("button", { name: "Enviar mensagem" }));

    expect(
      await screen.findByRole("heading", { name: "Recebemos, Maria!" }),
    ).toBeInTheDocument();

    const data = submitContact.mock.calls[0][1];
    expect(Object.fromEntries(data)).toMatchObject({
      name: "Maria Silva",
      phone: "(93) 99999-0000",
      interest: "kit",
      message: "Quero 4 kits para presente.",
      consent: "on",
      website: "",
    });

    await user.click(
      screen.getByRole("button", { name: "Enviar outra mensagem" }),
    );
    expect(screen.getByLabelText("Seu nome")).toHaveValue("");
  });

  it("oferece o WhatsApp com a mensagem pronta quando a API não recebe", async () => {
    submitContact.mockResolvedValue({
      status: "fallback",
      reason: "unavailable",
      whatsappUrl: "https://wa.me/5593991234567?text=Ol%C3%A1",
      values: {
        name: "Maria Silva",
        phone: "(93) 99999-0000",
        email: "",
        interest: "kit",
        message: "Quero 4 kits para presente.",
        consent: true,
      },
    });
    const user = userEvent.setup();
    render(<ContactForm />);

    await fillValidForm(user);
    await user.click(screen.getByRole("button", { name: "Enviar mensagem" }));

    const link = await screen.findByRole("link", {
      name: "Enviar pelo WhatsApp",
    });
    expect(link).toHaveAttribute(
      "href",
      "https://wa.me/5593991234567?text=Ol%C3%A1",
    );
    expect(
      screen.getByRole("heading", { name: "Falta só um toque" }),
    ).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole("status")).toHaveFocus());
  });

  it("mostra os erros que vierem do servidor", async () => {
    submitContact.mockResolvedValue({
      status: "invalid",
      fieldErrors: { message: "Use até 1000 caracteres." },
      values: {
        name: "Maria Silva",
        phone: "(93) 99999-0000",
        email: "",
        interest: "kit",
        message: "Quero 4 kits para presente.",
        consent: true,
      },
    });
    const user = userEvent.setup();
    render(<ContactForm />);

    await fillValidForm(user);
    await user.click(screen.getByRole("button", { name: "Enviar mensagem" }));

    expect(
      await screen.findByText("Use até 1000 caracteres."),
    ).toBeInTheDocument();
    expect(screen.getByLabelText("Mensagem")).toHaveAttribute(
      "aria-invalid",
      "true",
    );
  });
});
