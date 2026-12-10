import type { Metadata } from "next";
import {
  FilterBar,
  FilterSelect,
  SearchInput,
} from "@/components/resource/filters";
import { Forbidden } from "@/components/resource/forbidden";
import { ListFailure } from "@/components/resource/list-failure";
import { ListState } from "@/components/resource/list-state";
import { PageHeader } from "@/components/resource/page-header";
import { PositionTable } from "@/features/stock/position-table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { formatMoney, optionsOf, yesNoLabels } from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Estoque" };

export default async function StockPage({
  searchParams,
}: PageProps<"/estoque">) {
  const { allowed } = await requirePermission("stock.view");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/stock">>(await searchParams, [
    "productId",
    "belowMin",
    "outOfStock",
  ]);
  const api = await getApi();
  const result = await call(() =>
    api.GET("/v1/admin/stock", { params: { query } }),
  );

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <PageHeader
        title="Posição de estoque"
        description={
          result.ok
            ? `Valor em estoque: ${formatMoney(result.data.totalValueCents)}`
            : "Saldo por variação."
        }
      />
      <ListState>
        <FilterBar names={["belowMin", "outOfStock"]}>
          <SearchInput label="Buscar produto ou SKU" />
          <FilterSelect
            name="belowMin"
            label="Abaixo do mínimo"
            options={optionsOf(yesNoLabels)}
          />
          <FilterSelect
            name="outOfStock"
            label="Zerado"
            options={optionsOf(yesNoLabels)}
          />
        </FilterBar>
        {result.ok ? (
          <PositionTable data={result.data.data} meta={result.data.meta} />
        ) : (
          <ListFailure failure={result.failure} href="/estoque" />
        )}
      </ListState>
    </div>
  );
}
