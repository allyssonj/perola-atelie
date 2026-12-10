import type { ReactNode } from "react";

/** Moldura das telas de entrada: cartão centralizado com o nome do painel. */
export function AuthShell({
  title,
  description,
  children,
  footer,
}: {
  title: string;
  description?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
}) {
  return (
    <main className="flex min-h-dvh items-center justify-center px-4 py-10">
      <div className="w-full max-w-md">
        <p className="mb-6 text-center font-heading text-xl text-primary-deep">
          Pérola Ateliê <span className="text-muted-foreground">· Painel</span>
        </p>
        <div className="rounded-2xl border border-border bg-card p-6 shadow-soft sm:p-8">
          <h1 className="text-2xl">{title}</h1>
          {description ? (
            <p className="mt-2 text-small text-muted-foreground">
              {description}
            </p>
          ) : null}
          <div className="mt-6">{children}</div>
        </div>
        {footer ? (
          <p className="mt-5 text-center text-small text-muted-foreground">
            {footer}
          </p>
        ) : null}
      </div>
    </main>
  );
}
