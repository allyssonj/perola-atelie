import { defineConfig, devices } from "@playwright/test";
import { randomVisitorIp } from "./e2e-integration/visitor-ip";

/**
 * Testes de integração: o site de verdade falando com a API de verdade
 * (PostgreSQL, Valkey e Mailpit do `compose.yaml`). Não entram no `test:e2e`
 * comum porque dependem de serviços externos. Rode com `make e2e-api`.
 *
 * Sobem dois sites a partir do mesmo build:
 *  - porta 3101: aponta para a API em E2E_API_URL (padrão http://127.0.0.1:8080);
 *  - porta 3102: aponta para uma porta fechada, simulando a API fora do ar.
 */
const apiUrl = process.env.E2E_API_URL ?? "http://127.0.0.1:8080";
const token = process.env.E2E_API_TOKEN ?? process.env.INTERNAL_TOKEN;
if (!token) {
  throw new Error(
    "Defina E2E_API_TOKEN (ou INTERNAL_TOKEN) com o mesmo valor do INTERNAL_TOKEN da API.",
  );
}

const upPort = 3101;
const downPort = 3102;

export default defineConfig({
  testDir: "./e2e-integration",
  fullyParallel: false,
  workers: 1,
  forbidOnly: Boolean(process.env.CI),
  reporter: process.env.CI ? "github" : "list",
  use: {
    locale: "pt-BR",
    trace: "retain-on-failure",
    ...devices["Desktop Chrome"],
    extraHTTPHeaders: { "x-forwarded-for": randomVisitorIp() },
  },
  projects: [
    {
      name: "api-no-ar",
      testMatch: /contact-api\.spec\.ts/,
      use: { baseURL: `http://127.0.0.1:${upPort}` },
    },
    {
      name: "api-fora-do-ar",
      testMatch: /contact-api-down\.spec\.ts/,
      use: { baseURL: `http://127.0.0.1:${downPort}` },
    },
  ],
  webServer: [
    {
      command: `pnpm start --port ${upPort}`,
      url: `http://127.0.0.1:${upPort}`,
      reuseExistingServer: !process.env.CI,
      timeout: 60_000,
      env: {
        NEXT_PUBLIC_SITE_URL: `http://127.0.0.1:${upPort}`,
        API_URL: apiUrl,
        API_INTERNAL_TOKEN: token,
      },
    },
    {
      command: `pnpm start --port ${downPort}`,
      url: `http://127.0.0.1:${downPort}`,
      reuseExistingServer: !process.env.CI,
      timeout: 60_000,
      env: {
        NEXT_PUBLIC_SITE_URL: `http://127.0.0.1:${downPort}`,
        API_URL: "http://127.0.0.1:9",
        API_INTERNAL_TOKEN: token,
      },
    },
  ],
});
