import {
  CircleOffIcon,
  CloudSunIcon,
  DropletsIcon,
  type LucideIcon,
  ThermometerIcon,
} from "lucide-react";
import { Reveal } from "@/components/shared/reveal";
import { SectionHeading } from "@/components/shared/section-heading";
import { careSection } from "@/content/landing";

const icons: LucideIcon[] = [
  DropletsIcon,
  CircleOffIcon,
  CloudSunIcon,
  ThermometerIcon,
];

export function Care() {
  return (
    <section
      aria-labelledby="cuidados-titulo"
      className="scallop-bottom bg-secondary"
    >
      <div className="mx-auto grid max-w-6xl gap-12 px-5 pb-20 md:px-8 md:pb-28 lg:grid-cols-[0.9fr_1.1fr] lg:items-center">
        <Reveal from="left">
          <SectionHeading
            id="cuidados-titulo"
            eyebrow={careSection.eyebrow}
            title={careSection.title}
            lead={careSection.lead}
          />
        </Reveal>

        <ul className="grid gap-4 sm:grid-cols-2">
          {careSection.tips.map((tip, index) => {
            const Icon = icons[index % icons.length];

            return (
              <Reveal
                as="li"
                key={tip}
                from="zoom"
                delay={index * 90}
                className="flex items-start gap-4 rounded-3xl border-2 border-border bg-card p-5"
              >
                <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-accent text-accent-foreground">
                  <Icon aria-hidden="true" className="size-5.5" />
                </span>
                <p className="pt-2 font-medium">{tip}</p>
              </Reveal>
            );
          })}
        </ul>
      </div>
    </section>
  );
}
