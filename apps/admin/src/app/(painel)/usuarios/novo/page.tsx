import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { UserForm } from "@/features/users/form";
import { loadRoles } from "@/features/users/load-roles";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Adicionar usuário" };

export default async function NewUserPage() {
  const { allowed } = await requirePermission("users.create");
  if (!allowed) return <Forbidden />;

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Adicionar usuário"
        crumbs={[
          { label: "Usuários", href: "/usuarios" },
          { label: "Adicionar" },
        ]}
      />
      <UserForm roles={await loadRoles()} />
    </div>
  );
}
