const WHATSAPP_BASE_URL = "https://wa.me";

/** Mantém só os dígitos de um telefone ("+55 (93) 9 9999-0000" → "5593999990000"). */
export function onlyDigits(value: string): string {
  return value.replace(/\D/g, "");
}

/**
 * Monta um link wa.me com mensagem pré-preenchida.
 * O número precisa estar no formato internacional (DDI + DDD + número).
 */
export function buildWhatsAppUrl(phone: string, message?: string): string {
  const digits = onlyDigits(phone);
  const url = `${WHATSAPP_BASE_URL}/${digits}`;
  const text = message?.trim();

  return text ? `${url}?text=${encodeURIComponent(text)}` : url;
}
