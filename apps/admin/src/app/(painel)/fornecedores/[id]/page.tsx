import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import Link from "next/link";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { DeleteSupplierButton } from "@/features/suppliers/delete-button";
import { loadSupplier } from "@/features/suppliers/load";
import {
  formatDocument,
  formatPhone,
  formatZip,
  recordStatusLabels,
} from "@/lib/format";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Fornecedor" };

const text = (value: string) => value || "—";

export default async function SupplierPage({
  params,
}: PageProps<"/fornecedores/[id]">) {
  const { session, allowed } = await requirePermission("suppliers.view");
  if (!allowed) return <Forbidden />;

  const supplier = await loadSupplier((await params).id);

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title={supplier.legalName}
        crumbs={[
          { label: "Fornecedores", href: "/fornecedores" },
          { label: supplier.legalName },
        ]}
        actions={
          <>
            {can(session, "suppliers.update") ? (
              <Button asChild size="sm">
                <Link href={`/fornecedores/${supplier.id}/editar`}>Editar</Link>
              </Button>
            ) : null}
            {can(session, "suppliers.delete") ? (
              <DeleteSupplierButton
                id={supplier.id}
                legalName={supplier.legalName}
              />
            ) : null}
          </>
        }
      />
      <DetailsSection
        title="Dados"
        items={[
          ["Nome fantasia", text(supplier.tradeName)],
          ["CPF/CNPJ", text(formatDocument(supplier.document))],
          ["Situação", recordStatusLabels[supplier.status]],
        ]}
      />
      <DetailsSection
        title="Contato"
        items={[
          ["Pessoa de contato", text(supplier.contactName)],
          ["Telefone", text(formatPhone(supplier.phone))],
          ["E-mail", text(supplier.email)],
        ]}
      />
      <DetailsSection
        title="Endereço"
        items={[
          ["CEP", text(formatZip(supplier.zip))],
          [
            "Logradouro",
            text(
              [supplier.street, supplier.number, supplier.complement]
                .filter(Boolean)
                .join(", "),
            ),
          ],
          ["Bairro", text(supplier.district)],
          [
            "Cidade",
            text([supplier.city, supplier.state].filter(Boolean).join("/")),
          ],
        ]}
      />
      {supplier.notes ? (
        <DetailsSection title="Observações">
          <p className="text-small whitespace-pre-wrap">{supplier.notes}</p>
        </DetailsSection>
      ) : null}
    </div>
  );
}
