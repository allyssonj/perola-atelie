import { PLACEHOLDER } from "./site";

const PLACEHOLDER_PHONE = /^55\d{2}90{8}$/;

type LaunchConfig = {
  url: string;
  contact: { whatsapp: { number: string; display: string }; email: string };
  social: ReadonlyArray<{ label: string; handle: string; url: string }>;
};

/**
 * Lista o que ainda está com dado provisório em `siteConfig`.
 * Vazio = pronto para publicar.
 */
export function findPendingLaunchItems(config: LaunchConfig): string[] {
  const pending: string[] = [];
  const isPlaceholder = (value: string) =>
    value.toLowerCase().includes(PLACEHOLDER.toLowerCase());

  if (
    PLACEHOLDER_PHONE.test(config.contact.whatsapp.number) ||
    isPlaceholder(config.contact.whatsapp.display)
  ) {
    pending.push("número do WhatsApp (src/config/site.ts)");
  }

  if (isPlaceholder(config.contact.email)) {
    pending.push("e-mail de contato (src/config/site.ts)");
  }

  for (const profile of config.social) {
    if (isPlaceholder(profile.url) || isPlaceholder(profile.handle)) {
      pending.push(`perfil do ${profile.label} (src/config/site.ts)`);
    }
  }

  if (/localhost|127\.0\.0\.1/.test(config.url)) {
    pending.push("URL pública do site (variável NEXT_PUBLIC_SITE_URL)");
  }

  return pending;
}
