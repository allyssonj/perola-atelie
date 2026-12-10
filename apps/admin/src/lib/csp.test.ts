import { describe, expect, it } from "vitest";
import { buildCsp } from "./csp";

describe("buildCsp", () => {
  it("amarra os scripts ao nonce e bloqueia o resto", () => {
    const csp = buildCsp("abc123", false);

    expect(csp).toContain("script-src 'self' 'nonce-abc123' 'strict-dynamic'");
    expect(csp).not.toContain("unsafe-eval");
    expect(csp).toContain("frame-ancestors 'none'");
    expect(csp).toContain("object-src 'none'");
    expect(csp).toContain("form-action 'self'");
    expect(csp).toContain("img-src 'self' data: blob:");
  });

  it("libera eval só em desenvolvimento", () => {
    expect(buildCsp("x", true)).toContain("'unsafe-eval'");
    expect(
      buildCsp("x", false, "midia.exemplo.com, http://localhost:8080/media"),
    ).toContain(
      "img-src 'self' data: blob: https://midia.exemplo.com http://localhost:8080",
    );
  });
});
