"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@perola-atelie/ui/components/button";
import { ArrowDownIcon, ArrowUpIcon, PlusIcon, Trash2Icon } from "lucide-react";
import { useFieldArray, useForm, useWatch } from "react-hook-form";
import {
  Checkbox,
  FieldGroup,
  SelectField,
} from "@/components/resource/fields";
import { ResourceForm } from "@/components/resource/resource-form";
import { TextField } from "@/components/ui/text-field";
import {
  attributeTypeLabels,
  optionsOf,
  recordStatusLabels,
} from "@/lib/format";
import { createAttributeAction, updateAttributeAction } from "./actions";
import { type AttributeValues, attributeSchema } from "./schema";

export function AttributeForm({
  attribute,
}: {
  attribute?: { id: string; inUse: boolean } & AttributeValues;
}) {
  const form = useForm<AttributeValues>({
    resolver: zodResolver(attributeSchema),
    defaultValues: attribute ?? {
      name: "",
      slug: "",
      inputType: "select",
      isVariant: false,
      status: "active",
      position: "0",
      options: [],
    },
  });
  const options = useFieldArray({ control: form.control, name: "options" });
  const inputType = useWatch({ control: form.control, name: "inputType" });
  const errors = form.formState.errors;
  const locked = attribute?.inUse ?? false;
  const lockedHint = "Não muda enquanto houver produto usando o atributo.";

  return (
    <ResourceForm
      form={form}
      fields={[
        "name",
        "slug",
        "position",
        ...options.fields.map((_, i) => `options.${i}.label` as const),
      ]}
      action={(values) =>
        attribute
          ? updateAttributeAction(attribute.id, values)
          : createAttributeAction(values)
      }
      successMessage={attribute ? "Atributo atualizado." : "Atributo criado."}
      successHref={(id) => `/atributos/${attribute?.id ?? id}`}
      cancelHref={attribute ? `/atributos/${attribute.id}` : "/atributos"}
    >
      <TextField
        label="Nome"
        autoComplete="off"
        hint="Ex.: Cor, Tamanho, Material."
        error={errors.name?.message}
        {...form.register("name")}
      />
      <TextField
        label="Identificador"
        autoComplete="off"
        hint="Opcional: em branco, é gerado a partir do nome."
        error={errors.slug?.message}
        {...form.register("slug")}
      />
      <SelectField
        label="Tipo"
        options={optionsOf(attributeTypeLabels)}
        hint={locked ? lockedHint : undefined}
        {...form.register("inputType")}
      />
      {inputType === "select" ? (
        <Checkbox
          label="Gera variação"
          hint={
            locked
              ? lockedHint
              : "Cada opção vira uma variação do produto, com SKU, preço e estoque próprios."
          }
          {...form.register("isVariant")}
        />
      ) : null}
      <SelectField
        label="Situação"
        options={optionsOf(recordStatusLabels)}
        {...form.register("status")}
      />
      <TextField
        label="Ordem"
        inputMode="numeric"
        hint="Menor aparece primeiro."
        error={errors.position?.message}
        {...form.register("position")}
      />

      {inputType === "select" ? (
        <FieldGroup legend="Opções" error={errors.options?.root?.message}>
          {options.fields.length === 0 ? (
            <p className="text-small text-muted-foreground">
              Nenhuma opção ainda.
            </p>
          ) : null}
          {options.fields.map((field, index) => {
            const position = index + 1;
            return (
              <div
                key={field.id}
                className="grid items-start gap-2 border-b border-border pb-3 last:border-0 sm:grid-cols-[1fr_8rem_8rem_auto]"
              >
                <TextField
                  label={`Opção ${position}`}
                  autoComplete="off"
                  error={errors.options?.[index]?.label?.message}
                  {...form.register(`options.${index}.label`)}
                />
                <TextField
                  label={`Cor ${position}`}
                  autoComplete="off"
                  placeholder="#e8a0b4"
                  error={errors.options?.[index]?.colorHex?.message}
                  {...form.register(`options.${index}.colorHex`)}
                />
                <SelectField
                  label={`Situação ${position}`}
                  options={optionsOf(recordStatusLabels)}
                  {...form.register(`options.${index}.status`)}
                />
                <div className="flex gap-1 sm:pt-7">
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Subir opção ${position}`}
                    disabled={index === 0}
                    onClick={() => options.move(index, index - 1)}
                  >
                    <ArrowUpIcon aria-hidden="true" />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Descer opção ${position}`}
                    disabled={index === options.fields.length - 1}
                    onClick={() => options.move(index, index + 1)}
                  >
                    <ArrowDownIcon aria-hidden="true" />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Remover opção ${position}`}
                    title={
                      field.inUse
                        ? "Em uso por um produto: desative em vez de remover."
                        : undefined
                    }
                    disabled={field.inUse}
                    onClick={() => options.remove(index)}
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
            onClick={() =>
              options.append({
                optionId: "",
                inUse: false,
                label: "",
                colorHex: "",
                status: "active",
              })
            }
          >
            <PlusIcon aria-hidden="true" />
            Adicionar opção
          </Button>
        </FieldGroup>
      ) : null}
    </ResourceForm>
  );
}
