import { ChevronDownIcon } from "lucide-react";
import { Bow } from "@/components/shared/ornaments";
import { Reveal } from "@/components/shared/reveal";
import { SectionHeading } from "@/components/shared/section-heading";
import { WhatsAppLink } from "@/components/shared/whatsapp-link";
import { faqSection } from "@/content/landing";

/**
 * Perguntas frequentes com <details> nativo: as respostas ficam no HTML (o
 * buscador lê), funciona sem JavaScript e o teclado já vem de fábrica.
 * O atributo `name` faz abrir uma pergunta fechar a outra.
 */
export function Faq() {
  return (
    <section
      id="duvidas"
      aria-labelledby="duvidas-titulo"
      className="relative py-20 md:py-28"
    >
      <div className="mx-auto grid max-w-6xl gap-12 px-5 md:px-8 lg:grid-cols-[0.8fr_1.2fr]">
        <Reveal
          from="left"
          className="flex flex-col items-start gap-8 lg:sticky lg:top-28 lg:self-start"
        >
          <SectionHeading
            id="duvidas-titulo"
            eyebrow={faqSection.eyebrow}
            title={faqSection.title}
            lead={faqSection.lead}
          />
          <WhatsAppLink message="Olá! Tenho uma dúvida sobre os sousplats de crochê.">
            Perguntar no WhatsApp
          </WhatsAppLink>
          <Bow
            aria-hidden="true"
            className="hidden w-32 -rotate-12 text-accent lg:block"
          />
        </Reveal>

        <div className="flex flex-col gap-3">
          {faqSection.items.map((item, index) => (
            <Reveal key={item.question} delay={Math.min(index, 4) * 70}>
              <details
                name="duvidas"
                className="group rounded-3xl border-2 border-border bg-card transition-colors open:border-primary open:bg-card"
              >
                <summary className="flex min-h-16 cursor-pointer list-none items-center justify-between gap-4 rounded-3xl px-6 py-4 font-heading text-xl outline-none focus-visible:ring-3 focus-visible:ring-ring/50 [&::-webkit-details-marker]:hidden">
                  {item.question}
                  <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-accent text-accent-foreground transition-transform duration-300 group-open:rotate-180">
                    <ChevronDownIcon aria-hidden="true" className="size-5" />
                  </span>
                </summary>
                <p className="px-6 pb-6 text-muted-foreground">{item.answer}</p>
              </details>
            </Reveal>
          ))}
        </div>
      </div>
    </section>
  );
}
