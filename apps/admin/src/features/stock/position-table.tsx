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
import { RowActions } from "@/components/resource/row-actions";
import { formatMoney } from "@/lib/format";
import { variantLabel } from "./labels";

type Item = components["schemas"]["StockItem"];

const column = createColumnHelper<typeof features, Item>();

export function PositionTable({
  data,
  meta,
}: {
  data: Item[];
  meta: components["schemas"]["PageMeta"];
}) {
  const columns = [
    column.accessor("productName", {
      header: "Produto",
      meta: { sort: "product" },
      cell: ({ row }) => (
        <>
          <Link
            href={`/estoque/${row.original.variantId}`}
            className="text-link"
          >
            {variantLabel(row.original)}
          </Link>
          <span className="block text-muted-foreground">
            {row.original.sku}
            {row.original.status === "inactive" ? " · inativa" : ""}
          </span>
        </>
      ),
    }),
    column.accessor("quantity", {
      header: "Saldo",
      meta: { sort: "quantity" },
      cell: ({ row }) => (
        <span className="flex items-center gap-2">
          {row.original.quantity}
          {row.original.quantity === 0 ? (
            <Badge tone="danger">Zerado</Badge>
          ) : row.original.belowMin ? (
            <Badge tone="accent">Abaixo do mínimo</Badge>
          ) : null}
        </span>
      ),
    }),
    column.accessor("minStock", { header: "Mínimo" }),
    column.accessor("avgCostCents", {
      header: "Custo médio",
      cell: ({ row }) =>
        row.original.avgCostCents === null
          ? "—"
          : formatMoney(row.original.avgCostCents),
    }),
    column.accessor("valueCents", {
      header: "Valor em estoque",
      meta: { sort: "value" },
      cell: ({ row }) => formatMoney(row.original.valueCents),
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => (
        <RowActions
          name={variantLabel(row.original)}
          viewHref={`/estoque/${row.original.variantId}`}
          actions={[]}
        />
      ),
    }),
  ] as Column<Item>[];

  return (
    <DataTable
      caption="Posição de estoque"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhum item com controle de estoque encontrado."
    />
  );
}
