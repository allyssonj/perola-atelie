"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import type { components } from "@perola-atelie/api-client";
import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import {
  Checkbox,
  FieldGroup,
  SelectField,
  TextareaField,
} from "@/components/resource/fields";
import { ResourceForm } from "@/components/resource/resource-form";
import { TextField } from "@/components/ui/text-field";
import {
  optionsOf,
  productKindLabels,
  productStatusLabels,
  recordStatusLabels,
} from "@/lib/format";
import { createProductAction, updateProductAction } from "./actions";
import { type ProductValues, productSchema } from "./schema";
import { buildGrid, MAX_VARIANTS, variantKey } from "./variants";

type Attribute = components["schemas"]["AttributeDetail"];

const emptyProduct: ProductValues = {
  name: "",
  slug: "",
  kind: "kit",
  status: "draft",
  summary: "",
  description: "",
  includes: "",
  price: "",
  madeToOrder: false,
  trackStock: false,
  position: "0",
  values: {},
  variants: buildGrid([], []),
};

export function ProductForm({
  attributes,
  product,
}: {
  attributes: Attribute[];
  product?: { id: string } & ProductValues;
}) {
  const form = useForm<ProductValues>({
    resolver: zodResolver(productSchema),
    defaultValues: product ?? {
      ...emptyProduct,
      // Todo campo descritivo começa vazio, para o formulário não "nascer sujo".
      values: Object.fromEntries(
        attributes.filter((a) => !a.isVariant).map((a) => [a.id, ""]),
      ),
    },
  });
  const errors = form.formState.errors;
  const variants = useWatch({ control: form.control, name: "variants" });
  const [gridError, setGridError] = useState<string>();

  const used = new Set(product?.variants.flatMap((v) => v.optionIds));
  const [selected, setSelected] = useState(used);

  // Inativos só aparecem se este produto já os usa.
  const variationAttributes = attributes
    .filter((attribute) => attribute.isVariant)
    .map((attribute) => ({
      ...attribute,
      options: attribute.options.filter(
        (option) =>
          used.has(option.id) ||
          (attribute.status === "active" && option.status === "active"),
      ),
    }))
    .filter((attribute) => attribute.options.length > 0);
  const descriptive = attributes.filter(
    (attribute) =>
      !attribute.isVariant &&
      (attribute.status === "active" || product?.values[attribute.id]),
  );

  const optionLabel = new Map(
    attributes.flatMap((a) => a.options.map((o) => [o.id, o.label])),
  );

  function toggle(optionId: string, checked: boolean) {
    const next = new Set(selected);
    if (checked) next.add(optionId);
    else next.delete(optionId);
    const grid = buildGrid(
      variationAttributes.map((attribute) =>
        attribute.options.filter((o) => next.has(o.id)).map((o) => o.id),
      ),
      form.getValues("variants"),
    );
    if (grid.length > MAX_VARIANTS) {
      setGridError(`Passa de ${MAX_VARIANTS} variações. Marque menos opções.`);
      return;
    }
    setGridError(undefined);
    setSelected(next);
    form.setValue("variants", grid, { shouldDirty: true });
  }

  const isGrid = variants.some((variant) => variant.optionIds.length > 0);
  const nameOf = (ids: string[]) =>
    ids.map((id) => optionLabel.get(id)).join(" / ");

  return (
    <ResourceForm
      form={form}
      fields={[
        "name",
        "slug",
        "summary",
        "description",
        "includes",
        "price",
        "position",
        ...variants.flatMap((_, i) => [
          `variants.${i}.sku` as const,
          `variants.${i}.price` as const,
          `variants.${i}.minStock` as const,
        ]),
      ]}
      action={(values) =>
        product
          ? updateProductAction(product.id, values)
          : createProductAction(values)
      }
      successMessage={
        product
          ? "Produto atualizado."
          : "Produto criado. Agora envie as fotos."
      }
      successHref={(id) =>
        product ? `/produtos/${product.id}` : `/produtos/${id}/editar`
      }
      cancelHref={product ? `/produtos/${product.id}` : "/produtos"}
    >
      <TextField
        label="Nome"
        autoComplete="off"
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
      <div className="grid gap-4 sm:grid-cols-2">
        <SelectField
          label="Tipo"
          options={optionsOf(productKindLabels)}
          {...form.register("kind")}
        />
        <SelectField
          label="Situação"
          options={optionsOf(productStatusLabels)}
          hint="Só produto ativo aparece no site."
          {...form.register("status")}
        />
      </div>
      <TextareaField
        label="Resumo"
        hint="Aparece no cartão do site."
        error={errors.summary?.message}
        {...form.register("summary")}
      />
      <TextareaField
        label="O que acompanha"
        hint="Um item por linha."
        error={errors.includes?.message}
        {...form.register("includes")}
      />
      <TextareaField
        label="Descrição"
        error={errors.description?.message}
        {...form.register("description")}
      />
      <div className="grid gap-4 sm:grid-cols-2">
        <TextField
          label="Preço (R$)"
          inputMode="decimal"
          autoComplete="off"
          hint="Em branco: “Valor sob consulta”."
          error={errors.price?.message}
          {...form.register("price")}
        />
        <TextField
          label="Ordem no site"
          inputMode="numeric"
          hint="Menor aparece primeiro."
          error={errors.position?.message}
          {...form.register("position")}
        />
      </div>
      <Checkbox
        label="Sob encomenda"
        hint="Aparece no site mesmo sem saldo."
        {...form.register("madeToOrder")}
      />
      <Checkbox
        label="Controla estoque"
        hint="Sem saldo e sem ser sob encomenda, o produto sai do site. O saldo vem das movimentações de estoque."
        {...form.register("trackStock")}
      />

      {descriptive.length > 0 ? (
        <FieldGroup legend="Atributos">
          {descriptive.map((attribute) =>
            attribute.inputType === "select" ? (
              <SelectField
                key={attribute.id}
                label={attribute.name}
                options={[
                  { value: "", label: "Não informar" },
                  ...attribute.options
                    .filter(
                      (o) =>
                        o.status === "active" ||
                        product?.values[attribute.id] === o.id,
                    )
                    .map((o) => ({ value: o.id, label: o.label })),
                ]}
                {...form.register(`values.${attribute.id}`)}
              />
            ) : (
              <TextField
                key={attribute.id}
                label={attribute.name}
                autoComplete="off"
                inputMode={
                  attribute.inputType === "number" ? "decimal" : undefined
                }
                error={errors.values?.[attribute.id]?.message}
                {...form.register(`values.${attribute.id}`)}
              />
            ),
          )}
        </FieldGroup>
      ) : null}

      {variationAttributes.length > 0 ? (
        <FieldGroup legend="Variações" error={gridError}>
          <p className="text-small text-muted-foreground">
            Marque as opções que o produto tem: cada combinação vira uma
            variação. A que você não vende pode ficar inativa.
          </p>
          {variationAttributes.map((attribute) => (
            <fieldset key={attribute.id} className="flex flex-col gap-2">
              <legend className="mb-1 text-small font-semibold">
                {attribute.name}
              </legend>
              <div className="flex flex-wrap gap-x-5 gap-y-2">
                {attribute.options.map((option) => (
                  <Checkbox
                    key={option.id}
                    label={option.label}
                    checked={selected.has(option.id)}
                    onChange={(event) =>
                      toggle(option.id, event.target.checked)
                    }
                  />
                ))}
              </div>
            </fieldset>
          ))}
        </FieldGroup>
      ) : null}

      <FieldGroup
        legend={isGrid ? "Grade de variações" : "Estoque"}
        error={errors.variants?.root?.message}
      >
        {variants.map((variant, index) => {
          const name = nameOf(variant.optionIds);
          const suffix = isGrid ? ` de ${name}` : "";
          const rowErrors = errors.variants?.[index];
          return (
            <div
              key={variantKey(variant.optionIds)}
              className="grid items-start gap-2 border-b border-border pb-3 last:border-0 last:pb-0 sm:grid-cols-4"
            >
              {isGrid ? (
                <p className="font-semibold sm:col-span-4">{name}</p>
              ) : null}
              <TextField
                label={`SKU${suffix}`}
                autoComplete="off"
                placeholder="automático"
                error={rowErrors?.sku?.message}
                {...form.register(`variants.${index}.sku`)}
              />
              {isGrid ? (
                <TextField
                  label={`Preço${suffix}`}
                  inputMode="decimal"
                  autoComplete="off"
                  placeholder="o do produto"
                  error={rowErrors?.price?.message}
                  {...form.register(`variants.${index}.price`)}
                />
              ) : null}
              <TextField
                label={`Estoque mínimo${suffix}`}
                inputMode="numeric"
                error={rowErrors?.minStock?.message}
                {...form.register(`variants.${index}.minStock`)}
              />
              {isGrid ? (
                <SelectField
                  label={`Situação${suffix}`}
                  options={optionsOf(recordStatusLabels)}
                  {...form.register(`variants.${index}.status`)}
                />
              ) : null}
            </div>
          );
        })}
      </FieldGroup>
    </ResourceForm>
  );
}
