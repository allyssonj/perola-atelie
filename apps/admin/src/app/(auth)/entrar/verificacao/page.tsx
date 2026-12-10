import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { AuthShell } from "@/components/auth/auth-shell";
import { TwoFactorLoginForm } from "@/components/auth/two-factor-login-form";
import { nextSessionCookies } from "@/lib/cookies";
import { redirectIfAuthenticated } from "@/lib/session";

export const metadata: Metadata = { title: "Verificação em duas etapas" };

export default async function TwoFactorLoginPage() {
  await redirectIfAuthenticated();
  // Sem desafio em andamento (expirou ou nunca houve) volta para o começo.
  if (!(await nextSessionCookies()).getChallenge()) redirect("/entrar");

  return (
    <AuthShell
      title="Verificação em duas etapas"
      description="Digite o código do aplicativo autenticador. Perdeu o celular? Use um dos seus códigos de recuperação."
      footer={
        <Link href="/entrar" className="text-link">
          Voltar
        </Link>
      }
    >
      <TwoFactorLoginForm />
    </AuthShell>
  );
}
