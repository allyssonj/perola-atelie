import type { Metadata } from "next";
import { AuthShell } from "@/components/auth/auth-shell";
import { LoginForm } from "@/components/auth/login-form";
import { redirectIfAuthenticated } from "@/lib/session";

export const metadata: Metadata = { title: "Entrar" };

export default async function LoginPage() {
  await redirectIfAuthenticated();

  return (
    <AuthShell
      title="Entrar"
      description="Acesso restrito à equipe. Não há cadastro: quem cria a sua conta é o convite por e-mail."
    >
      <LoginForm />
    </AuthShell>
  );
}
