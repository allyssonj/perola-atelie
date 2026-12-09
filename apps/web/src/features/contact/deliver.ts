import type { ContactInput } from "./schema";

export const CONTACT_ENDPOINT = "/v1/contact-messages";

export type DeliveryResult = "sent" | "unavailable" | "failed";

type Fetcher = (
  input: string,
  init?: RequestInit,
) => Promise<Pick<Response, "ok" | "status">>;

type DeliverOptions = {
  /** URL base da API em Go. Sem ela o envio fica indisponível. */
  apiUrl?: string;
  input: ContactInput;
  fetcher?: Fetcher;
  onError?: (error: unknown) => void;
};

/** Corpo enviado para `POST /v1/contact-messages`. */
export function toContactPayload(input: ContactInput) {
  return {
    name: input.name,
    phone: input.phone.replace(/\D/g, ""),
    email: input.email ?? null,
    interest: input.interest,
    message: input.message,
    consent: input.consent,
    source: "landing-page",
  };
}

/**
 * Entrega a mensagem para a API em Go.
 * - "unavailable": a API ainda não foi configurada (API_URL ausente).
 * - "failed": a API existe, mas não aceitou a mensagem.
 */
export async function deliverContactMessage({
  apiUrl,
  input,
  fetcher = fetch,
  onError = (error) => console.error("[contact] falha ao enviar:", error),
}: DeliverOptions): Promise<DeliveryResult> {
  if (!apiUrl) return "unavailable";

  try {
    const endpoint = new URL(CONTACT_ENDPOINT, apiUrl).toString();
    const response = await fetcher(endpoint, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify(toContactPayload(input)),
      signal: AbortSignal.timeout(8000),
      cache: "no-store",
    });

    if (!response.ok) {
      throw new Error(`API respondeu ${response.status} em ${endpoint}`);
    }

    return "sent";
  } catch (error) {
    onError(error);
    return "failed";
  }
}
