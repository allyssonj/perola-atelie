"use client";

import type { components } from "@perola-atelie/api-client";
import { createColumnHelper } from "@tanstack/react-table";
import Link from "next/link";
import {
  type Column,
  DataTable,
  type features,
} from "@/components/resource/data-table";
import { formatDateTime } from "@/lib/format";
import { movementTypeLabels, reasonLabels, signed } from "./labels";

type Entry = components["schemas"]["StockStatementEntry"];

const column = createColumnHelper<typeof features, Entry>();

export function StatementTable({
  data,
  meta,
  canViewMovement,
}: {
  data: Entry[];
  meta: components["schemas"]["PageMeta"];
  canViewMovement: boolean;
}) {
  const columns = [
    column.accessor("occurredAt", {
      header: "Data",
      cell: ({ row }) => formatDateTime(row.original.occurredAt),
    }),
    column.accessor("number", {
      header: "Movimentação",
      cell: ({ row }) =>
        canViewMovement ? (
          <Link
            href={`/estoque/movimentacoes/${row.original.movementId}`}
            className="text-link"
          >
            Nº {row.original.number}
          </Link>
        ) : (
          `Nº ${row.original.number}`
        ),
    }),
    column.accessor("type", {
      header: "Tipo",
      cell: ({ row }) => {
        const entry = row.original;
        const note = entry.isReversal
          ? " (estorno)"
          : entry.reversed
            ? " (estornada)"
            : "";
        return `${movementTypeLabels[entry.type]} · ${reasonLabels[entry.reason]}${note}`;
      },
    }),
    column.accessor("delta", {
      header: "Quantidade",
      cell: ({ row }) => signed(row.original.delta),
    }),
    column.accessor("balanceAfter", { header: "Saldo" }),
  ] as Column<Entry>[];

  return (
    <DataTable
      caption="Extrato"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhuma movimentação ainda."
    />
  );
}
