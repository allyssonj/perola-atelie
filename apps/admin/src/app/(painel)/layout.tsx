import { NuqsAdapter } from "nuqs/adapters/next/app";
import { Toaster } from "sonner";
import { PanelShell } from "@/components/layout/panel-shell";
import { SignOutButton } from "@/components/layout/sign-out-button";
import { requireSession } from "@/lib/session";

/**
 * Moldura do painel. Sessões restritas entram aqui só para chegar à
 * configuração do 2FA; cada página confere o acesso de novo (layouts não
 * rodam a cada navegação no cliente).
 */
export default async function PanelLayout({ children }: LayoutProps<"/">) {
  const { user, session, permissions } = await requireSession({
    allowRestricted: true,
  });

  return (
    <NuqsAdapter>
      <PanelShell
        userName={user.name}
        restricted={session.restricted}
        permissions={permissions}
        signOut={<SignOutButton />}
      >
        {children}
      </PanelShell>
      <Toaster position="bottom-right" />
    </NuqsAdapter>
  );
}
