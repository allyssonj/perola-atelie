import { Button } from "@perola-atelie/ui/components/button";
import type { Metadata } from "next";
import { ConfirmButton } from "@/components/resource/confirm-button";
import { DetailsSection } from "@/components/resource/details";
import { Forbidden } from "@/components/resource/forbidden";
import { PageHeader } from "@/components/resource/page-header";
import { deleteMessageAction } from "@/features/messages/actions";
import { MessageTreatment } from "@/features/messages/treatment";
import { getApi } from "@/lib/api";
import { call } from "@/lib/api-client";
import {
  formatDateTime,
  formatPhone,
  interestLabels,
  messageStatusLabels,
  whatsappLink,
} from "@/lib/format";
import { unwrap } from "@/lib/load";
import { can, requirePermission } from "@/lib/permissions";

export const metadata: Metadata = { title: "Mensagem" };

export default async function MessagePage({
  params,
}: PageProps<"/mensagens/[id]">) {
  const { session, allowed } = await requirePermission("contact-messages.view");
  if (!allowed) return <Forbidden />;

  const { id } = await params;
  const api = await getApi();
  const message = unwrap(
    await call(() =>
      api.GET("/v1/admin/contact-messages/{id}", {
        params: { path: { id } },
      }),
    ),
  );

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6">
      <PageHeader
        title={message.name}
        crumbs={[
          { label: "Mensagens", href: "/mensagens" },
          { label: message.name },
        ]}
        actions={
          <>
            {/* Mensagem anonimizada por prazo não tem mais telefone. */}
            {message.phone === "-" ? null : (
              <Button asChild variant="whatsapp" size="sm">
                <a
                  href={whatsappLink(message.phone, message.name)}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  Responder no WhatsApp
                </a>
              </Button>
            )}
            {can(session, "contact-messages.delete") ? (
              <ConfirmButton
                label="Excluir"
                confirmation={{
                  title: "Excluir mensagem?",
                  description: `A mensagem de ${message.name} será apagada de vez, sem como recuperar.`,
                  confirmLabel: "Excluir",
                  successMessage: "Mensagem excluída.",
                  redirectTo: "/mensagens",
                  run: deleteMessageAction.bind(null, message.id),
                }}
              />
            ) : null}
          </>
        }
      />

      <DetailsSection title="Mensagem">
        <p className="text-small whitespace-pre-wrap">{message.message}</p>
      </DetailsSection>

      <DetailsSection
        title="Dados"
        items={[
          ["WhatsApp", formatPhone(message.phone)],
          ["E-mail", message.email || "—"],
          ["Interesse", interestLabels[message.interest]],
          ["Recebida em", formatDateTime(message.createdAt)],
          ["Origem", message.source],
          [
            "Consentimento",
            `${formatDateTime(message.consentAt)} (texto ${message.consentTextVersion})`,
          ],
          [
            "Última alteração",
            message.handledAt
              ? `${message.handledByName ?? "—"}, ${formatDateTime(message.handledAt)}`
              : "—",
          ],
        ]}
      />

      {can(session, "contact-messages.update") ? (
        <DetailsSection title="Tratamento">
          <MessageTreatment
            id={message.id}
            status={message.status}
            notes={message.notes ?? ""}
          />
        </DetailsSection>
      ) : (
        <DetailsSection
          title="Tratamento"
          items={[
            ["Situação", messageStatusLabels[message.status]],
            ["Anotação", message.notes || "—"],
          ]}
        />
      )}
    </div>
  );
}
