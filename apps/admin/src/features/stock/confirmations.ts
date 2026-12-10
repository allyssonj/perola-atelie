import type { Confirmation } from "@/components/resource/confirm-dialog";
import { reverseMovementAction } from "./actions";

export function reverseMovementConfirmation(movement: {
  id: string;
  number: number;
}): Confirmation {
  return {
    title: "Estornar movimentação?",
    description: `Será criada a movimentação inversa da nº ${movement.number}, devolvendo os saldos. A original continua no histórico, marcada como estornada.`,
    confirmLabel: "Estornar",
    successMessage: "Movimentação estornada.",
    run: () => reverseMovementAction(movement.id),
  };
}
