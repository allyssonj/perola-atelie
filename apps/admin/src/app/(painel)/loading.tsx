/** Esqueleto enquanto a página é montada no servidor. */
export default function Loading() {
  return (
    <output
      aria-label="Carregando"
      className="mx-auto flex max-w-5xl animate-pulse flex-col gap-4"
    >
      <div className="h-9 w-56 rounded-lg bg-secondary" />
      <div className="h-10 rounded-xl bg-secondary" />
      <div className="h-64 rounded-xl bg-secondary" />
    </output>
  );
}
