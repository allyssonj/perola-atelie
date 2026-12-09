import { type ContactField, type ContactInput, contactSchema } from "./schema";
import type { ContactFieldErrors, ContactValues } from "./state";

export type ContactValidation =
  | { ok: true; data: ContactInput }
  | { ok: false; fieldErrors: ContactFieldErrors };

function readText(formData: FormData, field: string): string {
  const value = formData.get(field);
  return typeof value === "string" ? value : "";
}

export function readContactValues(formData: FormData): ContactValues {
  return {
    name: readText(formData, "name"),
    phone: readText(formData, "phone"),
    email: readText(formData, "email"),
    interest: readText(formData, "interest"),
    message: readText(formData, "message"),
    consent: formData.get("consent") === "on",
  };
}

/** Mesma validação no navegador (resposta na hora) e no servidor (a que vale). */
export function validateContact(values: ContactValues): ContactValidation {
  const parsed = contactSchema.safeParse(values);

  if (parsed.success) return { ok: true, data: parsed.data };

  const fieldErrors: ContactFieldErrors = {};

  for (const issue of parsed.error.issues) {
    const field = issue.path[0] as ContactField | undefined;
    if (field && !fieldErrors[field]) fieldErrors[field] = issue.message;
  }

  return { ok: false, fieldErrors };
}

/** Ordem dos campos na tela, para focar o primeiro com erro. */
export const CONTACT_FIELD_ORDER: ContactField[] = [
  "name",
  "phone",
  "email",
  "interest",
  "message",
  "consent",
];
