import { cn } from "@perola-atelie/ui/lib/utils";
import { Heart } from "./ornaments";

type SectionHeadingProps = {
  id: string;
  eyebrow: string;
  title: string;
  lead?: string;
  align?: "left" | "center";
  /** Use em faixas de fundo escuro. */
  tone?: "default" | "inverted";
  className?: string;
};

export function SectionHeading({
  id,
  eyebrow,
  title,
  lead,
  align = "left",
  tone = "default",
  className,
}: SectionHeadingProps) {
  const inverted = tone === "inverted";

  return (
    <div
      className={cn(
        "flex max-w-2xl flex-col gap-4",
        align === "center" && "mx-auto items-center text-center",
        className,
      )}
    >
      <p
        className={cn(
          "eyebrow flex items-center gap-2",
          inverted ? "text-gold-soft" : "text-primary-deep",
        )}
      >
        <Heart className="size-3" />
        {eyebrow}
      </p>
      <h2 id={id} className="text-title">
        {title}
      </h2>
      {lead ? (
        <p
          className={cn(
            "text-lead",
            inverted ? "text-primary-foreground/85" : "text-muted-foreground",
          )}
        >
          {lead}
        </p>
      ) : null}
    </div>
  );
}
