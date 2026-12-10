import type { components } from "@perola-atelie/api-client";

type Day = components["schemas"]["DashboardFlowDay"];

/** "2026-03-09" → "09/03", sem passar por Date para o fuso não mexer no dia. */
const shortDate = (date: string) => `${date.slice(8, 10)}/${date.slice(5, 7)}`;

const sum = (days: Day[], field: "entered" | "left") =>
  days.reduce((total, day) => total + day[field], 0);

/**
 * Entradas para cima e saídas para baixo da mesma linha, na mesma escala.
 * Cores validadas contra o fundo do card; o dourado tem contraste baixo, por
 * isso a tabela acompanha o gráfico.
 */
export function FlowChart({ days }: { days: Day[] }) {
  const max = Math.max(1, ...days.flatMap((d) => [d.entered, d.left]));
  const entered = sum(days, "entered");
  const left = sum(days, "left");
  const active = days.filter((d) => d.entered || d.left);
  const height = (value: number) => `${(value / max) * 100}%`;

  return (
    <figure className="flex flex-col gap-3">
      <figcaption className="flex flex-wrap items-center gap-x-4 gap-y-1 text-small">
        <span className="flex items-center gap-1.5">
          <span aria-hidden="true" className="size-3 rounded-sm bg-primary" />
          Entradas: {entered}
        </span>
        <span className="flex items-center gap-1.5">
          <span aria-hidden="true" className="size-3 rounded-sm bg-gold" />
          Saídas: {left}
        </span>
        <span className="text-muted-foreground">
          Unidades por dia, sem ajustes nem estornos. Maior barra: {max}.
        </span>
      </figcaption>

      <div
        role="img"
        aria-label={`Gráfico de entradas e saídas por dia: ${entered} entradas e ${left} saídas no período.`}
        className={`flex ${days.length > 60 ? "gap-px" : "gap-0.5"}`}
      >
        {days.map((day) => (
          <div
            key={day.date}
            title={`${shortDate(day.date)}: ${day.entered} entradas, ${day.left} saídas`}
            className="flex min-w-0 flex-1 flex-col hover:bg-muted"
          >
            <div className="flex h-24 items-end border-b border-input">
              <div
                className="w-full rounded-t-[4px] bg-primary"
                style={{ height: height(day.entered) }}
              />
            </div>
            <div className="flex h-24 items-start">
              <div
                className="w-full rounded-b-[4px] bg-gold"
                style={{ height: height(day.left) }}
              />
            </div>
          </div>
        ))}
      </div>
      <div
        aria-hidden="true"
        className="flex justify-between text-small text-muted-foreground"
      >
        <span>{shortDate(days[0]?.date ?? "")}</span>
        <span>{shortDate(days.at(-1)?.date ?? "")}</span>
      </div>

      {active.length === 0 ? (
        <p className="text-small text-muted-foreground">
          Nenhuma entrada ou saída no período.
        </p>
      ) : (
        <details className="text-small">
          <summary className="cursor-pointer text-link">Ver em tabela</summary>
          <table className="mt-2 w-full max-w-xs text-left">
            <caption className="sr-only">Entradas e saídas por dia</caption>
            <thead className="text-muted-foreground">
              <tr>
                <th scope="col" className="py-1 font-medium">
                  Dia
                </th>
                <th scope="col" className="py-1 font-medium">
                  Entradas
                </th>
                <th scope="col" className="py-1 font-medium">
                  Saídas
                </th>
              </tr>
            </thead>
            <tbody>
              {active.map((day) => (
                <tr key={day.date} className="border-t border-border">
                  <th scope="row" className="py-1 font-normal">
                    {shortDate(day.date)}
                  </th>
                  <td>{day.entered}</td>
                  <td>{day.left}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </details>
      )}
    </figure>
  );
}
