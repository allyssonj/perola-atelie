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
  formatMoney,
  productKindLabels,
  productStatusLabels,
} from "@/lib/format";
import {
  deleteProductConfirmation,
  publicationConfirmation,
} from "./confirmations";

type Product = components["schemas"]["ProductSummary"];

const column = createColumnHelper<typeof features, Product>();

export function ProductsTable({
  data,
  meta,
  can,
}: {
  data: Product[];
  meta: components["schemas"]["PageMeta"];
  can: { view: boolean; update: boolean; delete: boolean; publish: boolean };
}) {
  const columns = [
    column.accessor("name", {
      header: "Nome",
      meta: { sort: "name" },
      cell: ({ row }) => {
        const { id, name, imageUrl } = row.original;
        return (
          <span className="flex items-center gap-3">
            {imageUrl ? (
              // biome-ignore lint/performance/noImgElement: miniatura do painel, sem otimizador
              <img
                src={imageUrl}
                alt=""
                className="size-10 rounded-lg object-cover"
              />
            ) : (
              <span
                aria-hidden="true"
                className="size-10 rounded-lg bg-muted"
              />
            )}
            {can.view ? (
              <Link href={`/produtos/${id}`} className="text-link">
                {name}
              </Link>
            ) : (
              name
            )}
          </span>
        );
      },
    }),
    column.accessor("kind", {
      header: "Tipo",
      cell: ({ row }) => productKindLabels[row.original.kind],
    }),
    column.accessor("priceCents", {
      header: "Preço",
      cell: ({ row }) => formatMoney(row.original.priceCents),
    }),
    column.accessor("stockQuantity", {
      header: "Estoque",
      cell: ({ row }) => {
        const product = row.original;
        if (!product.trackStock) return "Não controla";
        return (
          <span className="flex items-center gap-2">
            {product.stockQuantity}
            {product.lowStock ? <Badge tone="danger">Baixo</Badge> : null}
          </span>
        );
      },
    }),
    column.accessor("status", {
      header: "Situação",
      cell: ({ row }) => (
        <Badge tone={row.original.status === "active" ? "success" : "neutral"}>
          {productStatusLabels[row.original.status]}
        </Badge>
      ),
    }),
    column.accessor("published", {
      header: "No site",
      cell: ({ row }) =>
        row.original.published ? <Badge tone="accent">Publicado</Badge> : "Não",
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Ações</span>,
      cell: ({ row }) => {
        const product = row.original;
        const actions: RowAction[] = [];
        if (can.update) {
          actions.push({
            label: "Editar",
            href: `/produtos/${product.id}/editar`,
          });
        }
        if (can.publish) {
          actions.push({
            label: product.published ? "Tirar do site" : "Publicar no site",
            confirm: publicationConfirmation(product),
          });
        }
        if (can.delete) {
          actions.push({
            label: "Excluir",
            destructive: true,
            confirm: deleteProductConfirmation(product),
          });
        }
        return (
          <RowActions
            name={product.name}
            viewHref={can.view ? `/produtos/${product.id}` : undefined}
            actions={actions}
          />
        );
      },
    }),
  ] as Column<Product>[];

  return (
    <DataTable
      caption="Produtos"
      columns={columns}
      data={data}
      meta={meta}
      empty="Nenhum produto encontrado."
    />
  );
}
