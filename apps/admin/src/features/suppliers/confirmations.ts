import type { Confirmation } from "@/components/resource/confirm-dialog";
import { deleteSupplierAction } from "./actions";

export function deleteSupplierConfirmation(supplier: {
  id: string;
  legalName: string;
}): Confirmation {
  return {
    title: "Excluir fornecedor?",
    description: `O fornecedor ${supplier.legalName} será excluído. Fornecedor com movimentações de estoque não pode ser excluído, só desativado.`,
    confirmLabel: "Excluir",
    successMessage: "Fornecedor excluído.",
    run: () => deleteSupplierAction(supplier.id),
  };
}
