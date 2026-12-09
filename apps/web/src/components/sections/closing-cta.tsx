import {
  Bow,
  CrochetFlower,
  Heart,
  Sparkle,
} from "@/components/shared/ornaments";
import { Reveal } from "@/components/shared/reveal";
import { WhatsAppLink } from "@/components/shared/whatsapp-link";
import { closingCta } from "@/content/landing";

export function ClosingCta() {
  return (
    <section
      aria-labelledby="fechamento-titulo"
      className="scallop-top relative overflow-hidden bg-primary bg-polka-light text-primary-foreground"
    >
      <div aria-hidden="true" className="pointer-events-none absolute inset-0">
        <CrochetFlower className="absolute top-14 left-[8%] size-16 animate-float text-accent" />
        <Heart className="absolute right-[10%] bottom-16 size-10 animate-float text-accent [animation-delay:1.5s]" />
        <Sparkle className="absolute top-20 right-[18%] size-7 animate-twinkle text-gold-soft" />
        <Sparkle className="absolute bottom-24 left-[20%] size-5 animate-twinkle text-gold-soft [animation-delay:1.1s]" />
      </div>

      <Reveal
        from="zoom"
        className="relative mx-auto flex max-w-3xl flex-col items-center gap-6 px-5 pt-20 pb-28 text-center md:px-8 md:pt-28 md:pb-36"
      >
        <Bow className="w-24 text-primary-foreground" />
        <h2 id="fechamento-titulo" className="text-title">
          {closingCta.title}
        </h2>
        <p className="text-lead text-primary-foreground">{closingCta.lead}</p>
        <WhatsAppLink>{closingCta.cta}</WhatsAppLink>
      </Reveal>
    </section>
  );
}
