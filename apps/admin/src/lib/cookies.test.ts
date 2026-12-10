import { describe, expect, it } from "vitest";
import {
  CHALLENGE_COOKIE,
  CHALLENGE_TTL_SECONDS,
  challengeCookieOptions,
  SESSION_COOKIE,
  sessionCookieOptions,
} from "./cookies";

describe("cookies", () => {
  it("usam o prefixo __Host-", () => {
    expect(SESSION_COOKIE.startsWith("__Host-")).toBe(true);
    expect(CHALLENGE_COOKIE.startsWith("__Host-")).toBe(true);
  });

  it("o cookie de sessão é HttpOnly, Secure, Lax e vale até o fim da sessão", () => {
    const expiresAt = new Date("2026-12-17T12:00:00Z");

    expect(sessionCookieOptions(expiresAt)).toEqual({
      httpOnly: true,
      secure: true,
      sameSite: "lax",
      path: "/",
      expires: expiresAt,
    });
  });

  it("o cookie do desafio de 2FA dura 5 minutos", () => {
    expect(challengeCookieOptions()).toMatchObject({
      httpOnly: true,
      secure: true,
      sameSite: "lax",
      path: "/",
      maxAge: CHALLENGE_TTL_SECONDS,
    });
    expect(CHALLENGE_TTL_SECONDS).toBe(300);
  });
});
