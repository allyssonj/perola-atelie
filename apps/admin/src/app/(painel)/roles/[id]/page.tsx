import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import Link from "next/link";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { DeleteRoleButton } from "@/features/roles/delete-button";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { roleStatusLabels } from "@/lib/format";
import { unwrap } from "@/lib/load";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Role" };

export default async function RolePage({ params }: PageProps<"/roles/[id]">) {
  const { session, allowed } = await requirePermission("roles.view");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const api = await getApi();
  const role = unwrap(
    await call(() =>
      api.GET("/v1/admin/roles/{id}", { params: { path: { id } } }),
    ),
  );
  const isSuperAdmin = role.slug === "super-admin";

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title={role.label}
        description={role.description}
        crumbs={[{ label: "Roles", href: "/roles" }, { label: role.label }]}
        actions={
          <>
            {can(session, "roles.update") && !isSuperAdmin ? (
              <Button asChild size="sm">
                <Link href={`/roles/${role.id}/editar`}>Editar</Link>
              </Button>
            ) : null}
            {can(session, "roles.delete") && !role.isSystem ? (
              <DeleteRoleButton id={role.id} label={role.label} />
            ) : null}
          </>
        }
      />
      <DetailsSection
        title="Dados"
        items={[
          ["Identificador", role.slug],
          ["Situação", roleStatusLabels[role.status]],
          ["Exige 2FA", role.require2fa ? "Sim" : "Não"],
          ["De sistema", role.isSystem ? "Sim" : "Não"],
          ["Usuários", role.userCount],
        ]}
      />
      <DetailsSection title="Permissões">
        {isSuperAdmin ? (
          <p className="text-small">
            Passa em qualquer verificação, sem depender de vínculos.
          </p>
        ) : role.permissions.length === 0 ? (
          <p className="text-small text-muted-foreground">
            Nenhuma permissão atribuída.
          </p>
        ) : (
          <ul className="grid gap-1.5 text-small sm:grid-cols-2">
            {role.permissions.map((permission) => (
              <li key={permission.id}>
                <span className="font-medium">{permission.label}</span>{" "}
                <span className="text-muted-foreground">{permission.slug}</span>
              </li>
            ))}
          </ul>
        )}
      </DetailsSection>
    </div>
  );
}
