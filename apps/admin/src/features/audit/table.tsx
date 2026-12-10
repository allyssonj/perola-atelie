"use client";

import type { components } from "@perola-atelie/api-client";
import { createColumnHelper } from "@tanstack/react-table";
import {
  type Column,
  DataTable,
  type features,
} from "@/components/resource/data-table";
import { RowActions } from "@/components/resource/row-actions";
import {
  actionLabels,
  entityLabels,
  formatDateTime,
  labelOf,
} from "@/lib/format";

type Entry = components["schemas"]["AuditLog"];

const column = createColumnHelper<typeof features, Entry>();

export function AuditTable({
  data,
  meta,
  canView,
}: {
  data: Entry[];
  meta: components["schemas"]["PageMeta"];
  canView: boolean;
}) {
  const columns = [
    column.accessor("createdAt", {
      header: "Quando",
      meta: { sort: "createdAt" },
      cell: ({ row }) => formatDateTime(row.original.createdAt),
    }),
    column.accessor("actorName", {
      header: "Quem",
      cell: ({ row }) => row.original.actorName ?? "—",
    }),
    column.accessor("action", {
      header: "Ação",
      cell: ({ row }) => labelOf(actionLabels, row.original.action),
    }),
    column.accessor("entityType", {
      header: "Sobre",
      cell: ({ row }) => labelOf(entityLabels, row.original.entityType),
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => (
        <RowActions
          name={`${labelOf(actionLabels, row.original.action)} em ${formatDateTime(row.original.createdAt)}`}
          viewHref={canView ? `/auditoria/${row.original.id}` : undefined}
          actions={[]}
        />
      ),
    }),
  ] as Column<Entry>[];

  return (
    <DataTable
      caption="Registros de auditoria"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhum registro encontrado."
    />
  );
}
