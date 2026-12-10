import type { Metadata } from "next";
import Link from "next/link";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Permissão" };

export default async function PermissionPage({
  params,
}: PageProps<"/permissoes/[id]">) {
  const { allowed } = await requirePermission("permissions.view");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const api = await getApi();
  const permission = unwrap(
    await call(() =>
      api.GET("/v1/admin/permissions/{id}", { params: { path: { id } } }),
    ),
  );

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title={permission.label}
        crumbs={[
          { label: "Permissões", href: "/permissoes" },
          { label: permission.label },
        ]}
      />
      <DetailsSection
        title="Dados"
        items={[
          ["Identificador", permission.slug],
          ["Módulo", permission.module],
          ["Descrição", permission.description || "—"],
          ["Só super admin", permission.superAdminOnly ? "Sim" : "Não"],
        ]}
      />
      <DetailsSection title="Roles que têm esta permissão">
        <ul className="flex flex-col gap-1 text-small">
          {permission.roles.map((role) => (
            <li key={role.id}>
              <Link href={`/roles/${role.id}`} className="text-link">
                {role.label}
              </Link>
            </li>
          ))}
        </ul>
      </DetailsSection>
    </div>
  );
}
