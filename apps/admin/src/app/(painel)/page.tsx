import type { Metadata } from "next";
import { requireSession } from "@/lib/session";

export const metadata: Metadata = { title: "Dashboard" };

const upcoming = [
  {
    title: "Mensagens",
    text: "As mensagens do formulário de contato chegam aqui.",
  },
  { title: "Catálogo", text: "Produtos, variações e fotos." },
  { title: "Estoque", text: "Entradas, saídas e o que está acabando." },
] as const;

export default async function DashboardPage() {
  const { user } = await requireSession();

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6">
      <header>
        <h1 className="text-3xl">Olá, {user.name.split(" ")[0]}!</h1>
        <p className="mt-1 text-muted-foreground">
          Este é o painel da Pérola Ateliê. Os módulos abaixo chegam nas
          próximas etapas.
        </p>
      </header>

      <ul className="grid gap-4 sm:grid-cols-3">
        {upcoming.map((item) => (
          <li
            key={item.title}
            className="rounded-xl border border-dashed border-border bg-card p-4"
          >
            <p className="text-eyebrow font-semibold tracking-widest text-muted-foreground uppercase">
              Em breve
            </p>
            <h2 className="mt-1 text-xl">{item.title}</h2>
            <p className="mt-1 text-small text-muted-foreground">{item.text}</p>
          </li>
        ))}
      </ul>
    </div>
  );
}
