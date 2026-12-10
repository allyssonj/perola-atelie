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
import { RolesTable } from "@/features/roles/table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { optionsOf, roleStatusLabels } from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Roles" };

export default async function RolesPage({ searchParams }: PageProps<"/roles">) {
  const { session, allowed } = await requirePermission("roles.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/roles">>(await searchParams, [
    "status",
  ]);
  const api = await getApi();
  const result = await call(() =>
    api.GET("/v1/admin/roles", {
      params: { query },
    }),
  );

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <PageHeader
        title="Roles"
        description="Grupos de permissões atribuídos às pessoas."
        actions={
          can(session, "roles.create") ? (
            <Button asChild size="sm">
              <Link href="/roles/novo">Adicionar</Link>
            </Button>
          ) : null
        }
      />
      <ListState>
        <FilterBar names={["status"]}>
          <SearchInput />
          <FilterSelect
            name="status"
            label="Situação"
            options={optionsOf(roleStatusLabels)}
          />
        </FilterBar>
        {result.ok ? (
          <RolesTable
            data={result.data.data}
            meta={result.data.meta}
            can={{
              view: can(session, "roles.view"),
              update: can(session, "roles.update"),
              delete: can(session, "roles.delete"),
            }}
          />
        ) : (
          <ListFailure failure={result.failure} href="/roles" />
        )}
      </ListState>
    </div>
  );
}
