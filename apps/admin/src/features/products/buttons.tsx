"use client";

import { ConfirmButton } from "@/components/resource/confirm-button";
import {
  deleteProductConfirmation,
  publicationConfirmation,
} from "./confirmations";

export function DeleteProductButton(product: { id: string; name: string }) {
  return (
    <ConfirmButton
      label="Excluir"
      confirmation={{
        ...deleteProductConfirmation(product),
        redirectTo: "/produtos",
      }}
    />
  );
}

export function PublicationButton(product: {
  id: string;
  name: string;
  published: boolean;
}) {
  return (
    <ConfirmButton
      label={product.published ? "Tirar do site" : "Publicar no site"}
      confirmation={publicationConfirmation(product)}
    />
  );
}
