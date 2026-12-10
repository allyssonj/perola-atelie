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
import { SuppliersTable } from "@/features/suppliers/table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import {
  documentTypeLabels,
  optionsOf,
  recordStatusLabels,
  STATES,
} from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Fornecedores" };

export default async function SuppliersPage({
  searchParams,
}: PageProps<"/fornecedores">) {
  const { session, allowed } = await requirePermission("suppliers.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/suppliers">>(await searchParams, [
    "status",
    "state",
    "documentType",
  ]);
  const api = await getApi();
  const result = await call(() =>
    api.GET("/v1/admin/suppliers", { params: { query } }),
  );

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <PageHeader
        title="Fornecedores"
        description="De quem o ateliê compra material."
        actions={
          can(session, "suppliers.create") ? (
            <Button asChild size="sm">
              <Link href="/fornecedores/novo">Adicionar</Link>
            </Button>
          ) : null
        }
      />
      <ListState>
        <FilterBar names={["status", "state", "documentType"]}>
          <SearchInput />
          <FilterSelect
            name="status"
            label="Situação"
            options={optionsOf(recordStatusLabels)}
          />
          <FilterSelect
            name="state"
            label="UF"
            options={STATES.map((uf) => ({ value: uf, label: uf }))}
          />
          <FilterSelect
            name="documentType"
            label="CPF/CNPJ"
            options={optionsOf(documentTypeLabels)}
          />
        </FilterBar>
        {result.ok ? (
          <SuppliersTable
            data={result.data.data}
            meta={result.data.meta}
            can={{
              view: can(session, "suppliers.view"),
              update: can(session, "suppliers.update"),
              delete: can(session, "suppliers.delete"),
            }}
          />
        ) : (
          <ListFailure failure={result.failure} href="/fornecedores" />
        )}
      </ListState>
    </div>
  );
}
