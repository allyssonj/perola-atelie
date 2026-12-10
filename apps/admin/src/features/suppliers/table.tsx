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
import { formatDocument, formatPhone, recordStatusLabels } from "@/lib/format";
import { deleteSupplierConfirmation } from "./confirmations";

type Supplier = components["schemas"]["SupplierSummary"];

const column = createColumnHelper<typeof features, Supplier>();

export function SuppliersTable({
  data,
  meta,
  can,
}: {
  data: Supplier[];
  meta: components["schemas"]["PageMeta"];
  can: { view: boolean; update: boolean; delete: boolean };
}) {
  const columns = [
    column.accessor("legalName", {
      header: "Nome",
      meta: { sort: "legalName" },
      cell: ({ row }) => (
        <>
          {can.view ? (
            <Link
              href={`/fornecedores/${row.original.id}`}
              className="text-link"
            >
              {row.original.legalName}
            </Link>
          ) : (
            row.original.legalName
          )}
          {row.original.tradeName ? (
            <span className="block text-muted-foreground">
              {row.original.tradeName}
            </span>
          ) : null}
        </>
      ),
    }),
    column.accessor("document", {
      header: "CPF/CNPJ",
      cell: ({ row }) => formatDocument(row.original.document),
    }),
    column.accessor("phone", {
      header: "Contato",
      cell: ({ row }) => (
        <>
          {row.original.contactName}
          {row.original.phone ? (
            <span className="block">{formatPhone(row.original.phone)}</span>
          ) : null}
        </>
      ),
    }),
    column.accessor("city", {
      header: "Cidade",
      cell: ({ row }) =>
        [row.original.city, row.original.state].filter(Boolean).join("/"),
    }),
    column.accessor("status", {
      header: "Situação",
      cell: ({ row }) => (
        <Badge tone={row.original.status === "active" ? "success" : "danger"}>
          {recordStatusLabels[row.original.status]}
        </Badge>
      ),
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => {
        const supplier = row.original;
        const actions: RowAction[] = [];
        if (can.update) {
          actions.push({
            label: "Editar",
            href: `/fornecedores/${supplier.id}/editar`,
          });
        }
        if (can.delete) {
          actions.push({
            label: "Excluir",
            destructive: true,
            confirm: deleteSupplierConfirmation(supplier),
          });
        }
        return (
          <RowActions
            name={supplier.legalName}
            viewHref={can.view ? `/fornecedores/${supplier.id}` : undefined}
            actions={actions}
          />
        );
      },
    }),
  ] as Column<Supplier>[];

  return (
    <DataTable
      caption="Fornecedores"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhum fornecedor encontrado."
    />
  );
}
