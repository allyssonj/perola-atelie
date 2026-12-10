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
import { UsersTable } from "@/features/users/table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { optionsOf, userStatusLabels } from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Usuários" };

const filters = ["status", "roleId", "twoFactor"] as const;

export default async function UsersPage({
  searchParams,
}: PageProps<"/usuarios">) {
  const { session, allowed } = await requirePermission("users.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/users">>(
    await searchParams,
    filters,
  );
  const api = await getApi();
  const [result, roles] = await Promise.all([
    call(() =>
      api.GET("/v1/admin/users", {
        params: { query },
      }),
    ),
    // shortcut: até 100 roles no filtro; passando disso, vira busca.
    call(() =>
      api.GET("/v1/admin/roles", { params: { query: { perPage: 100 } } }),
    ),
  ]);

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <PageHeader
        title="Usuários"
        description="Quem acessa o painel."
        actions={
          can(session, "users.create") ? (
            <Button asChild size="sm">
              <Link href="/usuarios/novo">Adicionar</Link>
            </Button>
          ) : null
        }
      />
      <ListState>
        <FilterBar names={[...filters]}>
          <SearchInput label="Buscar por nome ou e-mail" />
          <FilterSelect
            name="status"
            label="Situação"
            options={optionsOf(userStatusLabels)}
          />
          <FilterSelect
            name="roleId"
            label="Role"
            options={
              roles.ok
                ? roles.data.data.map((role) => ({
                    value: role.id,
                    label: role.label,
                  }))
                : []
            }
          />
          <FilterSelect
            name="twoFactor"
            label="2FA"
            options={[
              { value: "true", label: "Ligado" },
              { value: "false", label: "Desligado" },
            ]}
          />
        </FilterBar>
        {result.ok ? (
          <UsersTable
            data={result.data.data}
            meta={result.data.meta}
            currentUserId={session.user.id}
            can={{
              view: can(session, "users.view"),
              update: can(session, "users.update"),
              delete: can(session, "users.delete"),
              resetAccess: can(session, "users.reset-access"),
            }}
          />
        ) : (
          <ListFailure failure={result.failure} href="/usuarios" />
        )}
      </ListState>
    </div>
  );
}
