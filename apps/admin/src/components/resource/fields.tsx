import { Label } from "@perola-atelie/ui/components/label";
import { Textarea } from "@perola-atelie/ui/components/textarea";
import { type ComponentProps, type ReactNode, useId } from "react";

/** Caixa de marcar com rótulo clicável e texto de apoio. */
export function Checkbox({
  label,
  hint,
  ...props
}: Omit<ComponentProps<"input">, "type"> & {
  label: ReactNode;
  hint?: ReactNode;
}) {
  const id = useId();
  return (
    <div className="flex items-start gap-2.5 text-small">
      <input
        id={id}
        type="checkbox"
        aria-describedby={hint ? `${id}-hint` : undefined}
        className="mt-0.5 size-4.5 shrink-0 accent-primary"
        {...props}
      />
      <div>
        <label htmlFor={id} className="font-medium">
          {label}
        </label>
        {hint ? (
          <p id={`${id}-hint`} className="text-muted-foreground">
            {hint}
          </p>
        ) : null}
      </div>
    </div>
  );
}

export function FieldGroup({
  legend,
  error,
  children,
}: {
  legend: string;
  error?: string;
  children: ReactNode;
}) {
  const id = useId();
  return (
    <fieldset
      aria-describedby={error ? id : undefined}
      // min-w-0: fieldset nasce com min-width do conteúdo e estoura a tela no celular.
      className="flex min-w-0 flex-col gap-3 rounded-xl border border-border bg-card p-4"
    >
      <legend className="px-1 font-semibold">{legend}</legend>
      {children}
      {error ? (
        <p id={id} role="alert" className="text-small text-destructive">
          {error}
        </p>
      ) : null}
    </fieldset>
  );
}

function Message({ id, error, hint }: Record<string, ReactNode>) {
  return error ? (
    <p id={id as string} className="text-small font-medium text-destructive">
      {error}
    </p>
  ) : hint ? (
    <p id={id as string} className="text-small text-muted-foreground">
      {hint}
    </p>
  ) : null;
}

type Extra = { label: string; hint?: ReactNode; error?: string };

export function SelectField({
  label,
  hint,
  error,
  options,
  ...props
}: ComponentProps<"select"> &
  Extra & { options: { value: string; label: string }[] }) {
  const id = useId();
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <select
        id={id}
        aria-invalid={error ? true : undefined}
        aria-describedby={error || hint ? `${id}-text` : undefined}
        className="h-11 rounded-xl border-2 border-input bg-card px-3 outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        {...props}
      >
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
      <Message id={`${id}-text`} error={error} hint={hint} />
    </div>
  );
}

export function TextareaField({
  label,
  hint,
  error,
  ...props
}: ComponentProps<typeof Textarea> & Extra) {
  const id = useId();
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <Textarea
        id={id}
        aria-invalid={error ? true : undefined}
        aria-describedby={error || hint ? `${id}-text` : undefined}
        {...props}
      />
      <Message id={`${id}-text`} error={error} hint={hint} />
    </div>
  );
}
