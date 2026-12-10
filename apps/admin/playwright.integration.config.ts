import { defineConfig, devices } from "@playwright/test";
import { randomVisitorIp } from "./e2e-integration/helpers";

/**
 * Integração do painel com a API de verdade (PostgreSQL, Valkey e Mailpit do
 * `compose.yaml`). Variáveis (o `scripts/e2e-api.sh` define todas):
 *  - E2E_API_URL (padrão http://127.0.0.1:8080) e E2E_API_TOKEN (INTERNAL_TOKEN da API);
 *  - E2E_ADMIN_EMAIL / E2E_ADMIN_NAME: super admin semeado como convite pendente;
 *  - E2E_MAILPIT_URL (padrão http://127.0.0.1:8025);
 *  - E2E_WEB_URL e WEB_REVALIDATE_TOKEN: sobem também o site (já compilado),
 *    para conferir que o produto publicado aparece lá.
 */
const apiUrl = process.env.E2E_API_URL ?? "http://127.0.0.1:8080";
const token = process.env.E2E_API_TOKEN ?? process.env.INTERNAL_TOKEN;
if (!token) {
  throw new Error(
    "Defina E2E_API_TOKEN (ou INTERNAL_TOKEN) com o mesmo valor do INTERNAL_TOKEN da API.",
  );
}

const webUrl = process.env.E2E_WEB_URL;
const port = 3201;
const baseURL = `http://127.0.0.1:${port}`;

export default defineConfig({
  testDir: "./e2e-integration",
  fullyParallel: false,
  workers: 1,
  timeout: 120_000,
  forbidOnly: Boolean(process.env.CI),
  reporter: process.env.CI ? "github" : "list",
  use: {
    baseURL,
    locale: "pt-BR",
    trace: "retain-on-failure",
    ...devices["Desktop Chrome"],
    // Sem animação: o axe media o contraste de avisos no meio do fade.
    contextOptions: { reducedMotion: "reduce" },
    // IP novo por execução: os limites da API são por IP.
    extraHTTPHeaders: { "x-forwarded-for": randomVisitorIp() },
  },
  webServer: [
    {
      command: `pnpm start --port ${port}`,
      url: `${baseURL}/entrar`,
      reuseExistingServer: !process.env.CI,
      timeout: 60_000,
      env: {
        API_URL: apiUrl,
        API_INTERNAL_TOKEN: token,
      },
    },
    ...(webUrl
      ? [
          {
            command: `pnpm --filter @perola-atelie/web start --port ${new URL(webUrl).port}`,
            url: webUrl,
            reuseExistingServer: !process.env.CI,
            timeout: 60_000,
            env: {
              NEXT_PUBLIC_SITE_URL: webUrl,
              API_URL: apiUrl,
              API_INTERNAL_TOKEN: token,
              WEB_REVALIDATE_TOKEN: process.env.WEB_REVALIDATE_TOKEN ?? "",
            },
          },
        ]
      : []),
  ],
});
