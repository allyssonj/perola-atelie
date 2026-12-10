import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import Link from "next/link";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { DeleteAttributeButton } from "@/features/attributes/delete-button";
import { loadAttribute } from "@/features/attributes/load";
import { attributeTypeLabels, recordStatusLabels } from "@/lib/format";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Atributo" };

export default async function AttributePage({
  params,
}: PageProps<"/atributos/[id]">) {
  const { session, allowed } = await requirePermission("attributes.view");
  if (!allowed) return <Forbidden />;

  const attribute = await loadAttribute((await params).id);

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title={attribute.name}
        crumbs={[
          { label: "Atributos", href: "/atributos" },
          { label: attribute.name },
        ]}
        actions={
          <>
            {can(session, "attributes.update") ? (
              <Button asChild size="sm">
                <Link href={`/atributos/${attribute.id}/editar`}>Editar</Link>
              </Button>
            ) : null}
            {can(session, "attributes.delete") ? (
              <DeleteAttributeButton id={attribute.id} name={attribute.name} />
            ) : null}
          </>
        }
      />
      <DetailsSection
        title="Dados"
        items={[
          ["Identificador", attribute.slug],
          ["Tipo", attributeTypeLabels[attribute.inputType]],
          ["Gera variação", attribute.isVariant ? "Sim" : "Não"],
          ["Situação", recordStatusLabels[attribute.status]],
          ["Ordem", attribute.position],
          ["Em uso", attribute.inUse ? "Sim" : "Não"],
        ]}
      />
      {attribute.inputType === "select" ? (
        <DetailsSection title="Opções">
          {attribute.options.length === 0 ? (
            <p className="text-small text-muted-foreground">
              Nenhuma opção cadastrada.
            </p>
          ) : (
            <ul className="flex flex-col gap-2 text-small">
              {attribute.options.map((option) => (
                <li key={option.id} className="flex items-center gap-2">
                  {option.colorHex ? (
                    <span
                      aria-hidden="true"
                      className="size-4 rounded-full border border-border"
                      style={{ backgroundColor: option.colorHex }}
                    />
                  ) : null}
                  <span className="font-medium">{option.label}</span>
                  <span className="text-muted-foreground">
                    {[
                      option.colorHex,
                      option.status === "inactive" ? "inativa" : null,
                      option.inUse ? "em uso" : null,
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </DetailsSection>
      ) : null}
    </div>
  );
}
