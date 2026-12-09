import { WhatsAppIcon } from "@/components/shared/brand-icons";
import { defaultWhatsAppMessage, whatsappLink } from "@/config/site";

/** Botão flutuante do WhatsApp, sempre no canto inferior direito. */
export function WhatsAppFloat() {
  return (
    <a
      href={whatsappLink(defaultWhatsAppMessage)}
      target="_blank"
      rel="noopener noreferrer"
      aria-label="Conversar pelo WhatsApp (abre em nova aba)"
      className="group fixed right-4 bottom-4 z-40 flex items-center gap-3 rounded-full outline-none md:right-6 md:bottom-6"
    >
      <span
        aria-hidden="true"
        className="hidden rounded-full bg-card px-4 py-2 text-small font-semibold text-foreground shadow-soft transition-opacity duration-200 md:block md:opacity-0 md:group-hover:opacity-100 md:group-focus-visible:opacity-100"
      >
        Fale com a gente
      </span>
      <span className="relative flex size-15 items-center justify-center rounded-full bg-whatsapp text-whatsapp-foreground shadow-soft ring-4 ring-card transition-transform duration-200 group-hover:scale-105 group-focus-visible:ring-ring">
        <span
          aria-hidden="true"
          className="absolute inset-0 rounded-full bg-whatsapp opacity-60 motion-safe:animate-ping motion-safe:[animation-duration:2.4s]"
        />
        <WhatsAppIcon className="relative size-8" />
      </span>
    </a>
  );
}
