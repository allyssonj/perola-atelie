import type { Confirmation } from "@/components/resource/confirm-dialog";
import {
  deleteUserAction,
  resendInviteAction,
  resetTwoFactorAction,
  revokeSessionsAction,
} from "./actions";

type Target = {
  id: string;
  name: string;
  status: string;
  twoFactorEnabled: boolean;
};

export type UserPowers = { resetAccess: boolean; delete: boolean };

/**
 * Ações de recuperação e exclusão que valem para o usuário, na lista e nos
 * detalhes. Nenhuma vale para a própria conta.
 */
export function userConfirmations(
  user: Target,
  can: UserPowers,
  self: boolean,
): { label: string; destructive?: boolean; confirm: Confirmation }[] {
  if (self) return [];
  const actions = [];

  if (can.resetAccess && user.status === "pending") {
    actions.push({
      label: "Reenviar convite",
      confirm: {
        title: "Reenviar o convite?",
        description: `${user.name} recebe um e-mail novo. O link anterior deixa de valer.`,
        confirmLabel: "Reenviar",
        successMessage: "Convite reenviado.",
        run: () => resendInviteAction(user.id),
      },
    });
  }
  if (can.resetAccess && user.twoFactorEnabled) {
    actions.push({
      label: "Resetar 2FA",
      confirm: {
        title: "Resetar o 2FA?",
        description: `O 2FA de ${user.name} será desligado e as sessões, encerradas. Use quando a pessoa perdeu o aparelho e os códigos.`,
        confirmLabel: "Resetar 2FA",
        successMessage: "2FA resetado.",
        run: () => resetTwoFactorAction(user.id),
      },
    });
  }
  if (can.resetAccess && user.status === "active") {
    actions.push({
      label: "Encerrar sessões",
      confirm: {
        title: "Encerrar as sessões?",
        description: `${user.name} terá de entrar de novo em todos os aparelhos.`,
        confirmLabel: "Encerrar",
        successMessage: "Sessões encerradas.",
        run: () => revokeSessionsAction(user.id),
      },
    });
  }
  if (can.delete) {
    actions.push({
      label: "Excluir",
      destructive: true,
      confirm: {
        title: "Excluir usuário?",
        description: `${user.name} perde o acesso e o nome e o e-mail são apagados. O histórico de ações continua, sem identificação.`,
        confirmLabel: "Excluir",
        successMessage: "Usuário excluído.",
        run: () => deleteUserAction(user.id),
      },
    });
  }
  return actions;
}
