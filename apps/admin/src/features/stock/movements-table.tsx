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
import { formatDateTime } from "@/lib/format";
import { reverseMovementConfirmation } from "./confirmations";
import {
  movementStatusLabels,
  movementTypeLabels,
  reasonLabels,
} from "./labels";

type Movement = components["schemas"]["MovementSummary"];

const column = createColumnHelper<typeof features, Movement>();

export function MovementsTable({
  data,
  meta,
  can,
}: {
  data: Movement[];
  meta: components["schemas"]["PageMeta"];
  can: { view: boolean; update: boolean; reverse: boolean };
}) {
  const columns = [
    column.accessor("number", {
      header: "Nº",
      meta: { sort: "number" },
      cell: ({ row }) =>
        can.view ? (
          <Link
            href={`/estoque/movimentacoes/${row.original.id}`}
            className="text-link"
          >
            {row.original.number}
          </Link>
        ) : (
          row.original.number
        ),
    }),
    column.accessor("occurredAt", {
      header: "Data",
      meta: { sort: "occurredAt" },
      cell: ({ row }) => formatDateTime(row.original.occurredAt),
    }),
    column.accessor("type", {
      header: "Tipo",
      cell: ({ row }) => (
        <>
          {movementTypeLabels[row.original.type]}
          <span className="block text-muted-foreground">
            {reasonLabels[row.original.reason]}
          </span>
        </>
      ),
    }),
    column.accessor("supplierName", { header: "Fornecedor" }),
    column.accessor("totalQuantity", {
      header: "Quantidade",
      cell: ({ row }) =>
        `${row.original.totalQuantity} em ${row.original.itemCount} ${row.original.itemCount === 1 ? "item" : "itens"}`,
    }),
    column.accessor("createdByName", { header: "Quem" }),
    column.accessor("status", {
      header: "Situação",
      cell: ({ row }) =>
        row.original.reversesNumber ? (
          <Badge tone="accent">Estorno da {row.original.reversesNumber}</Badge>
        ) : (
          <Badge tone={row.original.status === "posted" ? "success" : "danger"}>
            {movementStatusLabels[row.original.status]}
          </Badge>
        ),
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => {
        const movement = row.original;
        const actions: RowAction[] = [];
        if (can.update) {
          actions.push({
            label: "Editar observações",
            href: `/estoque/movimentacoes/${movement.id}/editar`,
          });
        }
        if (
          can.reverse &&
          movement.status === "posted" &&
          !movement.reversesNumber
        ) {
          actions.push({
            label: "Estornar",
            destructive: true,
            confirm: reverseMovementConfirmation(movement),
          });
        }
        return (
          <RowActions
            name={`movimentação ${movement.number}`}
            viewHref={
              can.view ? `/estoque/movimentacoes/${movement.id}` : undefined
            }
            actions={actions}
          />
        );
      },
    }),
  ] as Column<Movement>[];

  return (
    <DataTable
      caption="Movimentações de estoque"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhuma movimentação encontrada."
    />
  );
}
