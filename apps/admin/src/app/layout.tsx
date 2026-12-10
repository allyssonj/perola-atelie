import type { Metadata, Viewport } from "next";
import { Figtree, Fraunces } from "next/font/google";
import { connection } from "next/server";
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

export const metadata: Metadata = {
  title: {
    default: "Painel | Pérola Ateliê",
    template: "%s | Painel Pérola Ateliê",
  },
  description: "Área restrita da equipe da Pérola Ateliê.",
  robots: { index: false, follow: false, nocache: true },
};

export const viewport: Viewport = {
  themeColor: "#d81b60",
  colorScheme: "light",
};

export default async function RootLayout({ children }: LayoutProps<"/">) {
  // Todas as páginas são renderizadas a cada requisição: o CSP com nonce (proxy.ts)
  // exige isso, e vale também para a página 404.
  await connection();

  return (
    <html
      lang="pt-BR"
      className={`${figtree.variable} ${fraunces.variable} h-full antialiased`}
    >
      <body className="min-h-full">{children}</body>
    </html>
  );
}
