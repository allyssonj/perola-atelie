import { cn } from "@perola-atelie/ui/lib/utils";
import type { SVGProps } from "react";

/**
 * Enfeites da marca. São todos decorativos: ficam fora da árvore de
 * acessibilidade e herdam a cor do texto (`currentColor`).
 */
type OrnamentProps = Omit<SVGProps<SVGSVGElement>, "children">;

function Ornament({
  className,
  viewBox,
  children,
  ...props
}: OrnamentProps & { viewBox: string; children: React.ReactNode }) {
  return (
    <svg
      viewBox={viewBox}
      className={cn("pointer-events-none shrink-0", className)}
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
      focusable="false"
      {...props}
    >
      {children}
    </svg>
  );
}

/** Laço de fita. */
export function Bow(props: OrnamentProps) {
  return (
    <Ornament viewBox="0 0 96 64" {...props}>
      <path
        d="M48 30C38 14 20 4 8 8c-7 3-7 14-3 24 4 11 14 16 24 14 9-2 15-8 19-16z"
        fill="currentColor"
      />
      <path
        d="M48 30c10-16 28-26 40-22 7 3 7 14 3 24-4 11-14 16-24 14-9-2-15-8-19-16z"
        fill="currentColor"
      />
      <path
        d="M42 38 30 60c-1 2 1 4 3 3l8-4 4 3c2 1 4 0 4-2l1-20z"
        fill="currentColor"
        opacity="0.85"
      />
      <path
        d="M54 38l12 22c1 2-1 4-3 3l-8-4-4 3c-2 1-4 0-4-2l-1-20z"
        fill="currentColor"
        opacity="0.85"
      />
      <path
        d="M14 16c6 4 14 9 22 12M82 16c-6 4-14 9-22 12"
        fill="none"
        stroke="#fff"
        strokeOpacity="0.55"
        strokeWidth="2.5"
        strokeLinecap="round"
      />
      <rect x="39" y="22" width="18" height="18" rx="7" fill="currentColor" />
      <rect
        x="39"
        y="22"
        width="18"
        height="18"
        rx="7"
        fill="#000"
        opacity="0.12"
      />
    </Ornament>
  );
}

/** Coração. */
export function Heart(props: OrnamentProps) {
  return (
    <Ornament viewBox="0 0 32 30" {...props}>
      <path
        d="M16 29C6 21 1 15 1 9c0-5 4-8 8-8 3 0 6 2 7 5 1-3 4-5 7-5 4 0 8 3 8 8 0 6-5 12-15 20z"
        fill="currentColor"
      />
    </Ornament>
  );
}

/** Brilho de quatro pontas. */
export function Sparkle(props: OrnamentProps) {
  return (
    <Ornament viewBox="0 0 32 32" {...props}>
      <path
        d="M16 0c1.5 9 6.5 14.5 16 16-9.5 1.5-14.5 7-16 16-1.5-9-6.5-14.5-16-16 9.5-1.5 14.5-7 16-16z"
        fill="currentColor"
      />
    </Ornament>
  );
}

/** Florzinha de crochê com miolo de pérola. */
export function CrochetFlower(props: OrnamentProps) {
  const petals = [0, 60, 120, 180, 240, 300];

  return (
    <Ornament viewBox="0 0 64 64" {...props}>
      {petals.map((angle) => (
        <ellipse
          key={angle}
          cx="32"
          cy="15"
          rx="10.5"
          ry="13.5"
          fill="currentColor"
          stroke="#fff"
          strokeOpacity="0.7"
          strokeWidth="1.5"
          transform={`rotate(${angle} 32 32)`}
        />
      ))}
      <circle cx="32" cy="32" r="8.5" fill="#fffcfd" />
      <circle cx="29.5" cy="29.5" r="2.5" fill="#fff" />
      <circle
        cx="32"
        cy="32"
        r="8.5"
        fill="none"
        stroke="var(--gold)"
        strokeWidth="1.5"
      />
    </Ornament>
  );
}

/** Fio de pérolas: divisória entre blocos. */
export function PearlString({
  className,
  count = 9,
}: {
  className?: string;
  count?: number;
}) {
  const pearls = Array.from({ length: count }, (_, index) => index);

  return (
    <div
      aria-hidden="true"
      className={cn("flex items-center justify-center gap-1.5", className)}
    >
      {pearls.map((index) => {
        const isCenter = index === Math.floor(count / 2);
        return (
          <span
            key={index}
            className={cn("pearl", isCenter ? "size-4" : "size-2.5")}
          />
        );
      })}
    </div>
  );
}
