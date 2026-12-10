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
import { MessagesTable } from "@/features/messages/table";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { interestLabels, messageStatusLabels, optionsOf } from "@/lib/format";
import { type ApiQuery, listQuery } from "@/lib/list-params";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Mensagens" };

const filters = ["status", "interest", "from", "to"] as const;

export default async function MessagesPage({
  searchParams,
}: PageProps<"/mensagens">) {
  const { session, allowed } = await requirePermission("contact-messages.list");
  if (!allowed) return <Forbidden />;

  const query = listQuery<ApiQuery<"/v1/admin/contact-messages">>(
    await searchParams,
    filters,
  );
  const api = await getApi();
  const result = await call(() =>
    api.GET("/v1/admin/contact-messages", {
      params: { query },
    }),
  );

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <PageHeader
        title="Mensagens"
        description="O que chegou pelo formulário do site."
      />
      <ListState>
        <FilterBar names={[...filters]}>
          <SearchInput label="Buscar por nome, contato ou texto" />
          <FilterSelect
            name="status"
            label="Situação"
            options={optionsOf(messageStatusLabels)}
          />
          <FilterSelect
            name="interest"
            label="Interesse"
            options={optionsOf(interestLabels)}
          />
          <FilterDateRange />
        </FilterBar>
        {result.ok ? (
          <MessagesTable
            data={result.data.data}
            meta={result.data.meta}
            can={{
              view: can(session, "contact-messages.view"),
              update: can(session, "contact-messages.update"),
              delete: can(session, "contact-messages.delete"),
            }}
          />
        ) : (
          <ListFailure failure={result.failure} href="/mensagens" />
        )}
      </ListState>
    </div>
  );
}
