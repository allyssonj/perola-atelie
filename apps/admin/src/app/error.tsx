"use client";

import { Button } from "@perola-atelie/ui/components/button";

export default function RootError({
  reset,
}: {
  error: Error;
  reset: () => void;
}) {
  return (
    <main
      className="flex min-h-dvh flex-col items-center justify-center gap-3 px-4 text-center"
      role="alert"
    >
      <h1 className="text-3xl">Não foi possível carregar</h1>
      <p className="text-muted-foreground">
        O servidor não respondeu como esperado. Tente de novo em instantes.
      </p>
      <Button onClick={reset}>Tentar de novo</Button>
    </main>
  );
}
