import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { RoleForm } from "@/features/roles/form";
import { loadPermissions } from "@/features/roles/load-permissions";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Editar role" };

export default async function EditRolePage({
  params,
}: PageProps<"/roles/[id]/editar">) {
  const { allowed } = await requirePermission("roles.update");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const api = await getApi();
  const [result, permissions] = await Promise.all([
    call(() => api.GET("/v1/admin/roles/{id}", { params: { path: { id } } })),
    loadPermissions(),
  ]);
  const role = unwrap(result);
  // A role de super admin não tem edição.
  if (role.slug === "super-admin") notFound();

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Editar role"
        crumbs={[
          { label: "Roles", href: "/roles" },
          { label: role.label, href: `/roles/${role.id}` },
          { label: "Editar" },
        ]}
      />
      <RoleForm
        permissions={permissions}
        role={{
          id: role.id,
          isSystem: role.isSystem,
          label: role.label,
          slug: role.slug,
          description: role.description,
          status: role.status,
          require2fa: role.require2fa,
          permissionIds: role.permissions.map((permission) => permission.id),
        }}
      />
    </div>
  );
}
