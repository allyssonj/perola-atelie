import { cn } from "@perola-atelie/ui/lib/utils";
import { type SocialNetwork, siteConfig } from "@/config/site";
import { FacebookIcon, InstagramIcon } from "./brand-icons";

const icons: Record<SocialNetwork, typeof InstagramIcon> = {
  instagram: InstagramIcon,
  facebook: FacebookIcon,
};

type SocialLinksProps = {
  className?: string;
  tone?: "default" | "inverted";
};

/** Redes sociais do ateliê, em botões redondos. */
export function SocialLinks({ className, tone = "default" }: SocialLinksProps) {
  return (
    <ul className={cn("flex flex-wrap gap-3", className)}>
      {siteConfig.social.map((profile) => {
        const Icon = icons[profile.network];

        return (
          <li key={profile.network}>
            <a
              href={profile.url}
              target="_blank"
              rel="noopener noreferrer"
              className={cn(
                "inline-flex h-11 items-center gap-2 rounded-full border-2 px-4 font-semibold outline-none transition-colors focus-visible:ring-3 focus-visible:ring-ring/50",
                tone === "inverted"
                  ? "border-primary-foreground/40 text-primary-foreground hover:bg-primary-foreground hover:text-berry"
                  : "border-primary bg-card text-primary-deep hover:bg-accent",
              )}
            >
              <Icon className="size-5" />
              <span>
                <span className="sr-only">{profile.label}: </span>
                {profile.handle}
                <span className="sr-only"> (abre em nova aba)</span>
              </span>
            </a>
          </li>
        );
      })}
    </ul>
  );
}
