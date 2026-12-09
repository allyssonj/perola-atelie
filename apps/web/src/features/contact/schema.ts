import { z } from "zod";

export const INTEREST_OPTIONS = [
  { value: "kit", label: "Kit sousplat + xícara" },
  { value: "avulso", label: "Sousplat avulso" },
  { value: "personalizado", label: "Encomenda personalizada" },
  { value: "outro", label: "Outro assunto" },
] as const;

export type Interest = (typeof INTEREST_OPTIONS)[number]["value"];

const interestValues = INTEREST_OPTIONS.map((option) => option.value) as [
  Interest,
  ...Interest[],
];

/** Telefone brasileiro com DDD: 10 dígitos (fixo) ou 11 (celular começando com 9). */
function isValidBrazilianPhone(value: string): boolean {
  const digits = value.replace(/\D/g, "");

  if (digits.length === 11) return digits[2] === "9";
  return digits.length === 10;
}

export const contactSchema = z.object({
  name: z
    .string()
    .trim()
    .min(2, "Conte pra gente o seu nome.")
    .max(80, "Use até 80 caracteres."),
  phone: z
    .string()
    .trim()
    .refine(
      isValidBrazilianPhone,
      "Informe o WhatsApp com DDD, ex.: (93) 99999-0000.",
    ),
  email: z
    .union([
      z.literal(""),
      z.string().trim().email("Confira o e-mail digitado."),
    ])
    .transform((value) => (value === "" ? undefined : value)),
  interest: z.enum(interestValues, {
    error: "Escolha sobre o que você quer falar.",
  }),
  message: z
    .string()
    .trim()
    .min(10, "Escreva pelo menos uma frase sobre o que você procura.")
    .max(1000, "Use até 1000 caracteres."),
  consent: z.literal(true, {
    error: "Precisamos do seu aceite para responder a mensagem.",
  }),
});

export type ContactInput = z.infer<typeof contactSchema>;
export type ContactField = keyof ContactInput;

export function interestLabel(value: Interest): string {
  return (
    INTEREST_OPTIONS.find((option) => option.value === value)?.label ?? value
  );
}
