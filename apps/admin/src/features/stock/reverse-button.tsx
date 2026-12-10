"use client";

import { ConfirmButton } from "@/components/resource/confirm-button";
import { reverseMovementConfirmation } from "./confirmations";

export function ReverseMovementButton(movement: {
  id: string;
  number: number;
}) {
  return (
    <ConfirmButton
      label="Estornar"
      confirmation={reverseMovementConfirmation(movement)}
    />
  );
}
