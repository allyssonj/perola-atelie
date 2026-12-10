import type { Confirmation } from "@/components/resource/confirm-dialog";
import { deleteAttributeAction } from "./actions";

export function deleteAttributeConfirmation(attribute: {
  id: string;
  name: string;
}): Confirmation {
  return {
    title: "Excluir atributo?",
    description: `O atributo ${attribute.name} e suas opções serão excluídos. Atributo em uso por um produto não pode ser excluído.`,
    confirmLabel: "Excluir",
    successMessage: "Atributo excluído.",
    run: () => deleteAttributeAction(attribute.id),
  };
}
