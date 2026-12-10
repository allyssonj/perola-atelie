import { createHmac, randomBytes, randomInt } from "node:crypto";
import AxeBuilder from "@axe-core/playwright";
import { expect, type Page } from "@playwright/test";

export const MAILPIT_URL =
  process.env.E2E_MAILPIT_URL ?? "http://127.0.0.1:8025";

/**
 * IP aleatório (faixa de documentação 198.51.0.0/16). Os limites da API são por
 * IP: cada fase do fluxo usa o seu para não esbarrar nos das outras.
 */
export function randomVisitorIp(): string {
  return `198.51.${randomInt(0, 256)}.${randomInt(1, 255)}`;
}

/** Passa a se apresentar à API com um IP novo (vale para as próximas requisições da página). */
export async function switchVisitorIp(page: Page) {
  await page
    .context()
    .setExtraHTTPHeaders({ "x-forwarded-for": randomVisitorIp() });
}

/** Senha forte e aleatória (passa nas regras: 12+ caracteres, fora da lista de comuns). */
export function randomPassword(): string {
  return `Pérola-${randomBytes(9).toString("base64url")}-ok`;
}

export async function expectAccessible(page: Page) {
  const results = await new AxeBuilder({ page }).analyze();
  expect(
    results.violations.filter(
      (item) => item.impact === "serious" || item.impact === "critical",
    ),
  ).toEqual([]);
}

// ------------------------------------------------------------------ Mailpit

type MailpitSummary = { ID: string; Subject: string };
type MailpitMessage = { Subject: string; Text: string };

/**
 * Espera chegar um e-mail novo para `to` com `subject` no assunto e devolve o
 * texto. `seen` evita pegar duas vezes o mesmo e-mail em etapas diferentes.
 */
export async function waitForMail(
  to: string,
  subject: string,
  seen: Set<string>,
): Promise<MailpitMessage> {
  let found: MailpitSummary | undefined;

  await expect
    .poll(
      async () => {
        const response = await fetch(
          `${MAILPIT_URL}/api/v1/search?query=${encodeURIComponent(`to:${to}`)}`,
        );
        const body = (await response.json()) as { messages?: MailpitSummary[] };
        found = body.messages?.find(
          (message) =>
            message.Subject.includes(subject) && !seen.has(message.ID),
        );
        return found !== undefined;
      },
      {
        timeout: 20_000,
        message: `e-mail "${subject}" para ${to} não chegou ao Mailpit`,
      },
    )
    .toBe(true);

  const summary = found as MailpitSummary;
  seen.add(summary.ID);

  const response = await fetch(`${MAILPIT_URL}/api/v1/message/${summary.ID}`);
  return (await response.json()) as MailpitMessage;
}

/** Caminho + query de um link do e-mail (o host do e-mail é o da API/ADMIN_URL, não importa aqui). */
export function linkFrom(text: string, path: "/convite" | "/redefinir-senha") {
  const match = text.match(new RegExp(`${path}\\?token=[A-Za-z0-9_-]+`));
  if (!match)
    throw new Error(`link ${path} não encontrado no e-mail:\n${text}`);
  return match[0];
}

// --------------------------------------------------------------------- TOTP

const STEP_SECONDS = 30;
const BASE32 = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";

function base32Decode(input: string): Buffer {
  const clean = input.replace(/[\s=-]/g, "").toUpperCase();
  let bits = 0;
  let value = 0;
  const bytes: number[] = [];
  for (const char of clean) {
    const index = BASE32.indexOf(char);
    if (index < 0) throw new Error(`base32 inválido: ${char}`);
    value = (value << 5) | index;
    bits += 5;
    if (bits >= 8) {
      bytes.push((value >>> (bits - 8)) & 0xff);
      bits -= 8;
    }
  }
  return Buffer.from(bytes);
}

export const currentStep = (now = Date.now()) =>
  Math.floor(now / 1000 / STEP_SECONDS);

/** Código TOTP (RFC 6238: HMAC-SHA1, 30 s, 6 dígitos) de um passo. */
export function totp(secret: string, step: number): string {
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(step));
  const hmac = createHmac("sha1", base32Decode(secret))
    .update(counter)
    .digest();
  const offset = hmac[hmac.length - 1] & 0x0f;
  const binary =
    ((hmac[offset] & 0x7f) << 24) |
    (hmac[offset + 1] << 16) |
    (hmac[offset + 2] << 8) |
    hmac[offset + 3];
  return String(binary % 1_000_000).padStart(6, "0");
}

/**
 * Entrega códigos TOTP respeitando a regra da API de nunca aceitar duas vezes o
 * mesmo passo: cada chamada espera a virada para um passo maior que o último usado.
 * Perto do fim da janela também espera, para o código não vencer no caminho.
 */
export class TotpClock {
  private lastStep = 0;

  constructor(private readonly secret: string) {}

  async next(page: Page): Promise<string> {
    for (;;) {
      const now = Date.now();
      const step = currentStep(now);
      const secondsLeft = STEP_SECONDS - ((now / 1000) % STEP_SECONDS);

      if (step > this.lastStep && secondsLeft > 3) {
        this.lastStep = step;
        return totp(this.secret, step);
      }
      await page.waitForTimeout(500);
    }
  }
}
