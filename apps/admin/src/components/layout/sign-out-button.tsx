import { LogOutIcon } from "lucide-react";
import { logoutAction } from "@/features/auth/actions";

/** Formulário de saída (Server Action). Não precisa de JavaScript no navegador. */
export function SignOutButton() {
  return (
    <form action={logoutAction}>
      <button
        type="submit"
        className="inline-flex h-9 items-center gap-2 rounded-lg border border-border px-3 text-small font-medium outline-none hover:bg-secondary focus-visible:ring-3 focus-visible:ring-ring/50"
      >
        <LogOutIcon aria-hidden="true" className="size-4" />
        Sair
      </button>
    </form>
  );
}
