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
import { AttributesTable } from "@/features/attributes/table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import {
  attributeTypeLabels,
  optionsOf,
  recordStatusLabels,
  yesNoLabels,
} from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Atributos" };

export default async function AttributesPage({
  searchParams,
}: PageProps<"/atributos">) {
  const { session, allowed } = await requirePermission("attributes.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/attributes">>(
    await searchParams,
    ["status", "inputType", "isVariant"],
  );
  const api = await getApi();
  const result = await call(() =>
    api.GET("/v1/admin/attributes", { params: { query } }),
  );

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <PageHeader
        title="Atributos"
        description="Características dos produtos, como cor, tamanho e material."
        actions={
          can(session, "attributes.create") ? (
            <Button asChild size="sm">
              <Link href="/atributos/novo">Adicionar</Link>
            </Button>
          ) : null
        }
      />
      <ListState>
        <FilterBar names={["status", "inputType", "isVariant"]}>
          <SearchInput />
          <FilterSelect
            name="inputType"
            label="Tipo"
            options={optionsOf(attributeTypeLabels)}
          />
          <FilterSelect
            name="isVariant"
            label="Gera variação"
            options={optionsOf(yesNoLabels)}
          />
          <FilterSelect
            name="status"
            label="Situação"
            options={optionsOf(recordStatusLabels)}
          />
        </FilterBar>
        {result.ok ? (
          <AttributesTable
            data={result.data.data}
            meta={result.data.meta}
            can={{
              view: can(session, "attributes.view"),
              update: can(session, "attributes.update"),
              delete: can(session, "attributes.delete"),
            }}
          />
        ) : (
          <ListFailure failure={result.failure} href="/atributos" />
        )}
      </ListState>
    </div>
  );
}
