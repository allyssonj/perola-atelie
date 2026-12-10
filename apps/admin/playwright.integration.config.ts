import { defineConfig, devices } from "@playwright/test";
import { randomVisitorIp } from "./e2e-integration/helpers";

/**
 * Integração do painel com a API de verdade (PostgreSQL, Valkey e Mailpit do
 * `compose.yaml`). Variáveis (o `scripts/e2e-api.sh` define todas):
 *  - E2E_API_URL (padrão http://127.0.0.1:8080) e E2E_API_TOKEN (INTERNAL_TOKEN da API);
 *  - E2E_ADMIN_EMAIL / E2E_ADMIN_NAME: super admin semeado como convite pendente;
 *  - E2E_MAILPIT_URL (padrão http://127.0.0.1:8025).
 */
const apiUrl = process.env.E2E_API_URL ?? "http://127.0.0.1:8080";
const token = process.env.E2E_API_TOKEN ?? process.env.INTERNAL_TOKEN;
if (!token) {
  throw new Error(
    "Defina E2E_API_TOKEN (ou INTERNAL_TOKEN) com o mesmo valor do INTERNAL_TOKEN da API.",
  );
}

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
    // IP novo por execução: os limites da API são por IP.
    extraHTTPHeaders: { "x-forwarded-for": randomVisitorIp() },
  },
  webServer: {
    command: `pnpm start --port ${port}`,
    url: `${baseURL}/entrar`,
    reuseExistingServer: !process.env.CI,
    timeout: 60_000,
    env: {
      API_URL: apiUrl,
      API_INTERNAL_TOKEN: token,
    },
  },
});
