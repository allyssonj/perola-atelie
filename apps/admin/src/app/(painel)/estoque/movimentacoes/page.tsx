import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import Link from "next/link";
import {
  FilterBar,
  FilterDateRange,
  FilterSelect,
  SearchInput,
} from "@/components/resource/filters";
import { Forbidden } from "@/components/resource/forbidden";
import { ListFailure } from "@/components/resource/list-failure";
import { ListState } from "@/components/resource/list-state";
import { PageHeader } from "@/components/resource/page-header";
import {
  movementKinds,
  movementStatusLabels,
  movementTypeLabels,
  reasonLabels,
} from "@/features/stock/labels";
import { loadMovementOptions } from "@/features/stock/load";
import { MovementsTable } from "@/features/stock/movements-table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { optionsOf } from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Movimentações" };

const filters = [
  "type",
  "reason",
  "status",
  "supplierId",
  "productId",
  "from",
  "to",
] as const;

export default async function MovementsPage({
  searchParams,
}: PageProps<"/estoque/movimentacoes">) {
  const { session, allowed } = await requirePermission("stock-movements.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/stock-movements">>(
    await searchParams,
    filters,
  );
  const api = await getApi();
  const [result, options] = await Promise.all([
    call(() => api.GET("/v1/admin/stock-movements", { params: { query } })),
    loadMovementOptions(),
  ]);
  const products = new Map(
    options.variants.map((v) => [v.productId, v.productName]),
  );

  return (
    <div className="mx-auto flex max-w-6xl flex-col gap-6">
      <PageHeader
        title="Movimentações"
        description="Entradas, saídas e ajustes do estoque."
        actions={Object.entries(movementKinds)
          .filter(([, kind]) => can(session, kind.permission))
          .map(([slug, kind]) => (
            <Button key={slug} asChild size="sm">
              <Link href={`/estoque/movimentacoes/nova/${slug}`}>
                {kind.title}
              </Link>
            </Button>
          ))}
      />
      <ListState>
        <FilterBar names={[...filters]}>
          <SearchInput label="Buscar nº, documento ou produto" />
          <FilterSelect
            name="type"
            label="Tipo"
            options={optionsOf(movementTypeLabels)}
          />
          <FilterSelect
            name="reason"
            label="Motivo"
            options={optionsOf(reasonLabels)}
          />
          <FilterSelect
            name="supplierId"
            label="Fornecedor"
            options={options.suppliers.map((s) => ({
              value: s.id,
              label: s.name,
            }))}
          />
          <FilterSelect
            name="productId"
            label="Produto"
            options={[...products].map(([value, label]) => ({ value, label }))}
          />
          <FilterDateRange />
          <FilterSelect
            name="status"
            label="Situação"
            options={optionsOf(movementStatusLabels)}
          />
        </FilterBar>
        {result.ok ? (
          <MovementsTable
            data={result.data.data}
            meta={result.data.meta}
            can={{
              view: can(session, "stock-movements.view"),
              update: can(session, "stock-movements.update"),
              reverse: can(session, "stock-movements.reverse"),
            }}
          />
        ) : (
          <ListFailure failure={result.failure} href="/estoque/movimentacoes" />
        )}
      </ListState>
    </div>
  );
}
