"use client";

import { Button } from "@perola-atelie/ui/components/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@perola-atelie/ui/components/dropdown-menu";
import { EllipsisVerticalIcon, EyeIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useRef, useState, useTransition } from "react";
import { toast } from "sonner";
import type { MutationResult } from "@/lib/mutation";
import { type Confirmation, ConfirmDialog } from "./confirm-dialog";

export type RowAction = { label: string; destructive?: boolean } & (
  | { href: string }
  | { confirm: Confirmation }
  /** Executa direto (ações reversíveis, sem confirmação). */
  | { run: () => Promise<MutationResult>; successMessage: string }
);

/** Olho (detalhes) e menu com as demais ações da linha. */
export function RowActions({
  name,
  viewHref,
  actions,
}: {
  /** Nome do registro, para os rótulos de leitor de tela. */
  name: string;
  viewHref?: string;
  actions: RowAction[];
}) {
  const router = useRouter();
  const trigger = useRef<HTMLButtonElement>(null);
  const [confirmation, setConfirmation] = useState<Confirmation | null>(null);
  const [, startTransition] = useTransition();

  function select(action: RowAction) {
    if ("confirm" in action) setConfirmation(action.confirm);
    if ("run" in action) {
      startTransition(async () => {
        const result = await action.run();
        if (!result.ok) {
          toast.error(result.message);
          return;
        }
        toast.success(action.successMessage);
        router.refresh();
      });
    }
  }

  return (
    <div className="flex justify-end gap-1">
      {viewHref ? (
        <Button asChild variant="ghost" size="icon-sm">
          <Link href={viewHref} aria-label={`Ver detalhes de ${name}`}>
            <EyeIcon aria-hidden="true" />
          </Link>
        </Button>
      ) : null}
      {actions.length > 0 ? (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              ref={trigger}
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-label={`Ações de ${name}`}
            >
              <EllipsisVerticalIcon aria-hidden="true" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            {actions.map((action) => {
              const variant = action.destructive ? "destructive" : "default";
              return "href" in action ? (
                <DropdownMenuItem key={action.label} variant={variant} asChild>
                  <Link href={action.href}>{action.label}</Link>
                </DropdownMenuItem>
              ) : (
                <DropdownMenuItem
                  key={action.label}
                  variant={variant}
                  onSelect={() => select(action)}
                >
                  {action.label}
                </DropdownMenuItem>
              );
            })}
          </DropdownMenuContent>
        </DropdownMenu>
      ) : null}
      <ConfirmDialog
        confirmation={confirmation}
        onClose={() => setConfirmation(null)}
        returnFocus={trigger}
      />
    </div>
  );
}
