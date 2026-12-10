import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { ProductForm } from "@/features/products/form";
import { loadProductAttributes } from "@/features/products/load";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Novo produto" };

export default async function NewProductPage() {
  const { allowed } = await requirePermission("products.create");
  if (!allowed) return <Forbidden />;

  const attributes = await loadProductAttributes();

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title="Novo produto"
        description="As fotos são enviadas depois de salvar."
        crumbs={[{ label: "Produtos", href: "/produtos" }, { label: "Novo" }]}
      />
      <ProductForm attributes={attributes} />
    </div>
  );
}
