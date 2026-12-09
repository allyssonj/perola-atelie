import { type ContactInput, interestLabel } from "./schema";

/**
 * Converte os dados do formulário em uma mensagem pronta para o WhatsApp.
 * É o plano B quando a API de contato ainda não está disponível.
 */
export function buildContactWhatsAppMessage(
  input: Pick<ContactInput, "name" | "interest" | "message">,
): string {
  return [
    `Olá! Sou ${input.name} e vim pelo site.`,
    `Assunto: ${interestLabel(input.interest)}`,
    "",
    input.message,
  ].join("\n");
}
