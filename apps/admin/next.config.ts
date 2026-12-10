import { join } from "node:path";
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Só nas imagens Docker (deploy/next.Dockerfile): em dev e CI, `next start`.
  output: process.env.NEXT_STANDALONE ? "standalone" : undefined,
  outputFileTracingRoot: join(process.cwd(), "../.."),
  poweredByHeader: false,
  // Pacotes do monorepo publicados como código-fonte TypeScript.
  transpilePackages: ["@perola-atelie/ui", "@perola-atelie/api-client"],
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  experimental: {
    // A foto vai por Server Action: 10 MB do arquivo mais a moldura do envio.
    serverActions: { bodySizeLimit: "11mb" },
    proxyClientMaxBodySize: "11mb",
  },
  async headers() {
    return [
      {
        // Tudo, menos os arquivos estáticos (que têm cache próprio).
        source: "/((?!_next/static|_next/image).*)",
        headers: [
          { key: "X-Robots-Tag", value: "noindex, nofollow, noarchive" },
          { key: "Cache-Control", value: "no-store" },
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "X-Frame-Options", value: "DENY" },
          { key: "Referrer-Policy", value: "same-origin" },
          {
            key: "Permissions-Policy",
            value: "camera=(), microphone=(), geolocation=()",
          },
          {
            key: "Strict-Transport-Security",
            value: "max-age=63072000; includeSubDomains",
          },
        ],
      },
    ];
  },
};

export default nextConfig;
