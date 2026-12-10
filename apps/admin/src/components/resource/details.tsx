import { type ReactNode, useId } from "react";

/** Dados em leitura, em seções. */
export function DetailsSection({
  title,
  items,
  children,
}: {
  title: string;
  items?: [label: string, value: ReactNode][];
  children?: ReactNode;
}) {
  const id = useId();
  return (
    <section
      aria-labelledby={id}
      className="flex flex-col gap-4 rounded-xl border border-border bg-card p-5"
    >
      <h2 id={id} className="text-xl">
        {title}
      </h2>
      {items ? (
        <dl className="grid gap-x-6 gap-y-2 text-small sm:grid-cols-[11rem_1fr]">
          {items.map(([label, value]) => (
            <div key={label} className="contents">
              <dt className="text-muted-foreground">{label}</dt>
              <dd className="font-medium break-words">{value}</dd>
            </div>
          ))}
        </dl>
      ) : null}
      {children}
    </section>
  );
}
