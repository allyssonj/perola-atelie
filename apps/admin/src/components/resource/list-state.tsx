"use client";

import { cn } from "@perola-atelie/ui/lib/utils";
import {
  createContext,
  type ReactNode,
  type TransitionStartFunction,
  useContext,
  useTransition,
} from "react";

const ListContext = createContext<{
  pending: boolean;
  startTransition?: TransitionStartFunction;
}>({ pending: false });

export const useListState = () => useContext(ListContext);

/**
 * Junta filtros e tabela de uma lista: enquanto o servidor responde a uma
 * mudança na URL, a tabela fica marcada como ocupada.
 */
export function ListState({ children }: { children: ReactNode }) {
  const [pending, startTransition] = useTransition();
  return (
    <ListContext value={{ pending, startTransition }}>
      <div className="flex flex-col gap-4">{children}</div>
    </ListContext>
  );
}

export function Busy({ children }: { children: ReactNode }) {
  const { pending } = useListState();
  return (
    <div
      aria-busy={pending}
      className={cn("transition-opacity", pending && "opacity-60")}
    >
      {children}
    </div>
  );
}
