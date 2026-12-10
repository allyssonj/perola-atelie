import { Button } from "@perola-atelie/ui/components/button";
import { ArrowDownIcon } from "lucide-react";
import {
  Bow,
  CrochetFlower,
  Heart,
  Sparkle,
} from "@/components/shared/ornaments";
import { CupArt, SousplatArt } from "@/components/shared/sousplat-art";
import { WhatsAppLink } from "@/components/shared/whatsapp-link";
import { hero } from "@/content/landing";

export function Hero() {
  return (
    <section
      aria-labelledby="hero-title"
      className="relative overflow-hidden bg-polka"
    >
      {/* Enfeites soltos: andam em outra velocidade ao rolar */}
      <div aria-hidden="true" className="pointer-events-none absolute inset-0">
        <div
          className="parallax absolute top-24 left-[4%] hidden md:block"
          style={{ "--speed": -0.18 } as React.CSSProperties}
        >
          <CrochetFlower className="size-14 animate-float text-rose" />
        </div>
        <div
          className="parallax absolute top-[20%] left-[51%] hidden lg:block"
          style={{ "--speed": -0.3 } as React.CSSProperties}
        >
          <Heart className="size-7 animate-float text-primary [animation-delay:1.2s]" />
        </div>
        <div
          className="parallax absolute top-10 right-[6%]"
          style={{ "--speed": -0.12 } as React.CSSProperties}
        >
          <Sparkle className="size-8 animate-twinkle text-gold" />
        </div>
        <div
          className="parallax absolute bottom-24 left-[10%]"
          style={{ "--speed": -0.24 } as React.CSSProperties}
        >
          <Sparkle className="size-5 animate-twinkle text-gold [animation-delay:1.6s]" />
        </div>
      </div>

      <div className="relative mx-auto grid max-w-6xl items-center gap-14 px-5 pt-12 pb-20 md:px-8 lg:grid-cols-[1.05fr_0.95fr] lg:gap-10 lg:pt-20 lg:pb-28">
        <div className="flex flex-col items-start">
          <p className="eyebrow inline-flex items-center gap-2 rounded-full border-2 border-border bg-card py-2 pr-4 pl-3 text-primary-deep">
            <Bow className="w-7 text-primary" />
            {hero.eyebrow}
          </p>

          <h1 id="hero-title" className="mt-6 text-display">
            {hero.titleStart}{" "}
            <span className="relative inline-block whitespace-nowrap">
              <em className="font-script text-[1.22em] leading-none font-normal text-primary not-italic">
                {hero.titleEmphasis}
              </em>
              {/* Risco à mão embaixo da palavra de ênfase */}
              <svg
                aria-hidden="true"
                viewBox="0 0 300 18"
                preserveAspectRatio="none"
                className="absolute -bottom-2 left-0 h-3 w-full text-gold"
              >
                <path
                  d="M4 12c48-9 96-10 146-6s98 6 146-2"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="4"
                  strokeLinecap="round"
                />
              </svg>
            </span>
          </h1>

          <p className="mt-7 max-w-xl text-lead text-muted-foreground">
            {hero.lead}
          </p>

          <div className="mt-8 flex w-full flex-col gap-3 sm:w-auto sm:flex-row">
            <WhatsAppLink>{hero.primaryCta}</WhatsAppLink>
            <Button asChild variant="outline" size="lg">
              <a href="#produtos">
                {hero.secondaryCta}
                <ArrowDownIcon aria-hidden="true" />
              </a>
            </Button>
          </div>

          <ul className="mt-8 flex flex-wrap gap-x-5 gap-y-2">
            {hero.facts.map((fact) => (
              <li key={fact} className="flex items-center gap-2 font-medium">
                <Heart className="size-3.5 text-primary" />
                {fact}
              </li>
            ))}
          </ul>
        </div>

        <div className="relative mx-auto w-full max-w-md lg:max-w-none">
          {/* Halo atrás da peça */}
          <div
            aria-hidden="true"
            className="absolute inset-[4%] rounded-full bg-accent"
          />
          <div className="relative drop-shadow-[0_28px_36px_rgb(122_20_68/0.28)]">
            <div className="scroll-spin">
              <SousplatArt title="Ilustração de um sousplat de crochê rosa, visto de cima, com uma xícara de louça branca de filete dourado e café com coração de espuma" />
            </div>
            <CupArt className="absolute inset-0" />
          </div>

          <Bow className="absolute -top-3 left-1/2 w-28 -translate-x-1/2 -rotate-6 text-primary drop-shadow-md md:w-32" />

          {/* Selo redondo */}
          <div
            aria-hidden="true"
            className="absolute -right-1 bottom-2 size-28 md:right-0 md:bottom-6 md:size-32"
          >
            <svg
              aria-hidden="true"
              viewBox="0 0 120 120"
              className="size-full animate-spin-slow [animation-duration:28s]"
            >
              <circle cx="60" cy="60" r="59" fill="var(--card)" />
              <circle
                cx="60"
                cy="60"
                r="56"
                fill="none"
                stroke="var(--primary)"
                strokeWidth="1.5"
                strokeDasharray="1 5"
                strokeLinecap="round"
              />
              <defs>
                <path
                  id="selo-circulo"
                  d="M60 60m-42 0a42 42 0 1 1 84 0a42 42 0 1 1-84 0"
                />
              </defs>
              <text
                fill="var(--primary-deep)"
                fontSize="10.5"
                fontWeight="700"
                className="font-sans uppercase"
              >
                <textPath href="#selo-circulo" textLength="256">
                  feito à mão ✿ ponto por ponto ✿
                </textPath>
              </text>
            </svg>
            <Heart className="absolute top-1/2 left-1/2 size-8 -translate-x-1/2 -translate-y-1/2 text-primary" />
          </div>
        </div>
      </div>
    </section>
  );
}
