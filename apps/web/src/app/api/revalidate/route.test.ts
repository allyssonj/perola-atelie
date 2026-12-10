// @vitest-environment node
import { revalidateTag } from "next/cache";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { POST } from "./route";

const token = vi.hoisted(() => "0123456789abcdef0123456789abcdef");

vi.mock("next/cache", () => ({
  cacheLife: vi.fn(),
  cacheTag: vi.fn(),
  revalidateTag: vi.fn(),
}));
vi.mock("@/config/env", () => ({ env: { WEB_REVALIDATE_TOKEN: token } }));

const call = (authorization?: string) =>
  POST(
    new Request("http://site/api/revalidate", {
      method: "POST",
      headers: authorization ? { authorization } : {},
    }),
  );

describe("POST /api/revalidate", () => {
  beforeEach(() => vi.mocked(revalidateTag).mockClear());

  it("descarta o cache dos produtos com o segredo certo", () => {
    expect(call(`Bearer ${token}`).status).toBe(204);
    expect(revalidateTag).toHaveBeenCalledWith("products", { expire: 0 });
  });

  it.each([undefined, "Bearer outro", token])("recusa %j", (authorization) => {
    expect(call(authorization).status).toBe(401);
    expect(revalidateTag).not.toHaveBeenCalled();
  });
});
