import type { Metadata } from "next";
import Link from "next/link";
import { AuthShell } from "@/components/auth/auth-shell";
import { SetPasswordForm } from "@/components/auth/set-password-form";
import { Alert } from "@/components/ui/alert";

export const metadata: Metadata = { title: "Redefinir senha" };

export default async function ResetPasswordPage({
  searchParams,
}: PageProps<"/redefinir-senha">) {
  const { token } = await searchParams;
  const value = typeof token === "string" ? token : "";

  return (
    <AuthShell
      title="Criar nova senha"
      description="Escolha uma senha nova. Você será desconectado de todos os aparelhos."
    >
      {value ? (
        <SetPasswordForm kind="reset" token={value} />
      ) : (
        <div className="flex flex-col gap-4">
          <Alert tone="error">
            Link incompleto. Peça um novo link de redefinição.
          </Alert>
          <Link href="/esqueci-a-senha" className="text-link">
            Pedir novo link
          </Link>
        </div>
      )}
    </AuthShell>
  );
}
