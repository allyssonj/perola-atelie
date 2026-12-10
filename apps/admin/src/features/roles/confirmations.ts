import type { Confirmation } from "@/components/resource/confirm-dialog";
import { deleteRoleAction } from "./actions";

export function deleteRoleConfirmation(role: {
  id: string;
  label: string;
}): Confirmation {
  return {
    title: "Excluir role?",
    description: `A role ${role.label} será excluída. Roles com usuários não podem ser excluídas.`,
    confirmLabel: "Excluir",
    successMessage: "Role excluída.",
    run: () => deleteRoleAction(role.id),
  };
}
