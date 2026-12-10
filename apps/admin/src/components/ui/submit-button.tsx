"use client";

import { Button } from "@perola-atelie/ui/components/button";
import type { ComponentProps } from "react";
import { useFormStatus } from "react-dom";

type SubmitButtonProps = Omit<ComponentProps<typeof Button>, "type"> & {
  /** Texto enquanto o envio está em andamento. */
  pendingLabel?: string;
};

/** Botão de envio que se desativa e avisa enquanto a Server Action roda. */
export function SubmitButton({
  children,
  pendingLabel = "Aguarde…",
  ...props
}: SubmitButtonProps) {
  const { pending } = useFormStatus();

  return (
    <Button type="submit" disabled={pending} aria-disabled={pending} {...props}>
      {pending ? pendingLabel : children}
    </Button>
  );
}
