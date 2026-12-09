import { buildWhatsAppUrl } from "@/lib/whatsapp";
import { env } from "./env";

/**
 * Marca valores provisórios. Tudo que contiver este texto precisa ser trocado
 * pelos dados reais antes de publicar — veja `findPendingLaunchItems`.
 */
export const PLACEHOLDER = "TROCAR";

const whatsappNumber = "5593900000000"; // TROCAR: DDI + DDD + número, só dígitos

export const siteConfig = {
  name: "Pérola Ateliê",
  shortName: "Pérola",
  tagline: "Sousplat de crochê para xícara, feito à mão",
  description:
    "Sousplat de crochê de 15 cm para xícara, feito à mão em barbante de algodão. Leve avulso ou no kit com xícara de louça. Ateliê em Altamira-PA, com pronta entrega e envio para todo o Brasil.",
  url: env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000",
  locale: "pt-BR",
  keywords: [
    "sousplat de crochê",
    "sousplat para xícara",
    "sousplat de crochê para xícara",
    "kit sousplat com xícara",
    "sousplat de crochê avulso",
    "supla de crochê",
    "crochê artesanal",
    "mesa posta",
    "presente artesanal",
    "crochê em Altamira",
  ],
  contact: {
    whatsapp: {
      number: whatsappNumber,
      display: `(93) 90000-0000 · ${PLACEHOLDER}`,
    },
    email: `contato@${PLACEHOLDER.toLowerCase()}.com.br`,
  },
  address: {
    city: "Altamira",
    state: "PA",
    stateName: "Pará",
    country: "BR",
  },
  social: [
    {
      network: "instagram",
      label: "Instagram",
      handle: `@${PLACEHOLDER.toLowerCase()}`,
      url: `https://www.instagram.com/${PLACEHOLDER.toLowerCase()}`,
    },
    {
      network: "facebook",
      label: "Facebook",
      handle: `/${PLACEHOLDER.toLowerCase()}`,
      url: `https://www.facebook.com/${PLACEHOLDER.toLowerCase()}`,
    },
  ],
} as const;

export type SiteConfig = typeof siteConfig;
export type SocialNetwork = (typeof siteConfig.social)[number]["network"];

/** Link do WhatsApp do ateliê com uma mensagem inicial opcional. */
export function whatsappLink(message?: string): string {
  return buildWhatsAppUrl(siteConfig.contact.whatsapp.number, message);
}

export const defaultWhatsAppMessage =
  "Olá! Vi o site da Pérola Ateliê e quero saber mais sobre os sousplats de crochê.";
