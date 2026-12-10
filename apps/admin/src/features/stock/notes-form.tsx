"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { TextareaField } from "@/components/resource/fields";
import { ResourceForm } from "@/components/resource/resource-form";
import { updateNotesAction } from "./actions";
import { type NotesValues, notesSchema } from "./schema";

export function NotesForm({ id, notes }: { id: string; notes: string }) {
  const form = useForm<NotesValues>({
    resolver: zodResolver(notesSchema),
    defaultValues: { notes },
  });
  const href = `/estoque/movimentacoes/${id}`;

  return (
    <ResourceForm
      form={form}
      fields={["notes"]}
      action={(values) => updateNotesAction(id, values)}
      successMessage="Observações atualizadas."
      successHref={() => href}
      cancelHref={href}
    >
      <TextareaField
        label="Observações"
        rows={6}
        hint="Quantidades não se editam: para corrigir, estorne e lance de novo."
        error={form.formState.errors.notes?.message}
        {...form.register("notes")}
      />
    </ResourceForm>
  );
}
