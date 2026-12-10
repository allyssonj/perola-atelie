import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@perola-atelie/ui/components/table";
import type { Metadata } from "next";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import {
  actionLabels,
  entityLabels,
  fieldLabels,
  formatDateTime,
  labelOf,
} from "@/lib/format";
import { unwrap } from "@/lib/load";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Registro de auditoria" };

function show(value: unknown): string {
  if (value === null || value === undefined || value === "") return "—";
  if (typeof value === "boolean") return value ? "Sim" : "Não";
  if (Array.isArray(value)) return value.join(", ") || "—";
  return String(value);
}

export default async function AuditEntryPage({
  params,
}: PageProps<"/auditoria/[id]">) {
  const { allowed } = await requirePermission("audit-logs.view");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const api = await getApi();
  const entry = unwrap(
    await call(() =>
      api.GET("/v1/admin/audit-logs/{id}", { params: { path: { id } } }),
    ),
  );
  const changes = Object.entries(
    (entry.changes ?? {}) as Record<string, { from?: unknown; to?: unknown }>,
  );
  const title = labelOf(actionLabels, entry.action);

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title={title}
        crumbs={[{ label: "Auditoria", href: "/auditoria" }, { label: title }]}
      />
      <DetailsSection
        title="Dados"
        items={[
          ["Quando", formatDateTime(entry.createdAt)],
          ["Quem", entry.actorName ?? "—"],
          ["Ação", entry.action],
          ["Sobre", labelOf(entityLabels, entry.entityType)],
          ["ID do registro", entry.entityId ?? "—"],
          ["IP", entry.ip ?? "—"],
          ["Navegador", entry.userAgent ?? "—"],
          ["Requisição", entry.requestId ?? "—"],
        ]}
      />
      {changes.length > 0 ? (
        <DetailsSection title="O que mudou">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Campo</TableHead>
                <TableHead>Antes</TableHead>
                <TableHead>Depois</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {changes.map(([field, change]) => (
                <TableRow key={field}>
                  <TableCell>{labelOf(fieldLabels, field)}</TableCell>
                  <TableCell>{show(change.from)}</TableCell>
                  <TableCell>{show(change.to)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </DetailsSection>
      ) : null}
    </div>
  );
}
