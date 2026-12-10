import type { components } from "@perola-atelie/api-client";
import type { Metadata } from "next";
import Link from "next/link";
import type { ReactNode } from "react";
import { DetailsSection } from "@/components/resource/details";
import { ListFailure } from "@/components/resource/list-failure";
import { FlowChart } from "@/features/dashboard/flow-chart";
import {
  movementTypeLabels,
  reasonLabels,
  variantLabel,
} from "@/features/stock/labels";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import {
  formatDateTime,
  formatMoney,
  interestLabels,
  messageStatusLabels,
} from "@/lib/format";
import { can } from "@/lib/permissions";
import { requireSession, type Session } from "@/lib/session";

export const metadata: Metadata = { title: "Dashboard" };

type Dashboard = components["schemas"]["Dashboard"];

const periods = [7, 30, 90] as const;

export default async function DashboardPage({ searchParams }: PageProps<"/">) {
  const session = await requireSession();
  const canSee = can(session, "dashboard.view");
  const { days } = await searchParams;
  const period = periods.find((p) => String(p) === days) ?? 30;

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <header>
        <h1 className="text-3xl">Olá, {session.user.name.split(" ")[0]}!</h1>
        <p className="mt-1 text-muted-foreground">
          Este é o painel da Pérola Ateliê.
          {canSee ? " Os números podem ter até 30 segundos de atraso." : null}
        </p>
      </header>
      {canSee ? <Summary session={session} period={period} /> : null}
    </div>
  );
}

async function Summary({
  session,
  period,
}: {
  session: Session;
  period: (typeof periods)[number];
}) {
  const api = await getApi();
  const result = await call(() =>
    api.GET("/v1/admin/dashboard", { params: { query: { days: period } } }),
  );
  if (!result.ok) return <ListFailure failure={result.failure} href="/" />;
  return <Blocks data={result.data} session={session} />;
}

const itemClass =
  "flex flex-wrap items-baseline justify-between gap-x-3 border-t border-border py-2 first:border-0";

function Empty({ children }: { children: ReactNode }) {
  return <p className="text-small text-muted-foreground">{children}</p>;
}

/** Link só para quem pode abrir o destino; senão, o texto. */
function linkIf(allowed: boolean, href: string, children: ReactNode) {
  return allowed ? (
    <Link href={href} className="text-link">
      {children}
    </Link>
  ) : (
    <span>{children}</span>
  );
}

function Blocks({ data, session }: { data: Dashboard; session: Session }) {
  const { messages, products, stock, movements } = data;
  const tiles = [
    messages && {
      label: "Mensagens novas",
      value: messages.newCount,
      href: "/mensagens?status=new",
    },
    products && {
      label: "Produtos publicados",
      value: products.publishedCount,
      href: "/produtos?published=true",
    },
    stock && {
      label: "Itens abaixo do mínimo",
      value: stock.belowMinCount,
      href: "/estoque?belowMin=true",
    },
    stock && {
      label: "Valor em estoque",
      value: formatMoney(stock.totalValueCents),
      href: "/estoque",
    },
  ].filter((tile) => tile !== undefined);

  return (
    <>
      {tiles.length > 0 ? (
        <ul className="grid grid-cols-2 gap-4 lg:grid-cols-4">
          {tiles.map((tile) => (
            <li key={tile.label}>
              <Link
                href={tile.href}
                className="flex h-full flex-col gap-1 rounded-xl border border-border bg-card p-4 hover:border-input"
              >
                <span className="text-small text-muted-foreground">
                  {tile.label}
                </span>
                <span className="text-2xl font-semibold">{tile.value}</span>
              </Link>
            </li>
          ))}
        </ul>
      ) : null}

      {movements ? (
        <DetailsSection title="Entradas e saídas">
          <nav
            aria-label="Período do gráfico"
            className="flex gap-4 text-small"
          >
            {periods.map((p) => (
              <Link
                key={p}
                href={`/?days=${p}`}
                scroll={false}
                aria-current={p === data.days ? "true" : undefined}
                className={
                  p === data.days ? "font-semibold underline" : "text-link"
                }
              >
                {p} dias
              </Link>
            ))}
          </nav>
          <FlowChart days={movements.flow} />
        </DetailsSection>
      ) : null}

      <div className="grid gap-4 lg:grid-cols-2">
        {messages ? (
          <DetailsSection title="Últimas mensagens">
            {messages.latest.length === 0 ? (
              <Empty>Nenhuma mensagem ainda.</Empty>
            ) : (
              <ul className="text-small">
                {messages.latest.map((message) => (
                  <li key={message.id} className={itemClass}>
                    {linkIf(
                      can(session, "contact-messages.view"),
                      `/mensagens/${message.id}`,
                      message.name,
                    )}
                    <span className="text-muted-foreground">
                      {messageStatusLabels[message.status]} ·{" "}
                      {formatDateTime(message.createdAt)}
                    </span>
                    <span className="w-full text-muted-foreground">
                      {interestLabels[message.interest]}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </DetailsSection>
        ) : null}

        {movements ? (
          <DetailsSection title="Últimas movimentações">
            {movements.latest.length === 0 ? (
              <Empty>Nenhuma movimentação ainda.</Empty>
            ) : (
              <ul className="text-small">
                {movements.latest.map((movement) => (
                  <li key={movement.id} className={itemClass}>
                    {linkIf(
                      can(session, "stock-movements.view"),
                      `/estoque/movimentacoes/${movement.id}`,
                      `Nº ${movement.number} · ${movementTypeLabels[movement.type]}`,
                    )}
                    <span className="text-muted-foreground">
                      {formatDateTime(movement.occurredAt)}
                    </span>
                    <span className="w-full text-muted-foreground">
                      {reasonLabels[movement.reason]} · {movement.totalQuantity}{" "}
                      un.
                      {movement.status === "reversed" ? " · estornada" : ""}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </DetailsSection>
        ) : null}

        {stock ? (
          <DetailsSection title="Estoque baixo">
            {stock.belowMin.length === 0 ? (
              <Empty>Nenhum item abaixo do mínimo.</Empty>
            ) : (
              <ul className="text-small">
                {stock.belowMin.map((item) => (
                  <li key={item.variantId} className={itemClass}>
                    <Link
                      href={`/estoque/${item.variantId}`}
                      className="text-link"
                    >
                      {variantLabel(item)}
                    </Link>
                    <span className="text-muted-foreground">
                      {item.quantity} de {item.minStock}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </DetailsSection>
        ) : null}
      </div>
    </>
  );
}
