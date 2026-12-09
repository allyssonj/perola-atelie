import { CrochetFlower, Heart } from "@/components/shared/ornaments";

const items = [
  "Feito à mão",
  "Barbante de algodão",
  "15 cm, do tamanho da xícara",
  "Pronta entrega",
  "Embalamos para presente",
  "Jogos de 4 e 6 peças",
  "Envio para todo o Brasil",
] as const;

function Track({ hidden = false }: { hidden?: boolean }) {
  return (
    <ul
      aria-hidden={hidden || undefined}
      className="flex shrink-0 items-center gap-8 pr-8"
    >
      {items.map((item, index) => (
        <li
          key={item}
          className="flex items-center gap-8 font-heading text-xl whitespace-nowrap md:text-2xl"
        >
          {item}
          {index % 2 === 0 ? (
            <Heart className="size-4 text-gold-soft" />
          ) : (
            <CrochetFlower className="size-6 text-accent" />
          )}
        </li>
      ))}
    </ul>
  );
}

/** Fita rosa que corre com os fatos do ateliê. Parada para quem prefere menos movimento. */
export function Marquee() {
  return (
    <section
      aria-label="Resumo do ateliê"
      className="scallop-bottom relative z-10 overflow-hidden bg-primary py-5 text-primary-foreground"
    >
      <div className="flex w-max motion-safe:animate-marquee">
        <Track />
        <Track hidden />
      </div>
    </section>
  );
}
