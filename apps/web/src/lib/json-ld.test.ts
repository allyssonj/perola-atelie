import { describe, expect, it } from "vitest";
import { serializeJsonLd } from "./json-ld";

describe("serializeJsonLd", () => {
  it("escapa < para um valor não conseguir fechar a tag <script>", () => {
    const output = serializeJsonLd({
      name: "</script><script>alert(1)</script>",
    });

    expect(output).not.toContain("<");
    expect(JSON.parse(output).name).toBe("</script><script>alert(1)</script>");
  });
});
