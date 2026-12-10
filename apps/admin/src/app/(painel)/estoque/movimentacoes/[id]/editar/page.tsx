import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { loadMovement } from "@/features/stock/load";
import { NotesForm } from "@/features/stock/notes-form";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Editar observações" };

export default async function EditMovementPage({
  params,
}: PageProps<"/estoque/movimentacoes/[id]/editar">) {
  const { allowed } = await requirePermission("stock-movements.update");
  if (!allowed) return <Forbidden />;

  const movement = await loadMovement((await params).id);

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Editar observações"
        crumbs={[
          { label: "Movimentações", href: "/estoque/movimentacoes" },
          {
            label: `Nº ${movement.number}`,
            href: `/estoque/movimentacoes/${movement.id}`,
          },
          { label: "Editar" },
        ]}
      />
      <NotesForm id={movement.id} notes={movement.notes} />
    </div>
  );
}
