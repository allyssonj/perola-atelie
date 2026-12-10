import Link from "next/link";

export function Forbidden() {
  return (
    <div
      className="mx-auto flex max-w-md flex-col items-start gap-3 py-10"
      role="alert"
    >
      <h1 className="text-3xl">Sem permissão</h1>
      <p className="text-muted-foreground">
        A sua conta não tem acesso a esta página. Se precisar, peça ao super
        admin.
      </p>
      <Link href="/" className="text-link">
        Voltar ao início
      </Link>
    </div>
  );
}
