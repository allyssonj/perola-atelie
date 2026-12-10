import {
  Button,
  type buttonVariants,
} from "@perola-atelie/ui/components/button";
import type { VariantProps } from "class-variance-authority";
import { defaultWhatsAppMessage, whatsappLink } from "@/config/site";
import { WhatsAppIcon } from "./brand-icons";

type WhatsAppLinkProps = {
  children: React.ReactNode;
  /** Mensagem que já vai escrita na conversa. */
  message?: string;
  className?: string;
  size?: VariantProps<typeof buttonVariants>["size"];
  variant?: VariantProps<typeof buttonVariants>["variant"];
};

/** Botão que abre a conversa do ateliê no WhatsApp, em nova aba. */
export function WhatsAppLink({
  children,
  message = defaultWhatsAppMessage,
  className,
  size = "lg",
  variant = "whatsapp",
}: WhatsAppLinkProps) {
  return (
    <Button asChild variant={variant} size={size} className={className}>
      <a href={whatsappLink(message)} target="_blank" rel="noopener noreferrer">
        <WhatsAppIcon />
        {children}
        <span className="sr-only"> (abre o WhatsApp em nova aba)</span>
      </a>
    </Button>
  );
}
