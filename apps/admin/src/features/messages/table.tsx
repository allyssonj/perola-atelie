"use client";

import type { components } from "@perola-atelie/api-client";
import { Badge } from "@perola-atelie/ui/components/badge";
import { createColumnHelper } from "@tanstack/react-table";
import Link from "next/link";
import {
  type Column,
  DataTable,
  type features,
} from "@/components/resource/data-table";
import { type RowAction, RowActions } from "@/components/resource/row-actions";
import {
  formatDateTime,
  formatPhone,
  interestLabels,
  messageStatusLabels,
} from "@/lib/format";
import { deleteMessageAction, updateMessageAction } from "./actions";

type Message = components["schemas"]["ContactMessage"];
type Props = {
  data: Message[];
  meta: components["schemas"]["PageMeta"];
  can: { view: boolean; update: boolean; delete: boolean };
};

const column = createColumnHelper<typeof features, Message>();

function actionsFor(row: Message, can: Props["can"]): RowAction[] {
  const actions: RowAction[] = [];
  if (can.update) {
    for (const [status, label, done] of [
      [
        "answered",
        "Marcar como respondida",
        "Mensagem marcada como respondida.",
      ],
      ["archived", "Arquivar", "Mensagem arquivada."],
    ] as const) {
      if (row.status === status) continue;
      actions.push({
        label,
        successMessage: done,
        run: () => updateMessageAction(row.id, { status }),
      });
    }
  }
  if (can.delete) {
    actions.push({
      label: "Excluir",
      destructive: true,
      confirm: {
        title: "Excluir mensagem?",
        description: `A mensagem de ${row.name} será apagada de vez, sem como recuperar.`,
        confirmLabel: "Excluir",
        successMessage: "Mensagem excluída.",
        run: () => deleteMessageAction(row.id),
      },
    });
  }
  return actions;
}

export function MessagesTable({ data, meta, can }: Props) {
  const columns = [
    column.accessor("name", {
      header: "Nome",
      meta: { sort: "name" },
      cell: ({ row }) =>
        can.view ? (
          <Link href={`/mensagens/${row.original.id}`} className="text-link">
            {row.original.name}
          </Link>
        ) : (
          row.original.name
        ),
    }),
    column.accessor("phone", {
      header: "WhatsApp",
      cell: ({ row }) => formatPhone(row.original.phone),
    }),
    column.accessor("interest", {
      header: "Interesse",
      cell: ({ row }) => interestLabels[row.original.interest],
    }),
    column.accessor("status", {
      header: "Situação",
      meta: { sort: "status" },
      cell: ({ row }) => (
        <Badge tone={row.original.status === "new" ? "accent" : "neutral"}>
          {messageStatusLabels[row.original.status]}
        </Badge>
      ),
    }),
    column.accessor("createdAt", {
      header: "Recebida em",
      meta: { sort: "createdAt" },
      cell: ({ row }) => formatDateTime(row.original.createdAt),
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => (
        <RowActions
          name={row.original.name}
          viewHref={can.view ? `/mensagens/${row.original.id}` : undefined}
          actions={actionsFor(row.original, can)}
        />
      ),
    }),
  ] as Column<Message>[];

  return (
    <DataTable
      caption="Mensagens do site"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhuma mensagem encontrada."
    />
  );
}
