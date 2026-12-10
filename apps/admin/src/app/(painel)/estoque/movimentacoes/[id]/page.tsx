import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import Link from "next/link";
import type { ReactNode } from "react";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import {
  movementStatusLabels,
  movementTypeLabels,
  reasonLabels,
  signed,
  variantLabel,
} from "@/features/stock/labels";
import { loadMovement } from "@/features/stock/load";
import { ReverseMovementButton } from "@/features/stock/reverse-button";
import { formatDateTime, formatMoney } from "@/lib/format";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Movimentação" };

const headers = [
  "Produto",
  "SKU",
  "Quantidade",
  "Custo unitário",
  "Saldo após",
];

export default async function MovementPage({
  params,
}: PageProps<"/estoque/movimentacoes/[id]">) {
  const { session, allowed } = await requirePermission("stock-movements.view");
  if (!allowed) return <Forbidden />;

  const movement = await loadMovement((await params).id);
  const link = (ref: { id: string; number: number }) => (
    <Link href={`/estoque/movimentacoes/${ref.id}`} className="text-link">
      Nº {ref.number}
    </Link>
  );

  const items: [string, ReactNode][] = [
    ["Tipo", movementTypeLabels[movement.type]],
    ["Motivo", reasonLabels[movement.reason]],
    ["Situação", movementStatusLabels[movement.status]],
    ["Data", formatDateTime(movement.occurredAt)],
    ["Registrada por", movement.createdByName],
    ["Registrada em", formatDateTime(movement.createdAt)],
    ["Fornecedor", movement.supplierName || "—"],
    ["Documento", movement.documentNumber || "—"],
  ];
  if (movement.reverses) {
    items.push(["Estorno da", link(movement.reverses)]);
  }
  if (movement.reversedBy) {
    items.push(["Estornada pela", link(movement.reversedBy)]);
  }

  return (
    <div className="mx-auto flex max-w-4xl flex-col gap-6">
      <PageHeader
        title={`Movimentação nº ${movement.number}`}
        crumbs={[
          { label: "Movimentações", href: "/estoque/movimentacoes" },
          { label: `Nº ${movement.number}` },
        ]}
        actions={
          <>
            {can(session, "stock-movements.update") ? (
              <Button asChild size="sm">
                <Link href={`/estoque/movimentacoes/${movement.id}/editar`}>
                  Editar observações
                </Link>
              </Button>
            ) : null}
            {can(session, "stock-movements.reverse") &&
            movement.status === "posted" &&
            !movement.reverses ? (
              <ReverseMovementButton
                id={movement.id}
                number={movement.number}
              />
            ) : null}
          </>
        }
      />
      <DetailsSection title="Dados" items={items} />
      <DetailsSection title="Itens">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-small">
            <thead className="text-muted-foreground">
              <tr>
                {headers.map((header) => (
                  <th
                    key={header}
                    scope="col"
                    className="py-1 pr-4 font-medium"
                  >
                    {header}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {movement.items.map((item) => (
                <tr key={item.variantId} className="border-t border-border">
                  <td className="py-2 pr-4">{variantLabel(item)}</td>
                  <td className="py-2 pr-4">{item.sku}</td>
                  <td className="py-2 pr-4">{signed(item.delta)}</td>
                  <td className="py-2 pr-4">
                    {item.unitCostCents === null
                      ? "—"
                      : formatMoney(item.unitCostCents)}
                  </td>
                  <td className="py-2">{item.balanceAfter}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </DetailsSection>
      {movement.notes ? (
        <DetailsSection title="Observações">
          <p className="text-small whitespace-pre-wrap">{movement.notes}</p>
        </DetailsSection>
      ) : null}
    </div>
  );
}
