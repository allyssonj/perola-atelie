import { Input } from "@perola-atelie/ui/components/input";
import { Label } from "@perola-atelie/ui/components/label";
import { CircleAlertIcon } from "lucide-react";
import { type ComponentProps, type ReactNode, useId } from "react";
import { PasswordInput } from "./password-input";

type TextFieldProps = Omit<ComponentProps<"input">, "id" | "name"> & {
  name: string;
  label: string;
  /** Texto de apoio abaixo do campo. */
  hint?: ReactNode;
  error?: string;
};

/**
 * Campo com rótulo, dica e erro ligados por `aria-describedby`. Para `type="password"`
 * usa o campo com botão de mostrar/ocultar.
 */
export function TextField({
  name,
  label,
  hint,
  error,
  type = "text",
  className,
  "aria-describedby": extraDescribedBy,
  ...props
}: TextFieldProps) {
  const id = useId();
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const describedBy =
    [extraDescribedBy, hint ? hintId : null, error ? errorId : null]
      .filter(Boolean)
      .join(" ") || undefined;

  const common = {
    id,
    name,
    "aria-invalid": error ? true : undefined,
    className,
    ...props,
    "aria-describedby": describedBy,
  };

  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      {type === "password" ? (
        <PasswordInput {...common} />
      ) : (
        <Input type={type} {...common} />
      )}
      {hint ? (
        <p id={hintId} className="text-small text-muted-foreground">
          {hint}
        </p>
      ) : null}
      {error ? (
        <p
          id={errorId}
          className="flex items-start gap-1.5 text-small font-medium text-destructive"
        >
          <CircleAlertIcon
            aria-hidden="true"
            className="mt-0.5 size-4 shrink-0"
          />
          {error}
        </p>
      ) : null}
    </div>
  );
}
