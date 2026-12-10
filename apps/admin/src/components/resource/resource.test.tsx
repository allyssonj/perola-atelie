import type { components } from "@perola-atelie/api-client";
import { createColumnHelper } from "@tanstack/react-table";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {
  NuqsTestingAdapter,
  type OnUrlUpdateFunction,
} from "nuqs/adapters/testing";
import type { ReactNode } from "react";
import { useForm } from "react-hook-form";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { TextField } from "@/components/ui/text-field";
import type { MutationResult } from "@/lib/mutation";
import { type Column, DataTable, type features } from "./data-table";
import { SearchInput } from "./filters";
import { ResourceForm } from "./resource-form";
import { RowActions } from "./row-actions";

const router = vi.hoisted(() => ({ push: vi.fn(), refresh: vi.fn() }));
vi.mock("next/navigation", () => ({ useRouter: () => router }));
const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }));
vi.mock("sonner", () => ({ toast }));

beforeEach(() => vi.clearAllMocks());

function withUrl(node: ReactNode, onUrlUpdate?: OnUrlUpdateFunction) {
  return render(
    <NuqsTestingAdapter hasMemory onUrlUpdate={onUrlUpdate}>
      {node}
    </NuqsTestingAdapter>,
  );
}

describe("RowActions", () => {
  async function openConfirmation(result: MutationResult) {
    const user = userEvent.setup();
    const run = vi.fn(async () => result);
    render(
      <RowActions
        name="Maria"
        viewHref="/usuarios/1"
        actions={[
          {
            label: "Excluir",
            destructive: true,
            confirm: {
              title: "Excluir usuário?",
              description: "Sem volta.",
              confirmLabel: "Excluir mesmo",
              successMessage: "Usuário excluído.",
              redirectTo: "/usuarios",
              run,
            },
          },
        ]}
      />,
    );
    await user.click(screen.getByRole("button", { name: "Ações de Maria" }));
    await user.click(screen.getByRole("menuitem", { name: "Excluir" }));
    return { user, run };
  }

  it("só exclui depois da confirmação", async () => {
    const { user, run } = await openConfirmation({ ok: true });
    expect(screen.getByRole("alertdialog")).toHaveTextContent("Sem volta.");
    expect(run).not.toHaveBeenCalled();

    await user.click(screen.getByRole("button", { name: "Excluir mesmo" }));

    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/usuarios"));
    expect(toast.success).toHaveBeenCalledWith("Usuário excluído.");
    expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument();
  });

  it("explica no diálogo por que a API recusou", async () => {
    const { user } = await openConfirmation({
      ok: false,
      message: "É o último super admin ativo.",
      fieldErrors: {},
    });
    await user.click(screen.getByRole("button", { name: "Excluir mesmo" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "É o último super admin ativo.",
    );
    expect(screen.getByRole("alertdialog")).toBeInTheDocument();
    expect(router.push).not.toHaveBeenCalled();
  });

  it("não mostra o menu quando não há ação permitida", () => {
    render(<RowActions name="Maria" actions={[]} />);
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
    expect(screen.queryByRole("link")).not.toBeInTheDocument();
  });
});

describe("DataTable", () => {
  type Row = { id: string; name: string };
  const column = createColumnHelper<typeof features, Row>();
  const columns = [
    column.accessor("name", { header: "Nome", meta: { sort: "name" } }),
  ] as Column<Row>[];
  const meta: components["schemas"]["PageMeta"] = {
    page: 1,
    perPage: 20,
    total: 30,
    totalPages: 2,
  };

  it("ordena e pagina pela URL", async () => {
    const user = userEvent.setup();
    const onUrlUpdate = vi.fn<OnUrlUpdateFunction>();
    withUrl(
      <DataTable
        caption="Pessoas"
        columns={columns}
        data={[{ id: "1", name: "Maria" }]}
        meta={meta}
        empty="Nada aqui."
      />,
      onUrlUpdate,
    );
    const lastUrl = () => onUrlUpdate.mock.lastCall?.[0].queryString;
    expect(screen.getByRole("cell", { name: "Maria" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Nome" }));
    await waitFor(() => expect(lastUrl()).toBe("?sort=name"));
    expect(screen.getByRole("columnheader")).toHaveAttribute(
      "aria-sort",
      "ascending",
    );

    await user.click(screen.getByRole("button", { name: "Nome" }));
    await waitFor(() => expect(lastUrl()).toBe("?sort=-name"));

    await user.click(screen.getByRole("button", { name: "Próxima página" }));
    await waitFor(() => expect(lastUrl()).toBe("?sort=-name&page=2"));
    expect(
      screen.getByRole("button", { name: "Página anterior" }),
    ).toBeDisabled();
  });

  it("diz que a lista está vazia", () => {
    withUrl(
      <DataTable
        caption="Pessoas"
        columns={columns}
        data={[]}
        meta={{ ...meta, total: 0, totalPages: 0 }}
        empty="Nada aqui."
      />,
    );
    expect(screen.getByRole("cell", { name: "Nada aqui." })).toBeVisible();
  });
});

describe("SearchInput", () => {
  it("leva a busca à URL sem perder o foco nem o texto", async () => {
    const user = userEvent.setup();
    const onUrlUpdate = vi.fn<OnUrlUpdateFunction>();
    withUrl(<SearchInput />, onUrlUpdate);
    const field = screen.getByRole("searchbox", { name: "Buscar" });

    await user.type(field, "anel");
    await waitFor(() =>
      expect(onUrlUpdate.mock.lastCall?.[0].queryString).toBe("?q=anel"),
    );

    expect(screen.getByRole("searchbox")).toBe(field);
    expect(field).toHaveFocus();
    expect(field).toHaveValue("anel");
  });
});

describe("ResourceForm", () => {
  function Form({ result }: { result: MutationResult }) {
    const form = useForm({ defaultValues: { slug: "" } });
    return (
      <ResourceForm
        form={form}
        fields={["slug"]}
        action={async () => result}
        successMessage="Salvo."
        successHref={(id) => `/roles/${id}`}
        cancelHref="/roles"
      >
        <TextField
          label="Identificador"
          error={form.formState.errors.slug?.message}
          {...form.register("slug")}
        />
      </ResourceForm>
    );
  }

  async function submit(result: MutationResult) {
    const user = userEvent.setup();
    render(<Form result={result} />);
    await user.type(screen.getByLabelText("Identificador"), "vendas");
    await user.click(screen.getByRole("button", { name: "Salvar" }));
  }

  it("põe o erro da API no campo", async () => {
    await submit({
      ok: false,
      message: "Confira os campos.",
      fieldErrors: { slug: "Já existe." },
    });
    const field = screen.getByLabelText("Identificador");
    await waitFor(() =>
      expect(field).toHaveAccessibleDescription("Já existe."),
    );
    expect(field).toHaveFocus();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("mostra como aviso o erro que não é de campo", async () => {
    await submit({ ok: false, message: "Fora do ar.", fieldErrors: {} });
    expect(await screen.findByRole("alert")).toHaveTextContent("Fora do ar.");
  });

  it("vai aos detalhes depois de salvar", async () => {
    await submit({ ok: true, id: "9" });
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/roles/9"));
    expect(toast.success).toHaveBeenCalledWith("Salvo.");
  });
});
