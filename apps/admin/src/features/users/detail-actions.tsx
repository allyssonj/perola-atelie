"use client";

import { ConfirmButton } from "@/components/resource/confirm-button";
import { type UserPowers, userConfirmations } from "./confirmations";

/** Botões de recuperação e exclusão na página de detalhes. */
export function UserActions({
  user,
  can,
  self,
}: {
  user: Parameters<typeof userConfirmations>[0];
  can: UserPowers;
  self: boolean;
}) {
  return userConfirmations(user, can, self).map((action) => (
    <ConfirmButton
      key={action.label}
      label={action.label}
      confirmation={{
        ...action.confirm,
        redirectTo: action.destructive ? "/usuarios" : undefined,
      }}
    />
  ));
}
