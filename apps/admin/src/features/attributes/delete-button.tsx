"use client";

import { ConfirmButton } from "@/components/resource/confirm-button";
import { deleteAttributeConfirmation } from "./confirmations";

export function DeleteAttributeButton(attribute: { id: string; name: string }) {
  return (
    <ConfirmButton
      label="Excluir"
      confirmation={{
        ...deleteAttributeConfirmation(attribute),
        redirectTo: "/atributos",
      }}
    />
  );
}
