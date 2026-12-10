import type { Metadata } from "next";
import Link from "next/link";
import { ChangePasswordForm } from "@/components/account/change-password-form";
import { SessionsList } from "@/components/account/sessions-list";
import { Alert } from "@/components/ui/alert";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { requireSession } from "@/lib/session";

export const metadata: Metadata = { title: "Minha conta" };

export default async function AccountPage() {
  const { user } = await requireSession();

  const api = await getApi();
  const sessions = await call(() => api.GET("/v1/auth/me/sessions"));

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-10">
      <header>
        <h1 className="text-3xl">Minha conta</h1>
      </header>

      <section aria-labelledby="profile-title" className="flex flex-col gap-3">
        <h2 id="profile-title" className="text-xl">
          Seus dados
        </h2>
        <dl className="grid gap-x-6 gap-y-2 text-small sm:grid-cols-[8rem_1fr]">
          <dt className="text-muted-foreground">Nome</dt>
          <dd className="font-medium">{user.name}</dd>
          <dt className="text-muted-foreground">E-mail</dt>
          <dd className="font-medium">{user.email}</dd>
        </dl>
      </section>

      <section aria-labelledby="password-title" className="flex flex-col gap-3">
        <h2 id="password-title" className="text-xl">
          Senha
        </h2>
        <ChangePasswordForm />
      </section>

      <section
        aria-labelledby="twofactor-title"
        className="flex flex-col gap-3"
      >
        <h2 id="twofactor-title" className="text-xl">
          Verificação em duas etapas (2FA)
        </h2>
        <p className="text-small">
          {user.twoFactorEnabled
            ? "Ligada. Ao entrar, além da senha, você digita um código do aplicativo."
            : "Desligada. Ligar protege a conta mesmo que a senha vaze."}
        </p>
        <p>
          <Link href="/conta/2fa" className="text-link">
            {user.twoFactorEnabled
              ? "Gerenciar 2FA e códigos de recuperação"
              : "Configurar 2FA"}
          </Link>
        </p>
      </section>

      <section aria-labelledby="sessions-title" className="flex flex-col gap-3">
        <h2 id="sessions-title" className="text-xl">
          Sessões abertas
        </h2>
        <p className="text-small text-muted-foreground">
          IP e navegador servem para você reconhecer cada acesso e são apagados
          30 dias depois que a sessão termina.
        </p>
        {sessions.ok ? (
          <SessionsList sessions={sessions.data.data} />
        ) : (
          <Alert tone="error">{sessions.failure.message}</Alert>
        )}
      </section>
    </div>
  );
}
