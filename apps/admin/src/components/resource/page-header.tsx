import Link from "next/link";
import type { ReactNode } from "react";

export type Crumb = { label: string; href?: string };

/** Trilha, título, descrição e a ação principal da página. */
export function PageHeader({
  title,
  description,
  crumbs,
  actions,
}: {
  title: string;
  description?: ReactNode;
  crumbs?: Crumb[];
  actions?: ReactNode;
}) {
  return (
    <header className="flex flex-col gap-2">
      {crumbs ? (
        <nav aria-label="Trilha">
          <ol className="flex flex-wrap gap-1.5 text-small text-muted-foreground">
            {crumbs.map((crumb) => (
              <li
                key={crumb.label}
                className="flex gap-1.5 not-first:before:content-['/']"
              >
                {crumb.href ? (
                  <Link href={crumb.href} className="text-link">
                    {crumb.label}
                  </Link>
                ) : (
                  <span aria-current="page">{crumb.label}</span>
                )}
              </li>
            ))}
          </ol>
        </nav>
      ) : null}
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-3xl">{title}</h1>
          {description ? (
            <p className="mt-1 text-muted-foreground">{description}</p>
          ) : null}
        </div>
        {actions ? <div className="flex flex-wrap gap-2">{actions}</div> : null}
      </div>
    </header>
  );
}
