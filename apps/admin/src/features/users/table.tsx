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
import { formatDateTime, userStatusLabels } from "@/lib/format";
import { type UserPowers, userConfirmations } from "./confirmations";

type User = components["schemas"]["UserSummary"];

const column = createColumnHelper<typeof features, User>();
const statusTone = {
  active: "success",
  pending: "accent",
  inactive: "danger",
} as const;

export function UsersTable({
  data,
  meta,
  can,
  currentUserId,
}: {
  data: User[];
  meta: components["schemas"]["PageMeta"];
  can: UserPowers & { view: boolean; update: boolean };
  currentUserId: string;
}) {
  const columns = [
    column.accessor("name", {
      header: "Nome",
      meta: { sort: "name" },
      cell: ({ row }) =>
        can.view ? (
          <Link href={`/usuarios/${row.original.id}`} className="text-link">
            {row.original.name}
          </Link>
        ) : (
          row.original.name
        ),
    }),
    column.accessor("email", { header: "E-mail", meta: { sort: "email" } }),
    column.display({
      id: "roles",
      header: "Roles",
      cell: ({ row }) =>
        row.original.roles.map((role) => role.label).join(", ") || "—",
    }),
    column.accessor("status", {
      header: "Situação",
      cell: ({ row }) => (
        <Badge tone={statusTone[row.original.status]}>
          {userStatusLabels[row.original.status]}
        </Badge>
      ),
    }),
    column.accessor("twoFactorEnabled", {
      header: "2FA",
      cell: ({ row }) => (row.original.twoFactorEnabled ? "Sim" : "Não"),
    }),
    column.accessor("lastLoginAt", {
      header: "Último acesso",
      meta: { sort: "lastLoginAt" },
      cell: ({ row }) => formatDateTime(row.original.lastLoginAt),
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => {
        const user = row.original;
        const actions: RowAction[] = [
          ...(can.update
            ? [{ label: "Editar", href: `/usuarios/${user.id}/editar` }]
            : []),
          ...userConfirmations(user, can, user.id === currentUserId),
        ];
        return (
          <RowActions
            name={user.name}
            viewHref={can.view ? `/usuarios/${user.id}` : undefined}
            actions={actions}
          />
        );
      },
    }),
  ] as Column<User>[];

  return (
    <DataTable
      caption="Usuários do painel"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhum usuário encontrado."
    />
  );
}
