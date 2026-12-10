import { isIP } from "node:net";

type HeaderReader = { get(name: string): string | null };

/**
 * IP do visitante, repassado à API para o limite de envios e o hash LGPD.
 *
 * Usa a ÚLTIMA entrada válida de `X-Forwarded-For`: é a que o nosso proxy
 * (Vercel, nginx, Cloudflare Tunnel) acrescentou. As anteriores podem ter sido
 * escritas pelo próprio visitante e não valem nada. Sem proxy, `X-Real-IP`.
 * Devolve `undefined` se nada confiável existir; a API então não limita por IP.
 */
export function clientIpFrom(headers: HeaderReader): string | undefined {
  const forwarded = headers.get("x-forwarded-for");
  if (forwarded) {
    const entries = forwarded.split(",").map((entry) => entry.trim());
    for (let i = entries.length - 1; i >= 0; i--) {
      if (isIP(entries[i])) return entries[i];
    }
  }

  const real = headers.get("x-real-ip")?.trim();
  return real && isIP(real) ? real : undefined;
}
