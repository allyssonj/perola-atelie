import { describe, expect, it } from "vitest";
import { cn } from "./utils";

describe("cn", () => {
  it("junta classes e ignora valores vazios", () => {
    expect(cn("a", false, undefined, "b")).toBe("a b");
  });

  it("resolve conflitos do Tailwind mantendo a última", () => {
    expect(cn("px-2", "px-4")).toBe("px-4");
  });

  it("não confunde os tamanhos de texto da marca com cor", () => {
    expect(cn("text-primary-foreground", "text-small")).toBe(
      "text-primary-foreground text-small",
    );
    expect(cn("text-base", "text-small")).toBe("text-small");
  });
});
