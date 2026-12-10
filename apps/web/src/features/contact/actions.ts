"use server";

import { clientIpFrom } from "@perola-atelie/api-client/client-ip";
import { headers } from "next/headers";
import { env } from "@/config/env";
import { siteConfig } from "@/config/site";
import { apiConnectionFrom } from "@/lib/api";
import { processContactForm } from "./process";
import type { ContactFormState } from "./state";

export async function submitContact(
  _previousState: ContactFormState,
  formData: FormData,
): Promise<ContactFormState> {
  return processContactForm(formData, {
    api: apiConnectionFrom(env),
    clientIp: clientIpFrom(await headers()),
    whatsappNumber: siteConfig.contact.whatsapp.number,
  });
}
