/** Primeiro foco da página: pula direto para o conteúdo. */
export function SkipLink() {
  return (
    <a
      href="#conteudo"
      className="sr-only rounded-full bg-primary px-5 py-3 font-semibold text-primary-foreground focus-visible:not-sr-only focus-visible:fixed focus-visible:top-3 focus-visible:left-3 focus-visible:z-70 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
    >
      Pular para o conteúdo
    </a>
  );
}
