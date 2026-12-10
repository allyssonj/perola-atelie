"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import type { components } from "@perola-atelie/api-client";
import { Button } from "@perola-atelie/ui/components/button";
import { PlusIcon, Trash2Icon } from "lucide-react";
import { useFieldArray, useForm } from "react-hook-form";
import {
  FieldGroup,
  SelectField,
  TextareaField,
} from "@/components/resource/fields";
import { ResourceForm } from "@/components/resource/resource-form";
import { TextField } from "@/components/ui/text-field";
import { createMovementAction } from "./actions";
import {
  type MovementKind,
  movementKinds,
  reasonLabels,
  variantLabel,
} from "./labels";
import { type MovementValues, movementSchema } from "./schema";

const emptyItem = { variantId: "", quantity: "", unitCostCents: "" };

export function MovementForm({
  kind,
  today,
  options,
}: {
  kind: MovementKind;
  today: string;
  options: components["schemas"]["MovementOptions"];
}) {
  const config = movementKinds[kind];
  const form = useForm<MovementValues>({
    resolver: zodResolver(movementSchema),
    defaultValues: {
      reason: config.reasons[0] ?? "",
      supplierId: "",
      documentNumber: "",
      occurredOn: today,
      notes: "",
      items: [emptyItem],
    },
  });
  const items = useFieldArray({ control: form.control, name: "items" });
  const errors = form.formState.errors;
  const entry = kind === "entrada";
  const counting = kind === "ajuste";

  const variants = [
    { value: "", label: "Escolha…" },
    ...options.variants.map((variant) => ({
      value: variant.variantId,
      label: `${variantLabel(variant)} (${variant.sku}) · saldo ${variant.quantity}`,
    })),
  ];

  return (
    <ResourceForm
      form={form}
      fields={[
        "reason",
        "supplierId",
        "documentNumber",
        "occurredOn",
        "notes",
        ...items.fields.flatMap((_, i) => [
          `items.${i}.variantId` as const,
          `items.${i}.quantity` as const,
          `items.${i}.unitCostCents` as const,
        ]),
      ]}
      action={(values) => createMovementAction(kind, values)}
      successMessage="Movimentação registrada."
      successHref={(id) => `/estoque/movimentacoes/${id}`}
      cancelHref="/estoque/movimentacoes"
    >
      {config.reasons.length > 0 ? (
        <SelectField
          label="Motivo"
          options={config.reasons.map((reason) => ({
            value: reason,
            label: reasonLabels[reason],
          }))}
          error={errors.reason?.message}
          {...form.register("reason")}
        />
      ) : null}
      {entry ? (
        <>
          <SelectField
            label="Fornecedor"
            hint="Obrigatório em compra."
            options={[
              { value: "", label: "—" },
              ...options.suppliers.map((s) => ({ value: s.id, label: s.name })),
            ]}
            error={errors.supplierId?.message}
            {...form.register("supplierId")}
          />
          <TextField
            label="Número do documento"
            autoComplete="off"
            hint="Nota ou recibo, se houver."
            error={errors.documentNumber?.message}
            {...form.register("documentNumber")}
          />
        </>
      ) : null}
      <TextField
        label="Data"
        type="date"
        max={today}
        error={errors.occurredOn?.message}
        {...form.register("occurredOn")}
      />

      <FieldGroup legend="Itens" error={errors.items?.root?.message}>
        {options.variants.length === 0 ? (
          <p className="text-small text-muted-foreground">
            Nenhum produto controla estoque ainda. Ligue “Controla estoque” no
            cadastro do produto.
          </p>
        ) : null}
        {items.fields.map((field, index) => {
          const position = index + 1;
          return (
            <div
              key={field.id}
              className="flex flex-col gap-2 border-b border-border pb-3 last:border-0"
            >
              <SelectField
                label={`Produto ${position}`}
                options={variants}
                error={errors.items?.[index]?.variantId?.message}
                {...form.register(`items.${index}.variantId`)}
              />
              <div className="flex flex-wrap items-start gap-2">
                <TextField
                  label={
                    counting
                      ? `Quantidade contada ${position}`
                      : `Quantidade ${position}`
                  }
                  inputMode="numeric"
                  autoComplete="off"
                  error={errors.items?.[index]?.quantity?.message}
                  {...form.register(`items.${index}.quantity`)}
                />
                {entry ? (
                  <TextField
                    label={`Custo unitário ${position} (R$)`}
                    inputMode="decimal"
                    autoComplete="off"
                    error={errors.items?.[index]?.unitCostCents?.message}
                    {...form.register(`items.${index}.unitCostCents`)}
                  />
                ) : null}
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  className="mt-7"
                  aria-label={`Remover item ${position}`}
                  disabled={items.fields.length === 1}
                  onClick={() => items.remove(index)}
                >
                  <Trash2Icon aria-hidden="true" />
                </Button>
              </div>
            </div>
          );
        })}
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="self-start"
          onClick={() => items.append(emptyItem)}
        >
          <PlusIcon aria-hidden="true" />
          Adicionar item
        </Button>
      </FieldGroup>

      <TextareaField
        label="Observações"
        rows={3}
        error={errors.notes?.message}
        {...form.register("notes")}
      />
    </ResourceForm>
  );
}
