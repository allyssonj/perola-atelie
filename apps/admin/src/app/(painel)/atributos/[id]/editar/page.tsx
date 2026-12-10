import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { AttributeForm } from "@/features/attributes/form";
import { loadAttribute } from "@/features/attributes/load";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Editar atributo" };

export default async function EditAttributePage({
  params,
}: PageProps<"/atributos/[id]/editar">) {
  const { allowed } = await requirePermission("attributes.update");
  if (!allowed) return <Forbidden />;

  const attribute = await loadAttribute((await params).id);

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <PageHeader
        title="Editar atributo"
        crumbs={[
          { label: "Atributos", href: "/atributos" },
          { label: attribute.name, href: `/atributos/${attribute.id}` },
          { label: "Editar" },
        ]}
      />
      <AttributeForm
        attribute={{
          id: attribute.id,
          inUse: attribute.inUse,
          name: attribute.name,
          slug: attribute.slug,
          inputType: attribute.inputType,
          isVariant: attribute.isVariant,
          status: attribute.status,
          position: String(attribute.position),
          options: attribute.options.map((option) => ({
            optionId: option.id,
            inUse: option.inUse,
            label: option.label,
            colorHex: option.colorHex ?? "",
            status: option.status,
          })),
        }}
      />
    </div>
  );
}
