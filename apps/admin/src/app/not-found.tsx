import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = { title: "Página não encontrada" };

export default function NotFound() {
  return (
    <main className="flex min-h-dvh flex-col items-center justify-center gap-3 px-4 text-center">
      <h1 className="text-3xl">Página não encontrada</h1>
      <p className="text-muted-foreground">
        O endereço não existe ou mudou de lugar.
      </p>
      <Link href="/" className="text-link">
        Ir para o painel
      </Link>
    </main>
  );
}
