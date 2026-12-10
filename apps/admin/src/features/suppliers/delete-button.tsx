"use client";

import { ConfirmButton } from "@/components/resource/confirm-button";
import { deleteSupplierConfirmation } from "./confirmations";

export function DeleteSupplierButton(supplier: {
  id: string;
  legalName: string;
}) {
  return (
    <ConfirmButton
      label="Excluir"
      confirmation={{
        ...deleteSupplierConfirmation(supplier),
        redirectTo: "/fornecedores",
      }}
    />
  );
}
