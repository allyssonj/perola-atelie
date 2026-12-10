import Link from "next/link";

export default function NotFound() {
  return (
    <div className="mx-auto flex max-w-md flex-col items-start gap-3 py-10">
      <h1 className="text-3xl">Página não encontrada</h1>
      <p className="text-muted-foreground">
        O endereço não existe ou mudou de lugar.
      </p>
      <Link href="/" className="text-link">
        Voltar ao dashboard
      </Link>
    </div>
  );
}
