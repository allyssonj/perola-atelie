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
import { attributeTypeLabels, recordStatusLabels } from "@/lib/format";
import { deleteAttributeConfirmation } from "./confirmations";

type Attribute = components["schemas"]["AttributeSummary"];

const column = createColumnHelper<typeof features, Attribute>();

export function AttributesTable({
  data,
  meta,
  can,
}: {
  data: Attribute[];
  meta: components["schemas"]["PageMeta"];
  can: { view: boolean; update: boolean; delete: boolean };
}) {
  const columns = [
    column.accessor("name", {
      header: "Nome",
      meta: { sort: "name" },
      cell: ({ row }) =>
        can.view ? (
          <Link href={`/atributos/${row.original.id}`} className="text-link">
            {row.original.name}
          </Link>
        ) : (
          row.original.name
        ),
    }),
    column.accessor("inputType", {
      header: "Tipo",
      cell: ({ row }) => attributeTypeLabels[row.original.inputType],
    }),
    column.accessor("isVariant", {
      header: "Gera variação",
      cell: ({ row }) => (row.original.isVariant ? "Sim" : "Não"),
    }),
    column.accessor("optionCount", { header: "Opções" }),
    column.accessor("position", {
      header: "Ordem",
      meta: { sort: "position" },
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
        const attribute = row.original;
        const actions: RowAction[] = [];
        if (can.update) {
          actions.push({
            label: "Editar",
            href: `/atributos/${attribute.id}/editar`,
          });
        }
        if (can.delete) {
          actions.push({
            label: "Excluir",
            destructive: true,
            confirm: deleteAttributeConfirmation(attribute),
          });
        }
        return (
          <RowActions
            name={attribute.name}
            viewHref={can.view ? `/atributos/${attribute.id}` : undefined}
            actions={actions}
          />
        );
      },
    }),
  ] as Column<Attribute>[];

  return (
    <DataTable
      caption="Atributos"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhum atributo encontrado."
    />
  );
}
