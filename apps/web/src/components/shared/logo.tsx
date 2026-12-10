import { cn } from "@perola-atelie/ui/lib/utils";
import Link from "next/link";

type LogoProps = {
  className?: string;
  tone?: "default" | "inverted";
};

/** Marca: "Pérola" em letra cursiva, com uma pérola no lugar do pingo, e "ateliê" em caixa alta. */
export function Logo({ className, tone = "default" }: LogoProps) {
  return (
    <Link
      href="/"
      className={cn(
        "group inline-flex flex-col items-start rounded-lg leading-none outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
        tone === "inverted" ? "text-primary-foreground" : "text-primary",
        className,
      )}
    >
      <span className="flex items-center gap-1.5">
        <span className="font-script text-[2.5rem] leading-none">Pérola</span>
        <span
          aria-hidden="true"
          className="pearl size-3 transition-transform duration-300 group-hover:scale-125"
        />
      </span>
      <span
        className={cn(
          "eyebrow -mt-1 pl-0.5 text-[0.625rem]",
          tone === "inverted" ? "text-gold-soft" : "text-foreground",
        )}
      >
        ateliê de crochê
      </span>
      <span className="sr-only"> — página inicial</span>
    </Link>
  );
}
