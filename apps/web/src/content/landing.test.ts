import { describe, expect, it } from "vitest";
import * as landing from "./landing";
import { navigation } from "./navigation";

const allCopy = JSON.stringify(landing);

describe("copy da landing page", () => {
  it("não deixa texto provisório vazar para a página", () => {
    expect(allCopy).not.toMatch(/TROCAR|TODO|[Ll]orem ipsum/);
  });

  it("não usa os chavões que o guia de marca proíbe", () => {
    expect(allCopy).not.toMatch(
      /revolucion|incr[ií]vel|exclusiv|premium|de alta qualidade|experi[êe]ncia [úu]nica/i,
    );
  });

  it("só promete o que o ateliê confirmou sobre prazo e tamanho", () => {
    expect(landing.orderSection.deadline.description).toContain(
      "Até 6 peças ficam prontas em 2 dias",
    );
    expect(allCopy).toContain("15 cm");
    expect(allCopy).not.toMatch(/dias úteis|frete grátis|% off|desconto/i);
  });

  it("não repete pergunta no FAQ", () => {
    const questions = landing.faqSection.items.map((item) => item.question);
    expect(new Set(questions).size).toBe(questions.length);
  });

  it("tem quatro passos para pedir", () => {
    expect(landing.orderSection.steps).toHaveLength(4);
  });
});

describe("navegação", () => {
  it("aponta para âncoras da página inicial", () => {
    for (const item of navigation) {
      expect(item.href).toMatch(/^\/#[a-z-]+$/);
    }
  });
});
