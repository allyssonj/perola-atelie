import { join } from "node:path";
import type { NextConfig } from "next";

/**
 * Origens de onde vêm as fotos de produto cadastradas no backend: um host (só
 * https) ou a origem inteira, como `http://localhost:8080` no desenvolvimento.
 */
const mediaOrigins = (process.env.MEDIA_HOSTS ?? "")
  .split(",")
  .map((entry) => entry.trim())
  .filter(Boolean)
  .map((entry) => new URL(entry.includes("://") ? entry : `https://${entry}`));

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  // Só nas imagens Docker (deploy/next.Dockerfile): em dev e CI, `next start`.
  output: process.env.NEXT_STANDALONE ? "standalone" : undefined,
  outputFileTracingRoot: join(process.cwd(), "../.."),
  poweredByHeader: false,
  // Pacote do monorepo publicado como código-fonte TypeScript.
  transpilePackages: ["@perola-atelie/ui", "@perola-atelie/api-client"],
  images: {
    remotePatterns: mediaOrigins.map((origin) => ({
      protocol: origin.protocol === "http:" ? "http" : "https",
      hostname: origin.hostname,
      port: origin.port,
    })),
    // O otimizador recusa IP local por padrão; só libera se a mídia for local.
    dangerouslyAllowLocalIP: mediaOrigins.some((origin) =>
      ["localhost", "127.0.0.1"].includes(origin.hostname),
    ),
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  async headers() {
    return [
      {
        source: "/(.*)",
        headers: [
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "X-Frame-Options", value: "DENY" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
          {
            key: "Permissions-Policy",
            value: "camera=(), microphone=(), geolocation=()",
          },
        ],
      },
    ];
  },
};

export default nextConfig;
