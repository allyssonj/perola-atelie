"use client";

import { useActionState } from "react";
import { FormAlerts } from "@/components/auth/form-alerts";
import { SubmitButton } from "@/components/ui/submit-button";
import { TextField } from "@/components/ui/text-field";
import { loginTwoFactorAction } from "@/features/auth/actions";
import { idleState } from "@/features/auth/state";

export function TwoFactorLoginForm() {
  const [state, action] = useActionState(loginTwoFactorAction, idleState);
  const errors = state.status === "error" ? state.fieldErrors : {};

  return (
    <form action={action} noValidate className="flex flex-col gap-5">
      <FormAlerts state={state} />
      <TextField
        name="code"
        label="Código"
        autoComplete="one-time-code"
        inputMode="text"
        autoCapitalize="off"
        spellCheck={false}
        autoFocus
        required
        hint="Os 6 dígitos do aplicativo autenticador, ou um código de recuperação."
        error={errors.code}
      />
      <SubmitButton pendingLabel="Verificando…">
        Verificar e entrar
      </SubmitButton>
    </form>
  );
}
