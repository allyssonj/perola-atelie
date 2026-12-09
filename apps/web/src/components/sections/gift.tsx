import { Bow, Heart, Sparkle } from "@/components/shared/ornaments";
import { Reveal } from "@/components/shared/reveal";
import { SectionHeading } from "@/components/shared/section-heading";
import { WhatsAppLink } from "@/components/shared/whatsapp-link";
import { giftSection } from "@/content/landing";

/** Caixa de presente vista de cima: fita em cruz e laço no meio. */
function GiftBox() {
  return (
    <div
      aria-hidden="true"
      className="relative mx-auto aspect-square w-full max-w-80 -rotate-6 rounded-[2.5rem] border-2 border-border bg-card bg-polka shadow-soft"
    >
      <span className="absolute inset-y-0 left-1/2 w-12 -translate-x-1/2 bg-primary" />
      <span className="absolute inset-x-0 top-1/2 h-12 -translate-y-1/2 bg-primary" />
      <span className="absolute inset-y-0 left-1/2 w-1 -translate-x-[1.1rem] bg-primary-foreground/35" />
      <span className="absolute inset-x-0 top-1/2 h-1 -translate-y-[1.1rem] bg-primary-foreground/35" />
      <Bow className="absolute top-1/2 left-1/2 w-44 -translate-x-1/2 -translate-y-[58%] text-primary-deep drop-shadow-lg" />
      <Sparkle className="absolute -top-5 -right-4 size-10 animate-twinkle text-gold" />
      <Heart className="absolute -bottom-4 -left-3 size-9 animate-float text-primary" />
    </div>
  );
}

export function Gift() {
  return (
    <section
      aria-labelledby="presente-titulo"
      className="relative overflow-hidden py-20 md:py-28"
    >
      <div className="mx-auto grid max-w-6xl items-center gap-14 px-5 md:px-8 lg:grid-cols-[0.8fr_1.2fr]">
        <Reveal from="zoom">
          <GiftBox />
        </Reveal>

        <Reveal from="right" className="flex flex-col items-start gap-8">
          <SectionHeading
            id="presente-titulo"
            eyebrow={giftSection.eyebrow}
            title={giftSection.title}
            lead={giftSection.lead}
          />
          <WhatsAppLink message={giftSection.message}>
            {giftSection.cta}
          </WhatsAppLink>
        </Reveal>
      </div>
    </section>
  );
}
