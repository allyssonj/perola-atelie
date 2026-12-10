"use client";

import { Button } from "@perola-atelie/ui/components/button";

/** Falha inesperada no painel (ex.: API fora do ar). Sem detalhes técnicos na tela. */
export default function PanelError({
  reset,
}: {
  error: Error;
  reset: () => void;
}) {
  return (
    <div
      className="mx-auto flex max-w-md flex-col items-start gap-3 py-10"
      role="alert"
    >
      <h1 className="text-3xl">Não foi possível carregar</h1>
      <p className="text-muted-foreground">
        O servidor não respondeu como esperado. Tente de novo em instantes; se
        continuar, avise quem cuida do sistema.
      </p>
      <Button onClick={reset}>Tentar de novo</Button>
    </div>
  );
}
