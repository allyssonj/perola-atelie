"use client";

import { cn } from "@perola-atelie/ui/lib/utils";
import {
  ArrowRightLeftIcon,
  BoxesIcon,
  HistoryIcon,
  HouseIcon,
  KeyRoundIcon,
  ListIcon,
  MailIcon,
  MenuIcon,
  PackageIcon,
  ShieldCheckIcon,
  TagsIcon,
  TruckIcon,
  UserRoundIcon,
  UsersIcon,
  XIcon,
} from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { type ReactNode, useEffect, useId, useState } from "react";

type NavItem = {
  href: string;
  label: string;
  icon: typeof HouseIcon;
  /** Sem a permission, o item não aparece. */
  permission?: string;
};

const fullNav: NavItem[] = [
  { href: "/", label: "Dashboard", icon: HouseIcon },
  {
    href: "/mensagens",
    label: "Mensagens",
    icon: MailIcon,
    permission: "contact-messages.list",
  },
  {
    href: "/produtos",
    label: "Produtos",
    icon: PackageIcon,
    permission: "products.list",
  },
  {
    href: "/atributos",
    label: "Atributos",
    icon: ListIcon,
    permission: "attributes.list",
  },
  {
    href: "/estoque",
    label: "Estoque",
    icon: BoxesIcon,
    permission: "stock.view",
  },
  {
    href: "/estoque/movimentacoes",
    label: "Movimentações",
    icon: ArrowRightLeftIcon,
    permission: "stock-movements.list",
  },
  {
    href: "/fornecedores",
    label: "Fornecedores",
    icon: TruckIcon,
    permission: "suppliers.list",
  },
  {
    href: "/usuarios",
    label: "Usuários",
    icon: UsersIcon,
    permission: "users.list",
  },
  { href: "/roles", label: "Roles", icon: TagsIcon, permission: "roles.list" },
  {
    href: "/permissoes",
    label: "Permissões",
    icon: KeyRoundIcon,
    permission: "permissions.list",
  },
  {
    href: "/auditoria",
    label: "Auditoria",
    icon: HistoryIcon,
    permission: "audit-logs.list",
  },
  { href: "/conta", label: "Minha conta", icon: UserRoundIcon },
];

/** Sessão restrita: só dá para configurar o 2FA. */
const restrictedNav: NavItem[] = [
  { href: "/conta/2fa", label: "Configurar 2FA", icon: ShieldCheckIcon },
];

function isActive(pathname: string, href: string, items: NavItem[]) {
  if (href === "/") return pathname === "/";
  // `/conta` não fica ativo em `/conta/2fa` se existir um item mais específico.
  const moreSpecific = items.some(
    (item) =>
      item.href !== href &&
      item.href.startsWith(href) &&
      pathname.startsWith(item.href),
  );
  return (
    !moreSpecific && (pathname === href || pathname.startsWith(`${href}/`))
  );
}

/**
 * Moldura do painel: menu lateral (recolhível em telas pequenas), cabeçalho com
 * o nome do usuário e o botão "Sair" (formulário com Server Action, vindo de fora).
 */
export function PanelShell({
  userName,
  restricted,
  permissions,
  signOut,
  children,
}: {
  userName: string;
  restricted: boolean;
  permissions: string[];
  /** `<form>` de saída, já ligado à Server Action. */
  signOut: ReactNode;
  children: ReactNode;
}) {
  const pathname = usePathname();
  const [open, setOpen] = useState(false);
  const menuId = useId();
  const items = restricted
    ? restrictedNav
    : fullNav.filter(
        (item) => !item.permission || permissions.includes(item.permission),
      );

  // Fecha o menu ao trocar de página. `pathname` só serve de gatilho.
  // biome-ignore lint/correctness/useExhaustiveDependencies: fechar a cada navegação
  useEffect(() => setOpen(false), [pathname]);

  const nav = (
    <nav aria-label="Principal">
      <ul className="flex flex-col gap-1">
        {items.map((item) => {
          const active = isActive(pathname, item.href, items);
          return (
            <li key={item.href}>
              <Link
                href={item.href}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex items-center gap-2.5 rounded-lg px-3 py-2 text-small font-medium outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
                  active
                    ? "bg-accent text-accent-foreground"
                    : "text-foreground hover:bg-secondary",
                )}
              >
                <item.icon aria-hidden="true" className="size-4.5" />
                {item.label}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );

  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[15rem_1fr]">
      <aside className="hidden border-r border-border bg-card lg:block">
        <div className="sticky top-0 flex h-dvh flex-col gap-6 p-4">
          <p className="px-3 pt-1 font-heading text-lg text-primary-deep">
            Pérola Ateliê
          </p>
          {nav}
        </div>
      </aside>

      <div className="flex min-w-0 flex-col">
        <header className="sticky top-0 z-10 border-b border-border bg-card/95 backdrop-blur">
          <div className="flex h-14 items-center gap-3 px-4 sm:px-6">
            <button
              type="button"
              onClick={() => setOpen((value) => !value)}
              aria-expanded={open}
              aria-controls={menuId}
              aria-label={open ? "Fechar menu" : "Abrir menu"}
              className="flex size-10 items-center justify-center rounded-lg outline-none hover:bg-secondary focus-visible:ring-3 focus-visible:ring-ring/50 lg:hidden"
            >
              {open ? (
                <XIcon aria-hidden="true" className="size-5" />
              ) : (
                <MenuIcon aria-hidden="true" className="size-5" />
              )}
            </button>
            <p className="font-heading text-lg text-primary-deep lg:hidden">
              Pérola Ateliê
            </p>
            <div className="ml-auto flex items-center gap-3">
              <p className="hidden text-small text-muted-foreground sm:block">
                <span className="sr-only">Conectada como </span>
                <span
                  className="font-medium text-foreground"
                  data-testid="user-name"
                >
                  {userName}
                </span>
              </p>
              {signOut}
            </div>
          </div>
          <div
            id={menuId}
            hidden={!open}
            className="border-t border-border bg-card p-3 lg:hidden"
          >
            {nav}
          </div>
        </header>

        <main id="conteudo" className="flex-1 px-4 py-6 sm:px-6 lg:px-8">
          {children}
        </main>
      </div>
    </div>
  );
}
