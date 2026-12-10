import type { Metadata } from "next";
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
import { AuditTable } from "@/features/audit/table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { actionLabels, entityLabels, optionsOf } from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Auditoria" };

const filters = ["actorId", "action", "entityType", "from", "to"] as const;

export default async function AuditPage({
  searchParams,
}: PageProps<"/auditoria">) {
  const { session, allowed } = await requirePermission("audit-logs.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/audit-logs">>(
    await searchParams,
    filters,
  );
  const api = await getApi();
  const [result, users] = await Promise.all([
    call(() =>
      api.GET("/v1/admin/audit-logs", {
        params: { query },
      }),
    ),
    // shortcut: até 100 pessoas no filtro; passando disso, vira busca.
    call(() =>
      api.GET("/v1/admin/users", { params: { query: { perPage: 100 } } }),
    ),
  ]);

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <PageHeader title="Auditoria" description="Quem fez o quê, e quando." />
      <ListState>
        <FilterBar names={[...filters]}>
          <SearchInput label="Buscar por pessoa ou ação" />
          <FilterSelect
            name="actorId"
            label="Usuário"
            options={
              users.ok
                ? users.data.data.map((user) => ({
                    value: user.id,
                    label: user.name,
                  }))
                : []
            }
          />
          <FilterSelect
            name="action"
            label="Ação"
            options={optionsOf(actionLabels)}
          />
          <FilterSelect
            name="entityType"
            label="Sobre"
            options={optionsOf(entityLabels)}
          />
          <FilterDateRange />
        </FilterBar>
        {result.ok ? (
          <AuditTable
            data={result.data.data}
            meta={result.data.meta}
            canView={can(session, "audit-logs.view")}
          />
        ) : (
          <ListFailure failure={result.failure} href="/auditoria" />
        )}
      </ListState>
    </div>
  );
}
