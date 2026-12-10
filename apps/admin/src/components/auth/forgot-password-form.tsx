"use client";

import { useActionState } from "react";
import { FormAlerts } from "@/components/auth/form-alerts";
import { SubmitButton } from "@/components/ui/submit-button";
import { TextField } from "@/components/ui/text-field";
import { forgotPasswordAction } from "@/features/auth/actions";
import { idleState } from "@/features/auth/state";

export function ForgotPasswordForm() {
  const [state, action] = useActionState(forgotPasswordAction, idleState);
  const errors = state.status === "error" ? state.fieldErrors : {};
  const values = state.status === "error" ? state.values : {};

  if (state.status === "success") {
    return <FormAlerts state={state} />;
  }

  return (
    <form action={action} noValidate className="flex flex-col gap-5">
      <FormAlerts state={state} />
      <TextField
        name="email"
        label="E-mail"
        type="email"
        autoComplete="username"
        autoFocus
        required
        defaultValue={values.email}
        error={errors.email}
      />
      <SubmitButton pendingLabel="Enviando…">Enviar link</SubmitButton>
    </form>
  );
}
