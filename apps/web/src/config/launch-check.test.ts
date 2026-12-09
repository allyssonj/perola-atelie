import { describe, expect, it } from "vitest";
import { findPendingLaunchItems } from "./launch-check";
import { siteConfig } from "./site";

const ready = {
  url: "https://www.exemplo.com.br",
  contact: {
    whatsapp: { number: "5593991234567", display: "(93) 99123-4567" },
    email: "contato@exemplo.com.br",
  },
  social: [
    {
      label: "Instagram",
      handle: "@exemplo",
      url: "https://www.instagram.com/exemplo",
    },
  ],
};

describe("findPendingLaunchItems", () => {
  it("não aponta nada quando os dados são reais", () => {
    expect(findPendingLaunchItems(ready)).toEqual([]);
  });

  it("aponta WhatsApp, e-mail, redes e URL provisórios", () => {
    const pending = findPendingLaunchItems({
      url: "http://localhost:3000",
      contact: {
        whatsapp: { number: "5593900000000", display: "(93) 90000-0000" },
        email: "contato@trocar.com.br",
      },
      social: [
        {
          label: "Instagram",
          handle: "@trocar",
          url: "https://www.instagram.com/trocar",
        },
      ],
    });

    expect(pending).toHaveLength(4);
    expect(pending.join(" ")).toMatch(/WhatsApp/);
    expect(pending.join(" ")).toMatch(/e-mail/);
    expect(pending.join(" ")).toMatch(/Instagram/);
    expect(pending.join(" ")).toMatch(/NEXT_PUBLIC_SITE_URL/);
  });

  it("reconhece os valores provisórios que estão hoje no siteConfig", () => {
    // Quando os dados reais entrarem, este teste deve ser atualizado para esperar [].
    expect(findPendingLaunchItems(siteConfig).length).toBeGreaterThan(0);
  });
});
