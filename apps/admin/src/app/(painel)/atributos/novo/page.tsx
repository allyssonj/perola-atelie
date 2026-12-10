import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { AttributeForm } from "@/features/attributes/form";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Novo atributo" };

export default async function NewAttributePage() {
  const { allowed } = await requirePermission("attributes.create");
  if (!allowed) return <Forbidden />;

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Novo atributo"
        crumbs={[{ label: "Atributos", href: "/atributos" }, { label: "Novo" }]}
      />
      <AttributeForm />
    </div>
  );
}
