import type { Metadata, Viewport } from "next";
import { Figtree, Fraunces, Parisienne } from "next/font/google";
import { SiteShell } from "@/components/layout/site-shell";
import { findPendingLaunchItems } from "@/config/launch-check";
import { siteConfig } from "@/config/site";
import "./globals.css";

const figtree = Figtree({
  variable: "--font-figtree",
  subsets: ["latin"],
  display: "swap",
});

const fraunces = Fraunces({
  variable: "--font-fraunces",
  subsets: ["latin"],
  display: "swap",
  axes: ["SOFT", "opsz"],
});

const parisienne = Parisienne({
  variable: "--font-parisienne",
  subsets: ["latin"],
  weight: "400",
  display: "swap",
});

export const metadata: Metadata = {
  metadataBase: new URL(siteConfig.url),
  title: {
    default: `Sousplat de crochê para xícara feito à mão | ${siteConfig.name}`,
    template: `%s | ${siteConfig.name}`,
  },
  description: siteConfig.description,
  applicationName: siteConfig.name,
  keywords: [...siteConfig.keywords],
  authors: [{ name: siteConfig.name }],
  creator: siteConfig.name,
  alternates: { canonical: "/" },
  openGraph: {
    type: "website",
    locale: "pt_BR",
    url: "/",
    siteName: siteConfig.name,
    title: `Sousplat de crochê para xícara feito à mão | ${siteConfig.name}`,
    description: siteConfig.description,
  },
  twitter: {
    card: "summary_large_image",
    title: `Sousplat de crochê para xícara feito à mão | ${siteConfig.name}`,
    description: siteConfig.description,
  },
  robots: {
    index: true,
    follow: true,
    googleBot: { "max-image-preview": "large", "max-snippet": -1 },
  },
  formatDetection: { telephone: false },
  category: "shopping",
};

export const viewport: Viewport = {
  themeColor: "#d81b60",
  colorScheme: "light",
};

// Aviso no build de produção enquanto houver dado provisório em siteConfig.
if (process.env.NODE_ENV === "production") {
  const pending = findPendingLaunchItems(siteConfig);

  if (pending.length > 0) {
    console.warn(
      `\n[pérola ateliê] Antes de publicar, troque os dados provisórios:\n${pending
        .map((item) => `  • ${item}`)
        .join("\n")}\n`,
    );
  }
}

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="pt-BR"
      className={`${figtree.variable} ${fraunces.variable} ${parisienne.variable} h-full antialiased`}
    >
      <body className="flex min-h-full flex-col">
        <SiteShell>{children}</SiteShell>
      </body>
    </html>
  );
}
