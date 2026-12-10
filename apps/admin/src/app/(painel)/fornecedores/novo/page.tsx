import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { SupplierForm } from "@/features/suppliers/form";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Novo fornecedor" };

export default async function NewSupplierPage() {
  const { allowed } = await requirePermission("suppliers.create");
  if (!allowed) return <Forbidden />;

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Novo fornecedor"
        crumbs={[
          { label: "Fornecedores", href: "/fornecedores" },
          { label: "Novo" },
        ]}
      />
      <SupplierForm />
    </div>
  );
}
