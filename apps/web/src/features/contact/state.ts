import type { ContactField } from "./schema";

/** Valores devolvidos ao formulário para não apagar o que a pessoa digitou. */
export type ContactValues = {
  name: string;
  phone: string;
  email: string;
  interest: string;
  message: string;
  consent: boolean;
};

export type ContactFieldErrors = Partial<Record<ContactField, string>>;

export type ContactFormState =
  | { status: "idle" }
  | {
      status: "invalid";
      values: ContactValues;
      fieldErrors: ContactFieldErrors;
    }
  | { status: "success"; name: string }
  /** A API não recebeu a mensagem; oferecemos o WhatsApp com o texto pronto. */
  | {
      status: "fallback";
      reason: "unavailable" | "failed";
      values: ContactValues;
      whatsappUrl: string;
    };

export const initialContactState: ContactFormState = { status: "idle" };

export const emptyContactValues: ContactValues = {
  name: "",
  phone: "",
  email: "",
  interest: "",
  message: "",
  consent: false,
};
