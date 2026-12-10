"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import type { components } from "@perola-atelie/api-client";
import { Label } from "@perola-atelie/ui/components/label";
import { Textarea } from "@perola-atelie/ui/components/textarea";
import { useForm } from "react-hook-form";
import { Checkbox, FieldGroup } from "@/components/resource/fields";
import { ResourceForm } from "@/components/resource/resource-form";
import { TextField } from "@/components/ui/text-field";
import { optionsOf, roleStatusLabels } from "@/lib/format";
import { createRoleAction, updateRoleAction } from "./actions";
import { type RoleValues, roleSchema } from "./schema";

type Permission = components["schemas"]["Permission"];

export function RoleForm({
  permissions,
  role,
}: {
  permissions: Permission[];
  role?: { id: string; isSystem: boolean } & RoleValues;
}) {
  const form = useForm<RoleValues>({
    resolver: zodResolver(roleSchema),
    defaultValues: role ?? {
      label: "",
      slug: "",
      description: "",
      status: "active",
      require2fa: false,
      permissionIds: [],
    },
  });
  const errors = form.formState.errors;

  // As exclusivas do super admin nem aparecem: a API recusa atribuí-las.
  const modules = Map.groupBy(
    permissions.filter((permission) => !permission.superAdminOnly),
    (permission) => permission.module,
  );

  return (
    <ResourceForm
      form={form}
      fields={["label", "slug", "description", "permissionIds"]}
      action={(values) =>
        role ? updateRoleAction(role.id, values) : createRoleAction(values)
      }
      successMessage={role ? "Role atualizada." : "Role criada."}
      successHref={(id) => `/roles/${role?.id ?? id}`}
      cancelHref={role ? `/roles/${role.id}` : "/roles"}
    >
      <TextField
        label="Nome"
        autoComplete="off"
        error={errors.label?.message}
        {...form.register("label")}
      />
      <TextField
        label="Identificador"
        autoComplete="off"
        readOnly={role?.isSystem}
        hint={
          role?.isSystem
            ? "O identificador de uma role de sistema não muda."
            : "Opcional: em branco, é gerado a partir do nome."
        }
        error={errors.slug?.message}
        {...form.register("slug")}
      />
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="description">Descrição</Label>
        <Textarea id="description" {...form.register("description")} />
        {errors.description ? (
          <p role="alert" className="text-small text-destructive">
            {errors.description.message}
          </p>
        ) : null}
      </div>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="status">Situação</Label>
        <select
          id="status"
          className="h-11 w-fit rounded-xl border-2 border-input bg-card px-3 outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          {...form.register("status")}
        >
          {optionsOf(roleStatusLabels).map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </div>
      <Checkbox
        label="Exigir 2FA"
        hint="Quem tem esta role precisa configurar o 2FA para usar o painel."
        {...form.register("require2fa")}
      />
      {errors.permissionIds ? (
        <p role="alert" className="text-small text-destructive">
          {errors.permissionIds.message}
        </p>
      ) : null}
      {[...modules].map(([module, items]) => (
        <FieldGroup key={module} legend={module}>
          {items.map((permission) => (
            <Checkbox
              key={permission.id}
              value={permission.id}
              label={permission.label}
              hint={permission.slug}
              {...form.register("permissionIds")}
            />
          ))}
        </FieldGroup>
      ))}
      <p className="text-small text-muted-foreground">
        Usuários, roles, permissões e auditoria são exclusivos do super admin e
        não podem ser atribuídos.
      </p>
    </ResourceForm>
  );
}
