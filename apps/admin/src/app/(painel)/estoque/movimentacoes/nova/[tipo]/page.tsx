import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { type MovementKind, movementKinds } from "@/features/stock/labels";
import { loadMovementOptions } from "@/features/stock/load";
import { MovementForm } from "@/features/stock/movement-form";
import { todayISO } from "@/lib/format";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Nova movimentação" };

export default async function NewMovementPage({
  params,
}: PageProps<"/estoque/movimentacoes/nova/[tipo]">) {
  const { tipo } = await params;
  if (!Object.hasOwn(movementKinds, tipo)) notFound();
  const kind = tipo as MovementKind;
  const config = movementKinds[kind];

  const { allowed } = await requirePermission(config.permission);
  if (!allowed) return <Forbidden />;

  const options = await loadMovementOptions();

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title={config.title}
        crumbs={[
          { label: "Movimentações", href: "/estoque/movimentacoes" },
          { label: config.title },
        ]}
      />
      <MovementForm
        key={kind}
        kind={kind}
        today={todayISO()}
        options={options}
      />
    </div>
  );
}
