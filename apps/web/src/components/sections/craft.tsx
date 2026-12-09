import { CrochetFlower, Sparkle } from "@/components/shared/ornaments";
import { Reveal } from "@/components/shared/reveal";
import { SectionHeading } from "@/components/shared/section-heading";
import { SousplatArt } from "@/components/shared/sousplat-art";
import { craftSection } from "@/content/landing";

export function Craft() {
  return (
    <section
      id="feito-a-mao"
      aria-labelledby="feito-a-mao-titulo"
      className="scallop-both relative overflow-hidden bg-berry bg-polka-light text-primary-foreground"
    >
      {/* Sousplat grande saindo pela lateral */}
      <div
        aria-hidden="true"
        className="parallax pointer-events-none absolute top-1/2 -right-40 hidden w-[34rem] -translate-y-1/2 opacity-90 lg:block"
        style={{ "--speed": 0.06 } as React.CSSProperties}
      >
        <SousplatArt tone="perola" className="animate-spin-slow" />
      </div>
      <Sparkle
        aria-hidden="true"
        className="absolute top-16 left-[6%] size-7 animate-twinkle text-gold-soft"
      />

      <div className="relative mx-auto max-w-6xl px-5 py-20 md:px-8 md:py-28">
        <div className="lg:max-w-[58%]">
          <Reveal>
            <SectionHeading
              id="feito-a-mao-titulo"
              eyebrow={craftSection.eyebrow}
              title={craftSection.title}
              lead={craftSection.lead}
              tone="inverted"
            />
          </Reveal>

          <ul className="mt-12 flex flex-col gap-5">
            {craftSection.details.map((detail, index) => (
              <Reveal
                as="li"
                key={detail.term}
                from="left"
                delay={index * 110}
                className="flex flex-col gap-4 rounded-3xl border-2 border-primary-foreground/20 bg-primary-foreground/8 p-6 sm:flex-row sm:items-center sm:gap-6"
              >
                <p className="flex shrink-0 items-center gap-2 font-script text-[2.75rem] leading-none text-gold-soft sm:w-44">
                  {detail.term}
                </p>
                <div className="flex flex-col gap-1.5">
                  <h3 className="flex items-center gap-2 text-2xl">
                    {detail.title}
                    <CrochetFlower className="size-5 text-rose" />
                  </h3>
                  <p className="text-primary-foreground/85">
                    {detail.description}
                  </p>
                </div>
              </Reveal>
            ))}
          </ul>
        </div>
      </div>
    </section>
  );
}
