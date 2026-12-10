"use client";

import type { components } from "@perola-atelie/api-client";
import { Button } from "@perola-atelie/ui/components/button";
import { Label } from "@perola-atelie/ui/components/label";
import { Textarea } from "@perola-atelie/ui/components/textarea";
import { useRouter } from "next/navigation";
import { useId, useState, useTransition } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { messageStatusLabels, optionsOf } from "@/lib/format";
import { updateMessageAction } from "./actions";

type Status = components["schemas"]["ContactMessageStatus"];

/** Situação e anotação interna, na página de detalhes. */
export function MessageTreatment({
  id,
  status: current,
  notes: saved,
}: {
  id: string;
  status: Status;
  notes: string;
}) {
  const router = useRouter();
  const statusId = useId();
  const notesId = useId();
  const [status, setStatus] = useState<Status>(current);
  const [notes, setNotes] = useState(saved);
  const [error, setError] = useState<string>();
  const [pending, startTransition] = useTransition();

  function save(event: React.FormEvent) {
    event.preventDefault();
    startTransition(async () => {
      const result = await updateMessageAction(id, { status, notes });
      if (!result.ok) {
        setError(result.fieldErrors.notes ?? result.message);
        return;
      }
      setError(undefined);
      toast.success("Mensagem atualizada.");
      router.refresh();
    });
  }

  return (
    <form onSubmit={save} className="flex flex-col gap-3">
      {error ? <Alert tone="error">{error}</Alert> : null}
      <div className="flex flex-col gap-1.5">
        <Label htmlFor={statusId}>Situação</Label>
        <select
          id={statusId}
          value={status}
          onChange={(event) => setStatus(event.target.value as Status)}
          className="h-11 w-fit rounded-xl border-2 border-input bg-card px-3 outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          {optionsOf(messageStatusLabels).map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </div>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor={notesId}>Anotação interna</Label>
        <Textarea
          id={notesId}
          value={notes}
          maxLength={2000}
          onChange={(event) => setNotes(event.target.value)}
        />
      </div>
      <Button type="submit" size="sm" disabled={pending} className="w-fit">
        {pending ? "Salvando…" : "Salvar"}
      </Button>
    </form>
  );
}
