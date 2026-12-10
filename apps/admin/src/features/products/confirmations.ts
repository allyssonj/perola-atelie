import type { Confirmation } from "@/components/resource/confirm-dialog";
import { deleteProductAction, publishProductAction } from "./actions";

type Product = { id: string; name: string };

export function deleteProductConfirmation(product: Product): Confirmation {
  return {
    title: "Excluir produto?",
    description: `O produto ${product.name} sai do site e do painel.`,
    confirmLabel: "Excluir",
    successMessage: "Produto excluído.",
    run: () => deleteProductAction(product.id),
  };
}

export function publicationConfirmation(
  product: Product & { published: boolean },
): Confirmation {
  const publish = !product.published;
  return {
    title: publish ? "Publicar no site?" : "Tirar do site?",
    description: publish
      ? `O produto ${product.name} passa a aparecer no site.`
      : `O produto ${product.name} deixa de aparecer no site.`,
    confirmLabel: publish ? "Publicar" : "Tirar do site",
    successMessage: publish ? "Produto publicado." : "Produto fora do site.",
    run: () => publishProductAction(product.id, publish),
  };
}
