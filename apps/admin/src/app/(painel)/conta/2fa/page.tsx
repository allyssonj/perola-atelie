import type { Metadata } from "next";
import { TwoFactorManage } from "@/components/account/two-factor-manage";
import { TwoFactorSetup } from "@/components/account/two-factor-setup";
import { Alert } from "@/components/ui/alert";
import { requireSession } from "@/lib/session";

export const metadata: Metadata = { title: "Verificação em duas etapas" };

export default async function TwoFactorPage() {
  // A única página que a sessão restrita acessa.
  const { user, session } = await requireSession({ allowRestricted: true });

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <header className="flex flex-col gap-3">
        <h1 className="text-3xl">Verificação em duas etapas</h1>
        {session.restricted ? (
          <Alert tone="info">
            O 2FA é obrigatório para o seu acesso. Configure agora para liberar
            o resto do painel.
          </Alert>
        ) : null}
      </header>

      {user.twoFactorEnabled && !session.restricted ? (
        <TwoFactorManage required={user.twoFactorRequired} />
      ) : (
        <TwoFactorSetup />
      )}
    </div>
  );
}
