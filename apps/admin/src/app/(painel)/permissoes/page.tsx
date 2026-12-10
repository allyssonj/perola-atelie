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
import { PermissionsTable } from "@/features/permissions/table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Permissões" };

export default async function PermissionsPage({
  searchParams,
}: PageProps<"/permissoes">) {
  const { session, allowed } = await requirePermission("permissions.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/permissions">>(
    await searchParams,
    ["module"],
  );
  const api = await getApi();
  const [result, all] = await Promise.all([
    call(() =>
      api.GET("/v1/admin/permissions", {
        params: { query },
      }),
    ),
    // Opções do filtro de módulo.
    call(() =>
      api.GET("/v1/admin/permissions", { params: { query: { perPage: 100 } } }),
    ),
  ]);
  const modules = all.ok
    ? [...new Set(all.data.data.map((permission) => permission.module))]
    : [];

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <PageHeader
        title="Permissões"
        description="O catálogo vem do sistema; aqui é só consulta."
      />
      <ListState>
        <FilterBar names={["module"]}>
          <SearchInput />
          <FilterSelect
            name="module"
            label="Módulo"
            options={modules.map((module) => ({
              value: module,
              label: module,
            }))}
          />
        </FilterBar>
        {result.ok ? (
          <PermissionsTable
            data={result.data.data}
            meta={result.data.meta}
            canView={can(session, "permissions.view")}
          />
        ) : (
          <ListFailure failure={result.failure} href="/permissoes" />
        )}
      </ListState>
    </div>
  );
}
