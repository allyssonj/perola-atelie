import { TimerIcon } from "lucide-react";
import { Reveal } from "@/components/shared/reveal";
import { SectionHeading } from "@/components/shared/section-heading";
import { orderSection } from "@/content/landing";

export function HowToOrder() {
  return (
    <section
      id="como-pedir"
      aria-labelledby="como-pedir-titulo"
      className="scallop-top bg-secondary"
    >
      <div className="mx-auto max-w-6xl px-5 py-20 md:px-8 md:py-28">
        <Reveal>
          <SectionHeading
            id="como-pedir-titulo"
            eyebrow={orderSection.eyebrow}
            title={orderSection.title}
          />
        </Reveal>

        <ol className="relative mt-14 grid gap-10 sm:grid-cols-2 lg:grid-cols-4 lg:gap-6">
          {/* Linha de costura ligando os passos (só no desktop) */}
          <li
            aria-hidden="true"
            className="stitch-line absolute top-7 right-[calc(25%-1.75rem)] left-7 hidden lg:block"
          />
          {orderSection.steps.map((step, index) => (
            <Reveal
              as="li"
              key={step.title}
              delay={index * 110}
              className="relative flex flex-col gap-3"
            >
              <span
                aria-hidden="true"
                className="pearl relative flex size-14 items-center justify-center font-heading text-2xl text-primary-deep ring-4 ring-secondary"
              >
                {index + 1}
              </span>
              <h3 className="text-2xl">
                <span className="sr-only">Passo {index + 1}: </span>
                {step.title}
              </h3>
              <p className="text-muted-foreground">{step.description}</p>
            </Reveal>
          ))}
        </ol>

        <Reveal className="mt-14">
          <div className="flex flex-col gap-4 rounded-3xl border-2 border-dashed border-primary bg-card p-6 sm:flex-row sm:items-center md:p-8">
            <span className="flex size-14 shrink-0 items-center justify-center rounded-full bg-accent text-accent-foreground">
              <TimerIcon aria-hidden="true" className="size-7" />
            </span>
            <div className="flex flex-col gap-1">
              <h3 className="text-2xl">{orderSection.deadline.title}</h3>
              <p className="max-w-3xl text-muted-foreground">
                {orderSection.deadline.description}
              </p>
            </div>
          </div>
        </Reveal>
      </div>
    </section>
  );
}
