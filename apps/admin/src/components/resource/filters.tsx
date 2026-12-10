"use client";

import { Button } from "@perola-atelie/ui/components/button";
import { SearchIcon, XIcon } from "lucide-react";
import { parseAsInteger, parseAsString, useQueryStates } from "nuqs";
import { type ReactNode, useEffect, useId, useRef } from "react";
import { useListState } from "./list-state";

const control =
  "h-10 rounded-xl border-2 border-input bg-card px-3 text-small outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50";

/** Um filtro na URL. Mudar qualquer filtro volta para a primeira página. */
function useFilter(name: string) {
  const { startTransition } = useListState();
  const [state, setState] = useQueryStates(
    { [name]: parseAsString, page: parseAsInteger },
    { shallow: false, history: "push", startTransition },
  );
  const value = (state[name] as string | null) ?? "";
  const set = (next: string, replace = false) =>
    setState(
      { [name]: next || null, page: null },
      replace ? { history: "replace" } : undefined,
    );
  return [value, set] as const;
}

export function SearchInput({ label = "Buscar" }: { label?: string }) {
  const id = useId();
  const [value, set] = useFilter("q");
  const input = useRef<HTMLInputElement>(null);

  // Segue a URL (limpar, voltar); enquanto a pessoa digita, quem manda é o campo.
  useEffect(() => {
    const field = input.current;
    if (field && field !== document.activeElement) field.value = value;
  }, [value]);
  useEffect(() => () => clearTimeout(timer), []);

  return (
    <div className="flex min-w-52 flex-1 flex-col gap-1">
      <label htmlFor={id} className="text-small font-medium">
        {label}
      </label>
      <div className="relative">
        <SearchIcon
          aria-hidden="true"
          className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
        />
        <input
          id={id}
          ref={input}
          type="search"
          // Sem `value`: a URL atrasa em relação à digitação.
          defaultValue={value}
          maxLength={100}
          // Espera a pessoa parar de digitar antes de consultar.
          onChange={(event) => debounce(() => set(event.target.value, true))}
          className={`${control} w-full pl-9`}
        />
      </div>
    </div>
  );
}

let timer: ReturnType<typeof setTimeout> | undefined;
function debounce(run: () => void) {
  clearTimeout(timer);
  timer = setTimeout(run, 300);
}

export function FilterSelect({
  name,
  label,
  options,
}: {
  name: string;
  label: string;
  options: { value: string; label: string }[];
}) {
  const id = useId();
  const [value, set] = useFilter(name);
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={id} className="text-small font-medium">
        {label}
      </label>
      <select
        id={id}
        value={value}
        onChange={(event) => set(event.target.value)}
        className={control}
      >
        <option value="">Todos</option>
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    </div>
  );
}

function DateFilter({ name, label }: { name: string; label: string }) {
  const id = useId();
  const [value, set] = useFilter(name);
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={id} className="text-small font-medium">
        {label}
      </label>
      <input
        id={id}
        type="date"
        value={value}
        onChange={(event) => set(event.target.value)}
        className={control}
      />
    </div>
  );
}

export function FilterDateRange() {
  return (
    <>
      <DateFilter name="from" label="De" />
      <DateFilter name="to" label="Até" />
    </>
  );
}

/** Barra de filtros da página. `names` são os parâmetros que "Limpar" apaga. */
export function FilterBar({
  names,
  children,
}: {
  names: string[];
  children: ReactNode;
}) {
  const { startTransition } = useListState();
  const [state, setState] = useQueryStates(
    Object.fromEntries(
      [...names, "q", "page"].map((name) => [name, parseAsString]),
    ),
    { shallow: false, history: "push", startTransition },
  );
  const dirty = [...names, "q"].some((name) => state[name]);

  return (
    <search className="flex flex-wrap items-end gap-3">
      {children}
      {dirty ? (
        <Button
          type="button"
          variant="ghost"
          size="sm"
          onClick={() => {
            clearTimeout(timer);
            setState(null);
          }}
        >
          <XIcon aria-hidden="true" />
          Limpar filtros
        </Button>
      ) : null}
    </search>
  );
}
