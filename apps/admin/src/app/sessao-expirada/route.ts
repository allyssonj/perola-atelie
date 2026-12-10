import { NextResponse } from "next/server";
import { CHALLENGE_COOKIE, SESSION_COOKIE } from "@/lib/cookies";

/**
 * Apaga o cookie de uma sessão que a API não reconhece mais (expirou ou foi
 * encerrada) e manda para a entrada. Server Components não podem gravar cookies,
 * então eles redirecionam para cá.
 */
export function GET() {
  // Redirecionamento relativo: funciona atrás de proxy, sem depender do host interno.
  const response = new NextResponse(null, {
    status: 303,
    headers: { Location: "/entrar" },
  });
  for (const name of [SESSION_COOKIE, CHALLENGE_COOKIE]) {
    response.cookies.set(name, "", {
      httpOnly: true,
      secure: true,
      sameSite: "lax",
      path: "/",
      maxAge: 0,
    });
  }
  return response;
}
