import type { Metadata } from "next";
import Link from "next/link";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { ListState } from "@/components/resource/list-state";
import { PageHeader } from "@/components/resource/page-header";
import { variantLabel } from "@/features/stock/labels";
import { StatementTable } from "@/features/stock/statement-table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { formatMoney } from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { unwrap } from "@/lib/load";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Extrato" };

export default async function StockStatementPage({
  params,
  searchParams,
}: PageProps<"/estoque/[id]">) {
  const { session, allowed } = await requirePermission("stock.view");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const { page, perPage } = listQuery<ApiQuery<"/v1/admin/stock/{id}">>(
    await searchParams,
  );
  const api = await getApi();
  const { item, data, meta } = unwrap(
    await call(() =>
      api.GET("/v1/admin/stock/{id}", {
        params: { path: { id }, query: { page, perPage } },
      }),
    ),
  );

  return (
    <div className="mx-auto flex max-w-4xl flex-col gap-6">
      <PageHeader
        title={variantLabel(item)}
        crumbs={[{ label: "Estoque", href: "/estoque" }, { label: item.sku }]}
      />
      <DetailsSection
        title="Posição"
        items={[
          [
            "Produto",
            can(session, "products.view") ? (
              <Link
                key="produto"
                href={`/produtos/${item.productId}`}
                className="text-link"
              >
                {item.productName}
              </Link>
            ) : (
              item.productName
            ),
          ],
          ["SKU", item.sku],
          ["Saldo", item.quantity],
          ["Mínimo", item.minStock],
          [
            "Custo médio",
            item.avgCostCents === null ? "—" : formatMoney(item.avgCostCents),
          ],
          ["Valor em estoque", formatMoney(item.valueCents)],
        ]}
      />
      <ListState>
        <StatementTable
          data={data}
          meta={meta}
          canViewMovement={can(session, "stock-movements.view")}
        />
      </ListState>
    </div>
  );
}
