"use client";

import { Button } from "@perola-atelie/ui/components/button";
import { useRef, useState } from "react";
import { type Confirmation, ConfirmDialog } from "./confirm-dialog";

/** Botão das páginas de detalhes que pede confirmação antes de agir. */
export function ConfirmButton({
  label,
  ariaLabel,
  confirmation,
}: {
  label: string;
  /** Quando há vários botões iguais na tela. */
  ariaLabel?: string;
  confirmation: Confirmation;
}) {
  const trigger = useRef<HTMLButtonElement>(null);
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        ref={trigger}
        type="button"
        variant="outline"
        size="sm"
        aria-label={ariaLabel}
        onClick={() => setOpen(true)}
      >
        {label}
      </Button>
      <ConfirmDialog
        confirmation={open ? confirmation : null}
        onClose={() => setOpen(false)}
        returnFocus={trigger}
      />
    </>
  );
}
