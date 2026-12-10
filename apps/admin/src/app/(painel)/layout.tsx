import { PanelShell } from "@/components/layout/panel-shell";
import { SignOutButton } from "@/components/layout/sign-out-button";
import { requireSession } from "@/lib/session";

/**
 * Moldura do painel. Sessões restritas entram aqui só para chegar à
 * configuração do 2FA; cada página confere o acesso de novo (layouts não
 * rodam a cada navegação no cliente).
 */
export default async function PanelLayout({ children }: LayoutProps<"/">) {
  const { user, session } = await requireSession({ allowRestricted: true });

  return (
    <PanelShell
      userName={user.name}
      restricted={session.restricted}
      signOut={<SignOutButton />}
    >
      {children}
    </PanelShell>
  );
}
