/**
 * Serializa JSON-LD para uso em <script type="application/ld+json">.
 * Escapa "<" para impedir que um valor vindo da API feche a tag e injete HTML.
 */
export function serializeJsonLd(data: unknown): string {
  return JSON.stringify(data).replace(/</g, "\\u003c");
}
