import { cn } from "@perola-atelie/ui/lib/utils";
import { CircleAlertIcon, CircleCheckIcon, InfoIcon } from "lucide-react";
import type { ReactNode } from "react";

const styles = {
  error: "border-destructive/40 bg-destructive/5 text-destructive",
  success: "border-success/40 bg-success/5 text-success",
  info: "border-border bg-secondary text-foreground",
} as const;

const icons = {
  error: CircleAlertIcon,
  success: CircleCheckIcon,
  info: InfoIcon,
} as const;

type AlertProps = {
  tone?: keyof typeof styles;
  children: ReactNode;
  className?: string;
  id?: string;
};

/** Aviso em linha. Erros são anunciados na hora (`alert`); os demais, com calma (`status`). */
export function Alert({ tone = "info", children, className, id }: AlertProps) {
  const Icon = icons[tone];

  return (
    <div
      id={id}
      role={tone === "error" ? "alert" : "status"}
      className={cn(
        "flex items-start gap-2.5 rounded-xl border px-3.5 py-3 text-small",
        styles[tone],
        className,
      )}
    >
      <Icon aria-hidden="true" className="mt-0.5 size-4 shrink-0" />
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  );
}
