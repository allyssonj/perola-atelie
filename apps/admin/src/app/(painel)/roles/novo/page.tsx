import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { RoleForm } from "@/features/roles/form";
import { loadPermissions } from "@/features/roles/load-permissions";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Adicionar role" };

export default async function NewRolePage() {
  const { allowed } = await requirePermission("roles.create");
  if (!allowed) return <Forbidden />;

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Adicionar role"
        crumbs={[{ label: "Roles", href: "/roles" }, { label: "Adicionar" }]}
      />
      <RoleForm permissions={await loadPermissions()} />
    </div>
  );
}
