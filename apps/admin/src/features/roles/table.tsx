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
import { roleStatusLabels } from "@/lib/format";
import { deleteRoleConfirmation } from "./confirmations";

type Role = components["schemas"]["RoleSummary"];

const column = createColumnHelper<typeof features, Role>();

export function RolesTable({
  data,
  meta,
  can,
}: {
  data: Role[];
  meta: components["schemas"]["PageMeta"];
  can: { view: boolean; update: boolean; delete: boolean };
}) {
  const columns = [
    column.accessor("label", {
      header: "Nome",
      meta: { sort: "label" },
      cell: ({ row }) =>
        can.view ? (
          <Link href={`/roles/${row.original.id}`} className="text-link">
            {row.original.label}
          </Link>
        ) : (
          row.original.label
        ),
    }),
    column.accessor("slug", { header: "Identificador" }),
    column.accessor("status", {
      header: "Situação",
      cell: ({ row }) => (
        <Badge tone={row.original.status === "active" ? "success" : "danger"}>
          {roleStatusLabels[row.original.status]}
        </Badge>
      ),
    }),
    column.accessor("userCount", { header: "Usuários" }),
    column.accessor("permissionCount", {
      header: "Permissões",
      cell: ({ row }) =>
        row.original.slug === "super-admin"
          ? "Todas"
          : row.original.permissionCount,
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => {
        const role = row.original;
        const actions: RowAction[] = [];
        if (can.update && role.slug !== "super-admin") {
          actions.push({ label: "Editar", href: `/roles/${role.id}/editar` });
        }
        if (can.delete && !role.isSystem) {
          actions.push({
            label: "Excluir",
            destructive: true,
            confirm: deleteRoleConfirmation(role),
          });
        }
        return (
          <RowActions
            name={role.label}
            viewHref={can.view ? `/roles/${role.id}` : undefined}
            actions={actions}
          />
        );
      },
    }),
  ] as Column<Role>[];

  return (
    <DataTable
      caption="Roles"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhuma role encontrada."
    />
  );
}
