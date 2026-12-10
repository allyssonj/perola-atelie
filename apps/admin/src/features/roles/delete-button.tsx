"use client";

import { ConfirmButton } from "@/components/resource/confirm-button";
import { deleteRoleConfirmation } from "./confirmations";

export function DeleteRoleButton(role: { id: string; label: string }) {
  return (
    <ConfirmButton
      label="Excluir"
      confirmation={{
        ...deleteRoleConfirmation(role),
        redirectTo: "/roles",
      }}
    />
  );
}
