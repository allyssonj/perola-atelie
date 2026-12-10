"use client";

import type { components } from "@perola-atelie/api-client";
import { useActionState } from "react";
import { FormAlerts } from "@/components/auth/form-alerts";
import { SubmitButton } from "@/components/ui/submit-button";
import { revokeSessionAction } from "@/features/auth/actions";
import { idleState } from "@/features/auth/state";

type SessionSummary = components["schemas"]["SessionSummary"];

const formatter = new Intl.DateTimeFormat("pt-BR", {
  dateStyle: "short",
  timeStyle: "short",
  timeZone: "America/Belem",
});

function RevokeForm({ id }: { id: string }) {
  const [state, action] = useActionState(revokeSessionAction, idleState);

  return (
    <form action={action} className="flex flex-col items-end gap-1">
      <input type="hidden" name="id" value={id} />
      <SubmitButton variant="outline" size="sm" pendingLabel="Encerrando…">
        Encerrar
      </SubmitButton>
      <FormAlerts state={state} />
    </form>
  );
}

/** Sessões abertas da conta. A atual aparece marcada e sem botão de encerrar. */
export function SessionsList({ sessions }: { sessions: SessionSummary[] }) {
  return (
    <ul className="divide-y divide-border rounded-xl border border-border bg-card">
      {sessions.map((item) => (
        <li
          key={item.id}
          className="flex flex-wrap items-center justify-between gap-3 px-4 py-3"
        >
          <div className="min-w-0 text-small">
            <p className="flex flex-wrap items-center gap-2 font-medium">
              <span className="truncate">
                {item.userAgent || "Aparelho desconhecido"}
              </span>
              {item.current ? (
                <span className="rounded-full bg-accent px-2 py-0.5 text-eyebrow font-semibold text-accent-foreground">
                  Esta sessão
                </span>
              ) : null}
            </p>
            <p className="text-muted-foreground">
              {item.ip ? `IP ${item.ip} · ` : ""}
              Iniciada em {formatter.format(new Date(item.createdAt))} · Última
              atividade {formatter.format(new Date(item.lastSeenAt))}
            </p>
          </div>
          {item.current ? null : <RevokeForm id={item.id} />}
        </li>
      ))}
    </ul>
  );
}
