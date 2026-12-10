import type { ApiConnection } from "@/lib/api";
import { buildWhatsAppUrl } from "@/lib/whatsapp";
import { type DeliveryResult, deliverContactMessage } from "./deliver";
import { HONEYPOT_FIELD } from "./honeypot";
import type { ContactInput } from "./schema";
import type { ContactFormState } from "./state";
import { readContactValues, validateContact } from "./validate";
import { buildContactWhatsAppMessage } from "./whatsapp-message";

type ProcessOptions = {
  api?: ApiConnection;
  /** IP do visitante, repassado à API. */
  clientIp?: string;
  whatsappNumber: string;
  deliver?: (options: {
    api?: ApiConnection;
    clientIp?: string;
    input: ContactInput;
  }) => Promise<DeliveryResult>;
};

/**
 * Regra de negócio do formulário de contato, isolada da Server Action para
 * poder ser testada sem o runtime do Next.
 */
export async function processContactForm(
  formData: FormData,
  {
    api,
    clientIp,
    whatsappNumber,
    deliver = deliverContactMessage,
  }: ProcessOptions,
): Promise<ContactFormState> {
  const values = readContactValues(formData);

  // Robô detectado: respondemos como sucesso para não dar pista e não enviamos nada.
  const honeypot = formData.get(HONEYPOT_FIELD);
  if (typeof honeypot === "string" && honeypot !== "") {
    return { status: "success", name: values.name.trim() };
  }

  const validation = validateContact(values);

  if (!validation.ok) {
    return { status: "invalid", values, fieldErrors: validation.fieldErrors };
  }

  const result = await deliver({ api, clientIp, input: validation.data });

  if (result === "sent") {
    return { status: "success", name: validation.data.name };
  }

  return {
    status: "fallback",
    reason: result,
    values,
    whatsappUrl: buildWhatsAppUrl(
      whatsappNumber,
      buildContactWhatsAppMessage(validation.data),
    ),
  };
}
