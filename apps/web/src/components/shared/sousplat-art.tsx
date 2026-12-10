import { cn } from "@perola-atelie/ui/lib/utils";

const CENTER = 200;

const palettes = {
  /** Rosa com bico pérola: a peça principal da marca. */
  rosa: {
    edge: "var(--card)",
    outer: "var(--primary)",
    middle: "var(--accent)",
    inner: "var(--rose)",
    stitch: "var(--card)",
    hole: "rgb(122 20 68 / 0.3)",
  },
  /** Pérola com bico rosa: variação clara. */
  perola: {
    edge: "var(--rose)",
    outer: "var(--card)",
    middle: "var(--accent)",
    inner: "var(--card)",
    stitch: "var(--rose)",
    hole: "rgb(216 27 96 / 0.24)",
  },
} as const;

export type SousplatTone = keyof typeof palettes;

type SousplatArtProps = {
  className?: string;
  tone?: SousplatTone;
  /** Desenha a xícara de louça sobre o sousplat (o kit). */
  withCup?: boolean;
  /** Descrição para leitores de tela. Sem ela a ilustração é decorativa. */
  title?: string;
};

function round(value: number): number {
  return Math.round(value * 100) / 100;
}

/** Ponto num círculo de raio `radius`, com 0° no topo e sentido horário. */
function polar(radius: number, angle: number): { x: number; y: number } {
  const radians = ((angle - 90) * Math.PI) / 180;
  return {
    x: round(CENTER + radius * Math.cos(radians)),
    y: round(CENTER + radius * Math.sin(radians)),
  };
}

function ring(count: number, offset = 0): number[] {
  return Array.from({ length: count }, (_, index) =>
    round((360 / count) * index + offset),
  );
}

/**
 * Sousplat de crochê visto de cima, desenhado em código.
 * Faz o papel de foto do produto enquanto as fotos reais não chegam.
 */
export function SousplatArt({
  className,
  tone = "rosa",
  withCup = false,
  title,
}: SousplatArtProps) {
  const colors = palettes[tone];
  return (
    <svg
      viewBox="0 0 400 400"
      className={cn("h-auto w-full", className)}
      xmlns="http://www.w3.org/2000/svg"
      role={title ? "img" : undefined}
      aria-label={title}
      aria-hidden={title ? undefined : true}
    >
      {/* Bico: meias-luas em volta da peça */}
      {ring(24).map((angle) => {
        const point = polar(170, angle);
        return (
          <circle
            key={`bico-${angle}`}
            cx={point.x}
            cy={point.y}
            r={24}
            fill={colors.edge}
            stroke={colors.outer}
            strokeWidth={1.5}
          />
        );
      })}
      {ring(24).map((angle) => {
        const point = polar(181, angle);
        return (
          <circle
            key={`furo-bico-${angle}`}
            cx={point.x}
            cy={point.y}
            r={5.5}
            fill={colors.hole}
          />
        );
      })}

      {/* Voltas de fora para dentro */}
      <circle cx={CENTER} cy={CENTER} r={164} fill={colors.outer} />
      <circle
        cx={CENTER}
        cy={CENTER}
        r={156}
        fill="none"
        stroke={colors.stitch}
        strokeOpacity={0.7}
        strokeWidth={3}
        strokeLinecap="round"
        strokeDasharray="1 8"
      />
      {ring(36).map((angle) => (
        <ellipse
          key={`vazado-${angle}`}
          cx={CENTER}
          cy={CENTER - 140}
          rx={4.5}
          ry={9}
          fill={colors.hole}
          transform={`rotate(${angle} ${CENTER} ${CENTER})`}
        />
      ))}

      <circle cx={CENTER} cy={CENTER} r={124} fill={colors.middle} />
      <circle
        cx={CENTER}
        cy={CENTER}
        r={117}
        fill="none"
        stroke={colors.outer}
        strokeOpacity={0.55}
        strokeWidth={2.5}
        strokeLinecap="round"
        strokeDasharray="1 7"
      />
      {/* Leques: pétalas da volta do meio */}
      {ring(18, 10).map((angle) => {
        const point = polar(100, angle);
        return (
          <circle
            key={`leque-${angle}`}
            cx={point.x}
            cy={point.y}
            r={13}
            fill={colors.inner}
            stroke={colors.stitch}
            strokeOpacity={0.8}
            strokeWidth={1.5}
          />
        );
      })}

      <circle cx={CENTER} cy={CENTER} r={86} fill={colors.inner} />
      <circle
        cx={CENTER}
        cy={CENTER}
        r={78}
        fill="none"
        stroke={colors.stitch}
        strokeOpacity={0.75}
        strokeWidth={2.5}
        strokeLinecap="round"
        strokeDasharray="1 7"
      />
      {ring(16).map((angle) => {
        const point = polar(62, angle);
        return (
          <circle
            key={`furo-centro-${angle}`}
            cx={point.x}
            cy={point.y}
            r={4}
            fill={colors.hole}
          />
        );
      })}
      <circle cx={CENTER} cy={CENTER} r={44} fill={colors.middle} />
      <circle
        cx={CENTER}
        cy={CENTER}
        r={36}
        fill="none"
        stroke={colors.outer}
        strokeOpacity={0.6}
        strokeWidth={2.5}
        strokeLinecap="round"
        strokeDasharray="1 6"
      />
      <circle cx={CENTER} cy={CENTER} r={14} fill={colors.outer} />

      {withCup ? <Cup /> : null}
    </svg>
  );
}

/** Só a xícara, no mesmo enquadramento do sousplat, para sobrepor sem girar junto. */
export function CupArt({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 400 400"
      className={cn("h-auto w-full", className)}
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
    >
      <Cup />
    </svg>
  );
}

/** Xícara de louça vista de cima, com filete dourado e café. */
function Cup() {
  return (
    <g>
      {/* Sombra da xícara sobre o crochê */}
      <ellipse
        cx={CENTER + 6}
        cy={CENTER + 10}
        rx={92}
        ry={90}
        fill="rgb(74 16 48 / 0.22)"
      />
      {/* Asa */}
      <g transform={`rotate(38 ${CENTER} ${CENTER})`}>
        <rect
          x={CENTER + 70}
          y={CENTER - 21}
          width={56}
          height={42}
          rx={21}
          fill="var(--card)"
          stroke="var(--gold)"
          strokeWidth={2}
        />
        <rect
          x={CENTER + 82}
          y={CENTER - 9}
          width={30}
          height={18}
          rx={9}
          fill="rgb(74 16 48 / 0.2)"
        />
      </g>
      {/* Corpo e filete dourado */}
      <circle cx={CENTER} cy={CENTER} r={88} fill="var(--card)" />
      <circle
        cx={CENTER}
        cy={CENTER}
        r={86.5}
        fill="none"
        stroke="var(--gold)"
        strokeWidth={3}
      />
      {/* Café */}
      <circle cx={CENTER} cy={CENTER} r={73} fill="#6b3f2a" />
      <circle
        cx={CENTER}
        cy={CENTER}
        r={73}
        fill="none"
        stroke="#4a2a1b"
        strokeOpacity={0.5}
        strokeWidth={5}
      />
      {/* Coração de espuma */}
      <path
        d="M200 228c-28-18-42-33-42-50 0-13 10-22 22-22 8 0 15 4 20 11 5-7 12-11 20-11 12 0 22 9 22 22 0 17-14 32-42 50z"
        fill="#f3ddc4"
      />
      <path
        d="M200 216c-18-12-27-22-27-33 0-8 6-13 13-13 6 0 11 3 14 9 3-6 8-9 14-9 7 0 13 5 13 13 0 11-9 21-27 33z"
        fill="#e9c7a3"
        fillOpacity={0.7}
      />
      {/* Brilho da louça */}
      <path
        d="M134 150a84 84 0 0 1 40-32"
        fill="none"
        stroke="#ffffff"
        strokeWidth={5}
        strokeLinecap="round"
        strokeOpacity={0.9}
      />
    </g>
  );
}
