"use server";

import { env } from "@/config/env";
import { siteConfig } from "@/config/site";
import { processContactForm } from "./process";
import type { ContactFormState } from "./state";

export async function submitContact(
  _previousState: ContactFormState,
  formData: FormData,
): Promise<ContactFormState> {
  return processContactForm(formData, {
    apiUrl: env.API_URL,
    whatsappNumber: siteConfig.contact.whatsapp.number,
  });
}
