import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { SupplierForm } from "@/features/suppliers/form";
import { loadSupplier } from "@/features/suppliers/load";
import { formatDocument, formatPhone, formatZip } from "@/lib/format";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Editar fornecedor" };

export default async function EditSupplierPage({
  params,
}: PageProps<"/fornecedores/[id]/editar">) {
  const { allowed } = await requirePermission("suppliers.update");
  if (!allowed) return <Forbidden />;

  const supplier = await loadSupplier((await params).id);

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Editar fornecedor"
        crumbs={[
          { label: "Fornecedores", href: "/fornecedores" },
          { label: supplier.legalName, href: `/fornecedores/${supplier.id}` },
          { label: "Editar" },
        ]}
      />
      <SupplierForm
        supplier={{
          id: supplier.id,
          values: {
            legalName: supplier.legalName,
            tradeName: supplier.tradeName,
            document: formatDocument(supplier.document),
            contactName: supplier.contactName,
            phone: formatPhone(supplier.phone),
            email: supplier.email,
            zip: formatZip(supplier.zip),
            street: supplier.street,
            number: supplier.number,
            complement: supplier.complement,
            district: supplier.district,
            city: supplier.city,
            state: supplier.state,
            notes: supplier.notes,
            status: supplier.status,
          },
        }}
      />
    </div>
  );
}
