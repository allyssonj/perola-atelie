import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { FlowChart } from "./flow-chart";

describe("FlowChart", () => {
  it("soma o período e põe na tabela só os dias com movimento", () => {
    render(
      <FlowChart
        days={[
          { date: "2026-03-08", entered: 0, left: 0 },
          { date: "2026-03-09", entered: 5, left: 2 },
          { date: "2026-03-10", entered: 3, left: 0 },
        ]}
      />,
    );

    expect(
      screen.getByRole("img", { name: /8 entradas e 2 saídas/ }),
    ).toBeInTheDocument();
    const rows = within(
      screen.getByRole("table", { hidden: true }),
    ).getAllByRole("rowheader", { hidden: true });
    expect(rows.map((row) => row.textContent)).toEqual(["09/03", "10/03"]);
  });

  it("avisa quando não houve movimento", () => {
    render(<FlowChart days={[{ date: "2026-03-08", entered: 0, left: 0 }]} />);
    expect(screen.getByText(/Nenhuma entrada ou saída/)).toBeInTheDocument();
  });
});
