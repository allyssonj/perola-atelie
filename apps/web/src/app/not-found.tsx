import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import Link from "next/link";
import { SousplatArt } from "@/components/shared/sousplat-art";

export const metadata: Metadata = {
  title: "Página não encontrada",
  robots: { index: false },
};

export default function NotFound() {
  return (
    <section className="bg-polka">
      <div className="mx-auto flex max-w-xl flex-col items-center gap-6 px-5 py-24 text-center">
        <SousplatArt className="w-44" />
        <h1 className="text-title">Esse ponto escapou da agulha</h1>
        <p className="text-lead text-muted-foreground">
          A página que você procurou não existe ou mudou de lugar.
        </p>
        <Button asChild size="lg">
          <Link href="/">Voltar para o início</Link>
        </Button>
      </div>
    </section>
  );
}
