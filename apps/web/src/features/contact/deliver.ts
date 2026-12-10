import {
  type ApiClientOptions,
  type components,
  createApiClient,
} from "@perola-atelie/api-client";
import type { ApiConnection } from "@/lib/api";
import { CONSENT_TEXT_VERSION } from "./consent";
import type { ContactInput } from "./schema";

export type DeliveryResult = "sent" | "unavailable" | "failed";

type DeliverOptions = {
  /** Conexão com a API em Go. Sem ela o envio fica indisponível. */
  api?: ApiConnection;
  input: ContactInput;
  /** IP do visitante, para o limite de envios e o hash (LGPD) feitos pela API. */
  clientIp?: string;
  fetcher?: ApiClientOptions["fetch"];
  onError?: (error: unknown) => void;
};

const TIMEOUT_MS = 8000;

/** Corpo enviado para `POST /v1/contact-messages`. */
export function toContactPayload(
  input: ContactInput,
): components["schemas"]["ContactMessageInput"] {
  return {
    name: input.name,
    phone: input.phone.replace(/\D/g, ""),
    email: input.email ?? null,
    interest: input.interest,
    message: input.message,
    consent: input.consent,
    consentTextVersion: CONSENT_TEXT_VERSION,
    source: "landing-page",
  };
}

/**
 * Entrega a mensagem para a API em Go.
 * - "unavailable": a API ainda não foi configurada (API_URL/API_INTERNAL_TOKEN ausentes).
 * - "failed": a API existe, mas não aceitou a mensagem (recusa, limite, fora do ar).
 *
 * Qualquer resultado diferente de "sent" leva o visitante ao WhatsApp, então a
 * landing nunca fica sem canal de contato por causa do backend.
 */
export async function deliverContactMessage({
  api,
  input,
  clientIp,
  fetcher,
  onError = (error) => console.error("[contact] falha ao enviar:", error),
}: DeliverOptions): Promise<DeliveryResult> {
  if (!api) return "unavailable";

  try {
    const client = createApiClient({
      baseUrl: api.baseUrl,
      internalToken: api.internalToken,
      clientIp,
      fetch: fetcher,
    });

    const { response, error } = await client.POST("/v1/contact-messages", {
      body: toContactPayload(input),
      signal: AbortSignal.timeout(TIMEOUT_MS),
      cache: "no-store",
    });

    if (!response.ok) {
      throw new Error(
        `API respondeu ${response.status}: ${JSON.stringify(error ?? null)}`,
      );
    }

    return "sent";
  } catch (error) {
    onError(error);
    return "failed";
  }
}
