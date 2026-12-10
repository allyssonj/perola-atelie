"use client";

import { useActionState, useId } from "react";
import { FormAlerts } from "@/components/auth/form-alerts";
import { PasswordRules } from "@/components/ui/password-rules";
import { SubmitButton } from "@/components/ui/submit-button";
import { TextField } from "@/components/ui/text-field";
import { changePasswordAction } from "@/features/auth/actions";
import { idleState } from "@/features/auth/state";

export function ChangePasswordForm() {
  const [state, action] = useActionState(changePasswordAction, idleState);
  const rulesId = useId();
  const errors = state.status === "error" ? state.fieldErrors : {};

  return (
    <form action={action} noValidate className="flex max-w-md flex-col gap-4">
      <FormAlerts state={state} />
      <TextField
        name="currentPassword"
        label="Senha atual"
        type="password"
        autoComplete="current-password"
        required
        error={errors.currentPassword}
      />
      <PasswordRules id={rulesId} />
      <TextField
        name="newPassword"
        label="Nova senha"
        type="password"
        autoComplete="new-password"
        required
        aria-describedby={rulesId}
        error={errors.newPassword}
      />
      <TextField
        name="confirmPassword"
        label="Repita a nova senha"
        type="password"
        autoComplete="new-password"
        required
        error={errors.confirmPassword}
      />
      <div>
        <SubmitButton pendingLabel="Salvando…">Trocar senha</SubmitButton>
      </div>
    </form>
  );
}
