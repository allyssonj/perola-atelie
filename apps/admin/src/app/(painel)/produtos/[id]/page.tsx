import { Badge } from "@perola-atelie/ui/components/badge";
import { Button } from "@perola-atelie/ui/components/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@perola-atelie/ui/components/table";
import type { Metadata } from "next";
import Link from "next/link";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import {
  DeleteProductButton,
  PublicationButton,
} from "@/features/products/buttons";
import { loadProduct } from "@/features/products/load";
import {
  formatDateTime,
  formatMoney,
  productKindLabels,
  productStatusLabels,
  recordStatusLabels,
} from "@/lib/format";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Produto" };

export default async function ProductPage({
  params,
}: PageProps<"/produtos/[id]">) {
  const { session, allowed } = await requirePermission("products.view");
  if (!allowed) return <Forbidden />;

  const product = await loadProduct((await params).id);

  return (
    <div className="mx-auto flex max-w-4xl flex-col gap-6">
      <PageHeader
        title={product.name}
        description={product.summary}
        crumbs={[
          { label: "Produtos", href: "/produtos" },
          { label: product.name },
        ]}
        actions={
          <>
            {can(session, "products.update") ? (
              <Button asChild size="sm">
                <Link href={`/produtos/${product.id}/editar`}>Editar</Link>
              </Button>
            ) : null}
            {can(session, "products.publish") ? (
              <PublicationButton
                id={product.id}
                name={product.name}
                published={product.published}
              />
            ) : null}
            {can(session, "products.delete") ? (
              <DeleteProductButton id={product.id} name={product.name} />
            ) : null}
          </>
        }
      />
      <DetailsSection
        title="Dados"
        items={[
          [
            "No site",
            product.published ? (
              <Badge key="published" tone="accent">
                Publicado
              </Badge>
            ) : (
              "Não publicado"
            ),
          ],
          ["Situação", productStatusLabels[product.status]],
          ["Tipo", productKindLabels[product.kind]],
          ["Preço no site", formatMoney(product.priceCents)],
          ["Sob encomenda", product.madeToOrder ? "Sim" : "Não"],
          ["Controla estoque", product.trackStock ? "Sim" : "Não"],
          ["Identificador", product.slug],
          ["Ordem no site", product.position],
          ["Publicado em", formatDateTime(product.publishedAt)],
          ["Atualizado em", formatDateTime(product.updatedAt)],
          ...product.attributeValues.map((value): [string, string] => [
            value.attributeName,
            value.display,
          ]),
        ]}
      />
      {product.includes.length > 0 || product.description ? (
        <DetailsSection title="Texto">
          {product.includes.length > 0 ? (
            <ul className="list-inside list-disc text-small">
              {product.includes.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          ) : null}
          {product.description ? (
            <p className="text-small whitespace-pre-line">
              {product.description}
            </p>
          ) : null}
        </DetailsSection>
      ) : null}
      <DetailsSection title="Variações">
        <Table>
          <caption className="sr-only">Variações do produto</caption>
          <TableHeader>
            <TableRow>
              <TableHead>Variação</TableHead>
              <TableHead>SKU</TableHead>
              <TableHead>Preço</TableHead>
              <TableHead>Estoque</TableHead>
              <TableHead>Mínimo</TableHead>
              <TableHead>Situação</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {product.variants.map((variant) => (
              <TableRow key={variant.id}>
                <TableCell>{variant.name || "Padrão"}</TableCell>
                <TableCell>{variant.sku}</TableCell>
                <TableCell>
                  {formatMoney(variant.priceCents ?? product.basePriceCents)}
                </TableCell>
                <TableCell>
                  {!product.trackStock ? (
                    "—"
                  ) : can(session, "stock.view") ? (
                    <Link
                      href={`/estoque/${variant.id}`}
                      className="text-link"
                      aria-label={`Extrato de ${variant.name || "Padrão"}: saldo ${variant.stockQuantity}`}
                    >
                      {variant.stockQuantity}
                    </Link>
                  ) : (
                    variant.stockQuantity
                  )}
                </TableCell>
                <TableCell>{variant.minStock}</TableCell>
                <TableCell>{recordStatusLabels[variant.status]}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </DetailsSection>
      <DetailsSection title="Fotos">
        {product.images.length === 0 ? (
          <p className="text-small text-muted-foreground">
            Sem fotos: o site mostra a ilustração padrão.
          </p>
        ) : (
          <ul className="flex flex-wrap gap-3">
            {product.images.map((image) => (
              <li key={image.id}>
                {/* biome-ignore lint/performance/noImgElement: prévia no painel, sem otimizador */}
                <img
                  src={image.url}
                  alt={image.alt}
                  width={image.width}
                  height={image.height}
                  className="size-32 rounded-lg border border-border object-cover"
                />
              </li>
            ))}
          </ul>
        )}
      </DetailsSection>
    </div>
  );
}
