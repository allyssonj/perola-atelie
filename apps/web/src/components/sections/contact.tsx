import { MailIcon, MapPinIcon } from "lucide-react";
import { CrochetFlower, Sparkle } from "@/components/shared/ornaments";
import { Reveal } from "@/components/shared/reveal";
import { SectionHeading } from "@/components/shared/section-heading";
import { SocialLinks } from "@/components/shared/social-links";
import { WhatsAppLink } from "@/components/shared/whatsapp-link";
import { siteConfig } from "@/config/site";
import { contactSection } from "@/content/landing";
import { ContactForm } from "@/features/contact/contact-form";

export function Contact() {
  const { address, contact } = siteConfig;

  return (
    <section
      id="contato"
      aria-labelledby="contato-titulo"
      className="relative overflow-hidden pb-24 md:pb-32"
    >
      <div className="mx-auto grid max-w-6xl gap-12 px-5 md:px-8 lg:grid-cols-[0.85fr_1.15fr]">
        <Reveal from="left" className="flex flex-col items-start gap-8">
          <SectionHeading
            id="contato-titulo"
            eyebrow={contactSection.eyebrow}
            title={contactSection.title}
            lead={contactSection.lead}
          />

          <div className="flex flex-col items-start gap-4">
            <p className="font-semibold">Prefere falar agora?</p>
            <WhatsAppLink>Chamar no WhatsApp</WhatsAppLink>
          </div>

          <ul className="flex flex-col gap-1">
            <li>
              <a
                href={`mailto:${contact.email}`}
                className="inline-flex min-h-11 items-center gap-3 rounded-lg font-medium outline-none hover:text-primary-deep focus-visible:ring-3 focus-visible:ring-ring/50"
              >
                <MailIcon aria-hidden="true" className="size-5 text-primary" />
                <span>
                  <span className="sr-only">E-mail: </span>
                  {contact.email}
                </span>
              </a>
            </li>
            <li className="flex min-h-11 items-center gap-3 font-medium">
              <MapPinIcon aria-hidden="true" className="size-5 text-primary" />
              {address.city}, {address.stateName} · envio para todo o Brasil
            </li>
          </ul>

          <div className="flex flex-col gap-3">
            <p className="font-semibold">Acompanhe as peças novas</p>
            <SocialLinks />
          </div>
        </Reveal>

        <Reveal from="right" className="relative">
          <CrochetFlower
            aria-hidden="true"
            className="absolute -top-7 -right-3 z-10 size-16 rotate-12 text-rose"
          />
          <Sparkle
            aria-hidden="true"
            className="absolute -bottom-5 -left-4 z-10 size-9 animate-twinkle text-gold"
          />
          <div className="relative rounded-4xl border-2 border-border bg-card p-6 shadow-soft md:p-10">
            <ContactForm />
          </div>
        </Reveal>
      </div>
    </section>
  );
}
