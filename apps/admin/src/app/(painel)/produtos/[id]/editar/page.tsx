import type { Metadata } from "next";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { ProductForm } from "@/features/products/form";
import { ProductImages } from "@/features/products/images";
import { loadProduct, loadProductAttributes } from "@/features/products/load";
import { moneyInput } from "@/lib/format";
import { requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Editar produto" };

export default async function EditProductPage({
  params,
}: PageProps<"/produtos/[id]/editar">) {
  const { allowed } = await requirePermission("products.update");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const [product, attributes] = await Promise.all([
    loadProduct(id),
    loadProductAttributes(),
  ]);

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title="Editar produto"
        crumbs={[
          { label: "Produtos", href: "/produtos" },
          { label: product.name, href: `/produtos/${product.id}` },
          { label: "Editar" },
        ]}
      />
      <ProductImages productId={product.id} images={product.images} />
      <ProductForm
        attributes={attributes}
        product={{
          id: product.id,
          name: product.name,
          slug: product.slug,
          kind: product.kind,
          status: product.status,
          summary: product.summary,
          description: product.description,
          includes: product.includes.join("\n"),
          price: moneyInput(product.basePriceCents),
          madeToOrder: product.madeToOrder,
          trackStock: product.trackStock,
          position: String(product.position),
          values: Object.fromEntries(
            attributes
              .filter((attribute) => !attribute.isVariant)
              .map((attribute) => {
                const current = product.attributeValues.find(
                  (value) => value.attributeId === attribute.id,
                );
                return [
                  attribute.id,
                  current?.optionId ?? current?.value ?? "",
                ];
              }),
          ),
          variants: product.variants.map((variant) => ({
            optionIds: variant.optionIds,
            sku: variant.sku,
            price: moneyInput(variant.priceCents),
            minStock: String(variant.minStock),
            status: variant.status,
          })),
        }}
      />
    </div>
  );
}
