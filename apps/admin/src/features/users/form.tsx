"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import type { components } from "@perola-atelie/api-client";
import { useForm } from "react-hook-form";
import { Checkbox, FieldGroup } from "@/components/resource/fields";
import { ResourceForm } from "@/components/resource/resource-form";
import { TextField } from "@/components/ui/text-field";
import { createUserAction, updateUserAction } from "./actions";
import { type UserValues, userSchema } from "./schema";

type Role = components["schemas"]["RoleSummary"];

export function UserForm({
  roles,
  user,
}: {
  roles: Role[];
  /** Ausente = adicionar (envia convite). */
  user?: { id: string } & UserValues;
}) {
  const form = useForm<UserValues>({
    resolver: zodResolver(userSchema),
    defaultValues: user ?? {
      name: "",
      email: "",
      roleIds: [],
      active: true,
    },
  });
  const errors = form.formState.errors;

  return (
    <ResourceForm
      form={form}
      fields={["name", "email", "roleIds"]}
      action={(values) =>
        user ? updateUserAction(user.id, values) : createUserAction(values)
      }
      successMessage={user ? "Usuário atualizado." : "Convite enviado."}
      successHref={(id) => `/usuarios/${user?.id ?? id}`}
      cancelHref={user ? `/usuarios/${user.id}` : "/usuarios"}
    >
      <TextField
        label="Nome"
        autoComplete="off"
        error={errors.name?.message}
        {...form.register("name")}
      />
      <TextField
        label="E-mail"
        type="email"
        autoComplete="off"
        hint={
          user
            ? "Trocar o e-mail encerra as sessões e cancela os links já enviados."
            : "O convite para definir a senha vai para este endereço."
        }
        error={errors.email?.message}
        {...form.register("email")}
      />
      <FieldGroup legend="Roles" error={errors.roleIds?.message}>
        {roles.map((role) => (
          <Checkbox
            key={role.id}
            value={role.id}
            label={
              role.status === "active" ? role.label : `${role.label} (inativa)`
            }
            hint={role.description}
            {...form.register("roleIds")}
          />
        ))}
      </FieldGroup>
      {user ? (
        <Checkbox
          label="Conta ativa"
          hint="Desmarcada, a pessoa não entra e as sessões são encerradas."
          {...form.register("active")}
        />
      ) : null}
    </ResourceForm>
  );
}
