import type { Metadata } from "next";
import { AuthShell } from "@/components/auth/auth-shell";
import { SetPasswordForm } from "@/components/auth/set-password-form";
import { Alert } from "@/components/ui/alert";

export const metadata: Metadata = { title: "Aceitar convite" };

export default async function InvitePage({
  searchParams,
}: PageProps<"/convite">) {
  const { token } = await searchParams;
  const value = typeof token === "string" ? token : "";

  return (
    <AuthShell
      title="Bem-vinda ao painel"
      description="Defina a sua senha para ativar a conta. O convite vale por 72 horas."
    >
      {value ? (
        <SetPasswordForm kind="invite" token={value} />
      ) : (
        <Alert tone="error">
          Link incompleto. Abra o link que veio no e-mail do convite ou peça um
          novo a quem administra o painel.
        </Alert>
      )}
    </AuthShell>
  );
}
