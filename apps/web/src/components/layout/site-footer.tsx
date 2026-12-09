import { MailIcon, MapPinIcon } from "lucide-react";
import Link from "next/link";
import { WhatsAppIcon } from "@/components/shared/brand-icons";
import { Logo } from "@/components/shared/logo";
import { Heart, PearlString } from "@/components/shared/ornaments";
import { SocialLinks } from "@/components/shared/social-links";
import {
  defaultWhatsAppMessage,
  siteConfig,
  whatsappLink,
} from "@/config/site";
import { navigation } from "@/content/navigation";

const linkClass =
  "inline-flex min-h-11 items-center gap-2 rounded-lg outline-none hover:underline hover:underline-offset-4 focus-visible:ring-3 focus-visible:ring-primary-foreground/60";

export function SiteFooter({ year }: { year: number }) {
  const { address, contact } = siteConfig;

  return (
    <footer className="scallop-top relative z-10 -mt-[1.375rem] bg-berry bg-polka-light text-primary-foreground">
      <div className="mx-auto max-w-6xl px-5 pt-16 pb-28 md:px-8 md:pb-16">
        <div className="grid gap-12 md:grid-cols-[1.4fr_1fr_1.2fr]">
          <div className="flex flex-col items-start gap-5">
            <Logo tone="inverted" />
            <p className="max-w-sm text-primary-foreground/85">
              Sousplat de crochê para xícara, feito à mão em barbante de algodão
              em {address.city}, {address.stateName}.
            </p>
            <SocialLinks tone="inverted" />
          </div>

          <nav aria-label="Rodapé">
            <h2 className="eyebrow mb-3 font-sans text-gold-soft">Navegue</h2>
            <ul>
              {navigation.map((item) => (
                <li key={item.href}>
                  <a href={item.href} className={linkClass}>
                    {item.label}
                  </a>
                </li>
              ))}
              <li>
                <Link href="/politica-de-privacidade" className={linkClass}>
                  Política de privacidade
                </Link>
              </li>
            </ul>
          </nav>

          <div>
            <h2 className="eyebrow mb-3 font-sans text-gold-soft">
              Fale com a gente
            </h2>
            <ul>
              <li>
                <a
                  href={whatsappLink(defaultWhatsAppMessage)}
                  target="_blank"
                  rel="noopener noreferrer"
                  className={linkClass}
                >
                  <WhatsAppIcon className="size-5" />
                  <span>
                    <span className="sr-only">WhatsApp: </span>
                    {contact.whatsapp.display}
                  </span>
                </a>
              </li>
              <li>
                <a href={`mailto:${contact.email}`} className={linkClass}>
                  <MailIcon aria-hidden="true" className="size-5" />
                  <span>
                    <span className="sr-only">E-mail: </span>
                    {contact.email}
                  </span>
                </a>
              </li>
              <li className="flex min-h-11 items-center gap-2">
                <MapPinIcon aria-hidden="true" className="size-5" />
                {address.city}, {address.state} · envio para todo o Brasil
              </li>
            </ul>
          </div>
        </div>

        <PearlString className="my-10 opacity-90" count={11} />

        <div className="flex flex-col items-center justify-between gap-3 text-center text-small text-primary-foreground/85 md:flex-row md:text-left">
          <p>
            © {year} {siteConfig.name}. Todos os direitos reservados.
          </p>
          <p className="flex items-center gap-1.5">
            Feito à mão, ponto por ponto
            <Heart className="size-3.5 text-rose" />
          </p>
        </div>
      </div>
    </footer>
  );
}
