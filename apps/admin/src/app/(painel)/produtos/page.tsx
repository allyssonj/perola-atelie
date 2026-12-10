import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import Link from "next/link";
import {
  FilterBar,
  FilterSelect,
  SearchInput,
} from "@/components/resource/filters";
import { Forbidden } from "@/components/resource/forbidden";
import { ListFailure } from "@/components/resource/list-failure";
import { ListState } from "@/components/resource/list-state";
import { PageHeader } from "@/components/resource/page-header";
import { ProductsTable } from "@/features/products/table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import {
  optionsOf,
  productKindLabels,
  productStatusLabels,
  yesNoLabels,
} from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Produtos" };

const filters = [
  "status",
  "kind",
  "published",
  "trackStock",
  "lowStock",
] as const;

export default async function ProductsPage({
  searchParams,
}: PageProps<"/produtos">) {
  const { session, allowed } = await requirePermission("products.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/products">>(
    await searchParams,
    filters,
  );
  const api = await getApi();
  const result = await call(() =>
    api.GET("/v1/admin/products", { params: { query } }),
  );

  return (
    <div className="mx-auto flex max-w-6xl flex-col gap-6">
      <PageHeader
        title="Produtos"
        description="Catálogo do ateliê. Só os publicados aparecem no site."
        actions={
          can(session, "products.create") ? (
            <Button asChild size="sm">
              <Link href="/produtos/novo">Adicionar</Link>
            </Button>
          ) : null
        }
      />
      <ListState>
        <FilterBar names={[...filters]}>
          <SearchInput label="Buscar por nome ou SKU" />
          <FilterSelect
            name="status"
            label="Situação"
            options={optionsOf(productStatusLabels)}
          />
          <FilterSelect
            name="kind"
            label="Tipo"
            options={optionsOf(productKindLabels)}
          />
          <FilterSelect
            name="published"
            label="No site"
            options={optionsOf(yesNoLabels)}
          />
          <FilterSelect
            name="trackStock"
            label="Controla estoque"
            options={optionsOf(yesNoLabels)}
          />
          <FilterSelect
            name="lowStock"
            label="Estoque baixo"
            options={optionsOf(yesNoLabels)}
          />
        </FilterBar>
        {result.ok ? (
          <ProductsTable
            data={result.data.data}
            meta={result.data.meta}
            can={{
              view: can(session, "products.view"),
              update: can(session, "products.update"),
              delete: can(session, "products.delete"),
              publish: can(session, "products.publish"),
            }}
          />
        ) : (
          <ListFailure failure={result.failure} href="/produtos" />
        )}
      </ListState>
    </div>
  );
}
