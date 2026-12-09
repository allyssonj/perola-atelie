"use client";

import { useCallback, useRef } from "react";

/**
 * Links de âncora dentro de um painel lateral (menu, carrinho).
 *
 * Enquanto o painel está aberto a rolagem da página fica travada, então o
 * salto para "#secao" se perderia. Aqui guardamos o destino, fechamos o painel
 * e só rolamos depois que ele terminou de fechar.
 */
export function useSheetHashLink(close: () => void) {
  const pendingHash = useRef<string | null>(null);

  const onLinkClick = useCallback(
    (event: React.MouseEvent<HTMLAnchorElement>) => {
      const url = new URL(event.currentTarget.href, window.location.href);
      const samePage =
        url.origin === window.location.origin &&
        url.pathname === window.location.pathname;

      // Em outra página (ex.: política de privacidade) o navegador navega normalmente.
      if (samePage && url.hash) {
        event.preventDefault();
        pendingHash.current = url.hash;
      }

      close();
    },
    [close],
  );

  /** Ligue em `onCloseAutoFocus` do painel. */
  const onCloseAutoFocus = useCallback((event: Event) => {
    const hash = pendingHash.current;
    if (!hash) return;

    pendingHash.current = null;
    // O foco segue para a seção em vez de voltar ao botão que abriu o painel.
    event.preventDefault();

    const target = document.getElementById(decodeURIComponent(hash.slice(1)));
    if (!target) return;

    window.history.pushState(null, "", hash);
    target.scrollIntoView();

    if (!target.hasAttribute("tabindex")) target.setAttribute("tabindex", "-1");
    target.focus({ preventScroll: true });
  }, []);

  return { onLinkClick, onCloseAutoFocus };
}
