"use client";

import Link from "next/link";
import { useActionState, useId } from "react";
import { FormAlerts } from "@/components/auth/form-alerts";
import { PasswordRules } from "@/components/ui/password-rules";
import { SubmitButton } from "@/components/ui/submit-button";
import { TextField } from "@/components/ui/text-field";
import {
  acceptInviteAction,
  resetPasswordAction,
} from "@/features/auth/actions";
import { idleState } from "@/features/auth/state";

const actions = {
  reset: resetPasswordAction,
  invite: acceptInviteAction,
} as const;

/** Define a senha: redefinição (`reset`) ou aceite do convite (`invite`). */
export function SetPasswordForm({
  kind,
  token,
}: {
  kind: keyof typeof actions;
  token: string;
}) {
  const [state, action] = useActionState(actions[kind], idleState);
  const rulesId = useId();
  const errors = state.status === "error" ? state.fieldErrors : {};

  if (state.status === "success") {
    return (
      <div className="flex flex-col gap-5">
        <FormAlerts state={state} />
        <Link
          href="/entrar"
          className="inline-flex h-11 items-center justify-center rounded-full bg-primary px-5 font-semibold text-primary-foreground hover:bg-primary-deep focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          Ir para a entrada
        </Link>
      </div>
    );
  }

  return (
    <form action={action} noValidate className="flex flex-col gap-5">
      <FormAlerts state={state} />
      <input type="hidden" name="token" value={token} />
      <PasswordRules id={rulesId} />
      <TextField
        name="password"
        label="Nova senha"
        type="password"
        autoComplete="new-password"
        required
        aria-describedby={rulesId}
        error={errors.password}
      />
      <TextField
        name="confirmPassword"
        label="Repita a nova senha"
        type="password"
        autoComplete="new-password"
        required
        error={errors.confirmPassword}
      />
      <SubmitButton pendingLabel="Salvando…">
        {kind === "invite" ? "Definir senha" : "Redefinir senha"}
      </SubmitButton>
    </form>
  );
}
