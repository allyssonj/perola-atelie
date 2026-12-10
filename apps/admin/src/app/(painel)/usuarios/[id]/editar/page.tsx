import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { UserForm } from "@/features/users/form";
import { loadRoles } from "@/features/users/load-roles";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import { unwrap } from "@/lib/load";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Editar usuário" };

export default async function EditUserPage({
  params,
}: PageProps<"/usuarios/[id]/editar">) {
  const { allowed } = await requirePermission("users.update");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const api = await getApi();
  const [result, roles] = await Promise.all([
    call(() => api.GET("/v1/admin/users/{id}", { params: { path: { id } } })),
    loadRoles(),
  ]);
  const user = unwrap(result);

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Editar usuário"
        crumbs={[
          { label: "Usuários", href: "/usuarios" },
          { label: user.name, href: `/usuarios/${user.id}` },
          { label: "Editar" },
        ]}
      />
      <UserForm
        roles={roles}
        user={{
          id: user.id,
          name: user.name,
          email: user.email,
          roleIds: user.roles.map((role) => role.id),
          active: user.status !== "inactive",
        }}
      />
    </div>
  );
}
