"use client";

import type { components } from "@perola-atelie/api-client";
import { createColumnHelper } from "@tanstack/react-table";
import {
  type Column,
  DataTable,
  type features,
} from "@/components/resource/data-table";
import { RowActions } from "@/components/resource/row-actions";

type Permission = components["schemas"]["Permission"];

const column = createColumnHelper<typeof features, Permission>();

export function PermissionsTable({
  data,
  meta,
  canView,
}: {
  data: Permission[];
  meta: components["schemas"]["PageMeta"];
  canView: boolean;
}) {
  const columns = [
    column.accessor("label", { header: "Nome", meta: { sort: "label" } }),
    column.accessor("slug", {
      header: "Identificador",
      meta: { sort: "slug" },
    }),
    column.accessor("module", { header: "Módulo", meta: { sort: "module" } }),
    column.accessor("superAdminOnly", {
      header: "Só super admin",
      cell: ({ row }) => (row.original.superAdminOnly ? "Sim" : "Não"),
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => (
        <RowActions
          name={row.original.label}
          viewHref={canView ? `/permissoes/${row.original.id}` : undefined}
          actions={[]}
        />
      ),
    }),
  ] as Column<Permission>[];

  return (
    <DataTable
      caption="Permissões"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhuma permissão encontrada."
    />
  );
}
