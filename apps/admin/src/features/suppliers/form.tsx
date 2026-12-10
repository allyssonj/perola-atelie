"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import {
  FieldGroup,
  SelectField,
  TextareaField,
} from "@/components/resource/fields";
import { ResourceForm } from "@/components/resource/resource-form";
import { TextField } from "@/components/ui/text-field";
import { optionsOf, recordStatusLabels, STATES } from "@/lib/format";
import { createSupplierAction, updateSupplierAction } from "./actions";
import { type SupplierValues, supplierSchema } from "./schema";

const empty: SupplierValues = {
  legalName: "",
  tradeName: "",
  document: "",
  contactName: "",
  phone: "",
  email: "",
  zip: "",
  street: "",
  number: "",
  complement: "",
  district: "",
  city: "",
  state: "",
  notes: "",
  status: "active",
};

const stateOptions = [
  { value: "", label: "—" },
  ...STATES.map((uf) => ({ value: uf, label: uf })),
];

export function SupplierForm({
  supplier,
}: {
  supplier?: { id: string; values: SupplierValues };
}) {
  const form = useForm<SupplierValues>({
    resolver: zodResolver(supplierSchema),
    defaultValues: supplier?.values ?? empty,
  });
  const errors = form.formState.errors;
  const field = (
    name: keyof SupplierValues,
    label: string,
    props: { hint?: string; inputMode?: "numeric" | "tel" | "email" } = {},
  ) => (
    <TextField
      label={label}
      autoComplete="off"
      error={errors[name]?.message}
      {...props}
      {...form.register(name)}
    />
  );

  return (
    <ResourceForm
      form={form}
      fields={Object.keys(empty) as (keyof SupplierValues)[]}
      action={(values) =>
        supplier
          ? updateSupplierAction(supplier.id, values)
          : createSupplierAction(values)
      }
      successMessage={
        supplier ? "Fornecedor atualizado." : "Fornecedor criado."
      }
      successHref={(id) => `/fornecedores/${supplier?.id ?? id}`}
      cancelHref={supplier ? `/fornecedores/${supplier.id}` : "/fornecedores"}
    >
      {field("legalName", "Razão social ou nome")}
      {field("tradeName", "Nome fantasia")}
      {field("document", "CPF ou CNPJ", { hint: "Opcional." })}
      <SelectField
        label="Situação"
        options={optionsOf(recordStatusLabels)}
        {...form.register("status")}
      />

      <FieldGroup legend="Contato">
        {field("contactName", "Pessoa de contato")}
        {field("phone", "Telefone", { inputMode: "tel", hint: "Com DDD." })}
        {field("email", "E-mail", { inputMode: "email" })}
      </FieldGroup>

      <FieldGroup legend="Endereço">
        {field("zip", "CEP", { inputMode: "numeric" })}
        {field("street", "Rua")}
        {field("number", "Número")}
        {field("complement", "Complemento")}
        {field("district", "Bairro")}
        {field("city", "Cidade")}
        <SelectField
          label="UF"
          options={stateOptions}
          error={errors.state?.message}
          {...form.register("state")}
        />
      </FieldGroup>

      <TextareaField
        label="Observações"
        rows={4}
        error={errors.notes?.message}
        {...form.register("notes")}
      />
    </ResourceForm>
  );
}
