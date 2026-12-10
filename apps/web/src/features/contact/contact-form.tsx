"use client";

import { Button } from "@perola-atelie/ui/components/button";
import { Input } from "@perola-atelie/ui/components/input";
import { Label } from "@perola-atelie/ui/components/label";
import { Textarea } from "@perola-atelie/ui/components/textarea";
import { CircleAlertIcon, SendIcon } from "lucide-react";
import Link from "next/link";
import { useActionState, useEffect, useId, useRef, useState } from "react";
import { WhatsAppIcon } from "@/components/shared/brand-icons";
import { Bow, Heart } from "@/components/shared/ornaments";
import { formatPhoneBR } from "@/lib/format";
import { submitContact } from "./actions";
import { HONEYPOT_FIELD } from "./honeypot";
import { type ContactField, INTEREST_OPTIONS } from "./schema";
import {
  type ContactFieldErrors,
  emptyContactValues,
  initialContactState,
} from "./state";
import {
  CONTACT_FIELD_ORDER,
  readContactValues,
  validateContact,
} from "./validate";

/** Recria o formulário do zero quando a pessoa quer mandar outra mensagem. */
export function ContactForm() {
  const [formKey, setFormKey] = useState(0);

  return (
    <ContactFormFields
      key={formKey}
      onReset={() => setFormKey((key) => key + 1)}
    />
  );
}

function FieldError({ id, message }: { id: string; message?: string }) {
  if (!message) return null;

  return (
    <p
      id={id}
      className="flex items-start gap-1.5 text-small font-medium text-destructive"
    >
      <CircleAlertIcon aria-hidden="true" className="mt-0.5 size-4 shrink-0" />
      {message}
    </p>
  );
}

function ContactFormFields({ onReset }: { onReset: () => void }) {
  const [state, formAction, isPending] = useActionState(
    submitContact,
    initialContactState,
  );
  const [clientErrors, setClientErrors] = useState<ContactFieldErrors | null>(
    null,
  );
  const [phone, setPhone] = useState("");
  const formRef = useRef<HTMLFormElement>(null);
  const resultRef = useRef<HTMLOutputElement>(null);
  const baseId = useId();

  const values =
    state.status === "invalid" || state.status === "fallback"
      ? state.values
      : emptyContactValues;
  const fieldErrors: ContactFieldErrors =
    clientErrors ?? (state.status === "invalid" ? state.fieldErrors : {});

  const fieldId = (field: ContactField) => `${baseId}-${field}`;
  const errorId = (field: ContactField) => `${baseId}-${field}-erro`;
  const describedBy = (field: ContactField, ...extra: string[]) =>
    [fieldErrors[field] ? errorId(field) : null, ...extra]
      .filter(Boolean)
      .join(" ") || undefined;

  // Leva o foco para o primeiro campo com erro (vindo do navegador ou do servidor).
  useEffect(() => {
    const firstInvalid = CONTACT_FIELD_ORDER.find(
      (field) => fieldErrors[field],
    );
    if (!firstInvalid) return;

    formRef.current
      ?.querySelector<HTMLElement>(`[name="${firstInvalid}"]`)
      ?.focus();
  }, [fieldErrors]);

  // Leva o foco para a mensagem de resultado, para quem navega por teclado ou leitor de tela.
  useEffect(() => {
    if (state.status === "success" || state.status === "fallback") {
      resultRef.current?.focus();
    }
  }, [state.status]);

  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    const validation = validateContact(
      readContactValues(new FormData(event.currentTarget)),
    );

    if (validation.ok) {
      setClientErrors(null);
      return;
    }

    // Erro encontrado no navegador: nem chama o servidor.
    event.preventDefault();
    setClientErrors(validation.fieldErrors);
  }

  if (state.status === "success") {
    return (
      <output
        ref={resultRef}
        tabIndex={-1}
        className="flex flex-col items-center gap-5 py-8 text-center outline-none"
      >
        <Bow className="w-24 text-primary" />
        <h3 className="text-3xl">
          Recebemos{state.name ? `, ${state.name.split(" ")[0]}` : ""}!
        </h3>
        <p className="max-w-sm text-muted-foreground">
          Sua mensagem chegou no ateliê. A gente responde pelo WhatsApp que você
          informou.
        </p>
        <Button type="button" variant="outline" onClick={onReset}>
          Enviar outra mensagem
        </Button>
      </output>
    );
  }

  if (state.status === "fallback") {
    return (
      <output
        ref={resultRef}
        tabIndex={-1}
        className="flex flex-col items-center gap-5 py-8 text-center outline-none"
      >
        <Heart className="size-12 text-primary" />
        <h3 className="text-3xl">Falta só um toque</h3>
        <p className="max-w-sm text-muted-foreground">
          {state.reason === "unavailable"
            ? "Nosso formulário ainda não entrega mensagens direto no ateliê."
            : "Não conseguimos entregar sua mensagem agora."}{" "}
          Ela já está escrita: é só tocar no botão e enviar pelo WhatsApp.
        </p>
        <Button asChild variant="whatsapp" size="lg">
          <a href={state.whatsappUrl} target="_blank" rel="noopener noreferrer">
            <WhatsAppIcon />
            Enviar pelo WhatsApp
          </a>
        </Button>
        <Button type="button" variant="link" onClick={onReset}>
          Voltar ao formulário
        </Button>
      </output>
    );
  }

  return (
    <form
      ref={formRef}
      action={formAction}
      onSubmit={handleSubmit}
      noValidate
      aria-label="Formulário de contato"
      className="flex flex-col gap-6"
    >
      <div className="flex flex-col gap-2">
        <Label htmlFor={fieldId("name")}>Seu nome</Label>
        <Input
          id={fieldId("name")}
          name="name"
          autoComplete="name"
          defaultValue={values.name}
          aria-required="true"
          aria-invalid={fieldErrors.name ? true : undefined}
          aria-describedby={describedBy("name")}
        />
        <FieldError id={errorId("name")} message={fieldErrors.name} />
      </div>

      <div className="grid gap-6 sm:grid-cols-2">
        <div className="flex flex-col gap-2">
          <Label htmlFor={fieldId("phone")}>WhatsApp com DDD</Label>
          <Input
            id={fieldId("phone")}
            name="phone"
            type="tel"
            inputMode="tel"
            autoComplete="tel-national"
            placeholder="(93) 99999-0000"
            value={phone}
            onChange={(event) => setPhone(formatPhoneBR(event.target.value))}
            aria-required="true"
            aria-invalid={fieldErrors.phone ? true : undefined}
            aria-describedby={describedBy("phone")}
          />
          <FieldError id={errorId("phone")} message={fieldErrors.phone} />
        </div>

        <div className="flex flex-col gap-2">
          <Label htmlFor={fieldId("email")}>
            E-mail
            <span className="font-normal text-muted-foreground">
              (opcional)
            </span>
          </Label>
          <Input
            id={fieldId("email")}
            name="email"
            type="email"
            inputMode="email"
            autoComplete="email"
            defaultValue={values.email}
            aria-invalid={fieldErrors.email ? true : undefined}
            aria-describedby={describedBy("email")}
          />
          <FieldError id={errorId("email")} message={fieldErrors.email} />
        </div>
      </div>

      <fieldset
        className="flex flex-col gap-3"
        aria-describedby={describedBy("interest")}
      >
        <legend className="mb-3 text-base leading-tight font-semibold">
          Sobre o que você quer falar?
        </legend>
        <div className="flex flex-wrap gap-2.5">
          {INTEREST_OPTIONS.map((option) => (
            <label
              key={option.value}
              className="relative inline-flex min-h-11 cursor-pointer items-center rounded-full border-2 border-input bg-card px-4 font-medium transition-colors hover:bg-accent has-checked:border-primary has-checked:bg-primary has-checked:text-primary-foreground has-focus-visible:ring-3 has-focus-visible:ring-ring/50"
            >
              <input
                type="radio"
                name="interest"
                value={option.value}
                defaultChecked={values.interest === option.value}
                className="absolute inset-0 cursor-pointer appearance-none rounded-full outline-none"
              />
              {option.label}
            </label>
          ))}
        </div>
        <FieldError id={errorId("interest")} message={fieldErrors.interest} />
      </fieldset>

      <div className="flex flex-col gap-2">
        <Label htmlFor={fieldId("message")}>Mensagem</Label>
        <Textarea
          id={fieldId("message")}
          name="message"
          rows={4}
          maxLength={1000}
          placeholder="Ex.: quero 4 kits para presente, pode me mostrar as cores?"
          defaultValue={values.message}
          aria-required="true"
          aria-invalid={fieldErrors.message ? true : undefined}
          aria-describedby={describedBy("message")}
        />
        <FieldError id={errorId("message")} message={fieldErrors.message} />
      </div>

      {/* Campo-isca: invisível para pessoas, irresistível para robôs. */}
      <div
        aria-hidden="true"
        className="absolute -left-[9999px] size-px overflow-hidden"
      >
        <label>
          Não preencha este campo
          <input
            type="text"
            name={HONEYPOT_FIELD}
            tabIndex={-1}
            autoComplete="off"
            defaultValue=""
          />
        </label>
      </div>

      <div className="flex flex-col gap-2">
        <label className="flex cursor-pointer items-start gap-3">
          <input
            type="checkbox"
            name="consent"
            defaultChecked={values.consent}
            aria-required="true"
            aria-invalid={fieldErrors.consent ? true : undefined}
            aria-describedby={describedBy("consent")}
            className="mt-0.5 size-6 shrink-0 cursor-pointer rounded-md border-2 border-input accent-primary outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          />
          <span className="text-small">
            Aceito que a Pérola Ateliê use estes dados para responder minha
            mensagem, conforme a{" "}
            <Link href="/politica-de-privacidade" className="text-link">
              política de privacidade
            </Link>
            .
          </span>
        </label>
        <FieldError id={errorId("consent")} message={fieldErrors.consent} />
      </div>

      <Button
        type="submit"
        size="lg"
        disabled={isPending}
        className="self-start"
      >
        <SendIcon aria-hidden="true" />
        {isPending ? "Enviando…" : "Enviar mensagem"}
      </Button>
    </form>
  );
}
