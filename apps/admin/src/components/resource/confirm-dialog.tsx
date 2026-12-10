"use client";

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogTitle,
} from "@perola-atelie/ui/components/alert-dialog";
import { Button } from "@perola-atelie/ui/components/button";
import { useRouter } from "next/navigation";
import { type ReactNode, type RefObject, useState, useTransition } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import type { MutationResult } from "@/lib/mutation";

export type Confirmation = {
  title: string;
  description: ReactNode;
  confirmLabel: string;
  successMessage: string;
  run: () => Promise<MutationResult>;
  /** Para onde ir depois (ex.: a lista, quando o registro deixa de existir). */
  redirectTo?: string;
};

/**
 * Confirmação de ação destrutiva. Se a API recusar (registro em uso, último
 * super admin), o motivo aparece aqui mesmo.
 */
export function ConfirmDialog({
  confirmation,
  onClose,
  returnFocus,
}: {
  confirmation: Confirmation | null;
  onClose: () => void;
  returnFocus?: RefObject<HTMLElement | null>;
}) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [error, setError] = useState<string>();

  function close() {
    setError(undefined);
    onClose();
  }

  function confirm(current: Confirmation) {
    startTransition(async () => {
      const result = await current.run();
      if (!result.ok) {
        setError(result.message);
        return;
      }
      toast.success(current.successMessage);
      close();
      if (current.redirectTo) router.push(current.redirectTo);
      router.refresh();
    });
  }

  return (
    <AlertDialog
      open={confirmation !== null}
      onOpenChange={(open) => !open && close()}
    >
      {confirmation ? (
        <AlertDialogContent
          onCloseAutoFocus={(event) => {
            if (!returnFocus?.current) return;
            event.preventDefault();
            returnFocus.current.focus();
          }}
        >
          <AlertDialogTitle>{confirmation.title}</AlertDialogTitle>
          <AlertDialogDescription>
            {confirmation.description}
          </AlertDialogDescription>
          {error ? <Alert tone="error">{error}</Alert> : null}
          <div className="flex justify-end gap-2">
            <AlertDialogCancel asChild>
              <Button type="button" variant="ghost" size="sm">
                Cancelar
              </Button>
            </AlertDialogCancel>
            <Button
              type="button"
              size="sm"
              disabled={pending}
              onClick={() => confirm(confirmation)}
            >
              {pending ? "Aguarde…" : confirmation.confirmLabel}
            </Button>
          </div>
        </AlertDialogContent>
      ) : null}
    </AlertDialog>
  );
}
