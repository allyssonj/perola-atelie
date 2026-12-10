"use client";

import { Button } from "@perola-atelie/ui/components/button";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { type ReactNode, useEffect, useState, useTransition } from "react";
import type { FieldValues, Path, UseFormReturn } from "react-hook-form";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import type { MutationResult } from "@/lib/mutation";

const LEAVE = "Há alterações não salvas. Sair mesmo assim?";

/**
 * Avisa antes de perder o que foi digitado: ao fechar ou recarregar a aba e ao
 * clicar em qualquer link.
 * shortcut: o botão "voltar" do navegador não é interceptado (o App Router não
 * oferece gancho para isso).
 */
function useUnsavedWarning(dirty: boolean) {
  useEffect(() => {
    if (!dirty) return;
    const beforeUnload = (event: BeforeUnloadEvent) => event.preventDefault();
    const click = (event: MouseEvent) => {
      const link = (event.target as Element).closest?.("a[href]");
      if (link && !window.confirm(LEAVE)) {
        event.preventDefault();
        event.stopPropagation();
      }
    };
    window.addEventListener("beforeunload", beforeUnload);
    document.addEventListener("click", click, true);
    return () => {
      window.removeEventListener("beforeunload", beforeUnload);
      document.removeEventListener("click", click, true);
    };
  }, [dirty]);
}

/**
 * Moldura de "Adicionar" e "Editar": envia pela Server Action, põe os erros da
 * API nos campos e volta aos detalhes com aviso de sucesso.
 */
export function ResourceForm<T extends FieldValues>({
  form,
  action,
  fields,
  successMessage,
  successHref,
  cancelHref,
  children,
}: {
  form: UseFormReturn<T>;
  action: (values: T) => Promise<MutationResult>;
  /** Campos do formulário: erro da API em outro campo vira aviso geral. */
  fields: readonly Path<T>[];
  successMessage: string;
  successHref: (id?: string) => string;
  cancelHref: string;
  children: ReactNode;
}) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [message, setMessage] = useState<string>();
  const [saved, setSaved] = useState(false);
  useUnsavedWarning(form.formState.isDirty && !saved);

  const submit = form.handleSubmit((values) => {
    setMessage(undefined);
    startTransition(async () => {
      const result = await action(values);
      if (result.ok) {
        setSaved(true);
        toast.success(successMessage);
        router.push(successHref(result.id));
        router.refresh();
        return;
      }
      let placed = false;
      for (const field of fields) {
        const error = result.fieldErrors[field];
        if (!error) continue;
        form.setError(field, { message: error }, { shouldFocus: !placed });
        placed = true;
      }
      // Erro em campo que a tela não tem: mostra o motivo, não só o título.
      if (!placed) {
        setMessage(Object.values(result.fieldErrors)[0] ?? result.message);
      }
    });
  });

  return (
    <form onSubmit={submit} noValidate className="flex flex-col gap-5">
      {message ? <Alert tone="error">{message}</Alert> : null}
      {children}
      <div className="flex gap-2">
        <Button type="submit" disabled={pending}>
          {pending ? "Salvando…" : "Salvar"}
        </Button>
        <Button asChild variant="ghost">
          <Link href={cancelHref}>Cancelar</Link>
        </Button>
      </div>
    </form>
  );
}
