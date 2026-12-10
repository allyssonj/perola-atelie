import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import Link from "next/link";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { UserActions } from "@/features/users/detail-actions";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { formatDateTime, userStatusLabels } from "@/lib/format";
import { unwrap } from "@/lib/load";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Usuário" };

export default async function UserPage({
  params,
}: PageProps<"/usuarios/[id]">) {
  const { session, allowed } = await requirePermission("users.view");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const api = await getApi();
  const user = unwrap(
    await call(() =>
      api.GET("/v1/admin/users/{id}", { params: { path: { id } } }),
    ),
  );

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title={user.name}
        crumbs={[
          { label: "Usuários", href: "/usuarios" },
          { label: user.name },
        ]}
        actions={
          <>
            {can(session, "users.update") ? (
              <Button asChild size="sm">
                <Link href={`/usuarios/${user.id}/editar`}>Editar</Link>
              </Button>
            ) : null}
            <UserActions
              user={user}
              can={{
                delete: can(session, "users.delete"),
                resetAccess: can(session, "users.reset-access"),
              }}
              self={user.id === session.user.id}
            />
          </>
        }
      />
      <DetailsSection
        title="Dados"
        items={[
          ["E-mail", user.email],
          ["Situação", userStatusLabels[user.status]],
          ["Roles", user.roles.map((role) => role.label).join(", ") || "—"],
          [
            "2FA",
            `${user.twoFactorEnabled ? "Ligado" : "Desligado"}${user.twoFactorRequired ? " (obrigatório)" : ""}`,
          ],
          ["Sessões abertas", user.activeSessions],
          ["Último acesso", formatDateTime(user.lastLoginAt)],
          ["Criado em", formatDateTime(user.createdAt)],
          ["Criado por", user.createdByName ?? "—"],
        ]}
      />
    </div>
  );
}
