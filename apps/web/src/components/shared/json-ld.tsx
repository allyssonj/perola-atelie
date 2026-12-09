import { serializeJsonLd } from "@/lib/json-ld";

/** Dados estruturados (schema.org) para buscadores. */
export function JsonLd({ data }: { data: unknown }) {
  return (
    <script
      type="application/ld+json"
      // biome-ignore lint/security/noDangerouslySetInnerHtml: JSON-LD precisa ir como texto cru; o conteúdo é escapado em serializeJsonLd.
      dangerouslySetInnerHTML={{ __html: serializeJsonLd(data) }}
    />
  );
}
