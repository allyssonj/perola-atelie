/**
 * Política de segurança de conteúdo com nonce por requisição. Exige renderização
 * dinâmica, que é o caso de todas as páginas do painel (leem cookies).
 * `style-src 'unsafe-inline'`: o React escreve atributos `style` e CSP de
 * atributo não aceita nonce; scripts continuam estritos.
 */
export function buildCsp(
  nonce: string,
  isDev: boolean,
  mediaHosts = "",
): string {
  // De onde vêm as fotos: "midia.dominio" (https) ou uma origem completa.
  const media = mediaHosts
    .split(",")
    .map((host) => host.trim())
    .filter(Boolean)
    .map((host) =>
      host.includes("://") ? new URL(host).origin : `https://${host}`,
    );
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${isDev ? " 'unsafe-eval'" : ""}`,
    "style-src 'self' 'unsafe-inline'",
    ["img-src 'self' data: blob:", ...media].join(" "),
    "font-src 'self'",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");
}
