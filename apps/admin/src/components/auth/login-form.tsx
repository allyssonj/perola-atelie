"use client";

import Link from "next/link";
import { useActionState } from "react";
import { FormAlerts } from "@/components/auth/form-alerts";
import { SubmitButton } from "@/components/ui/submit-button";
import { TextField } from "@/components/ui/text-field";
import { loginAction } from "@/features/auth/actions";
import { idleState } from "@/features/auth/state";

export function LoginForm() {
  const [state, action] = useActionState(loginAction, idleState);
  const errors = state.status === "error" ? state.fieldErrors : {};
  const values = state.status === "error" ? state.values : {};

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
      <TextField
        name="password"
        label="Senha"
        type="password"
        autoComplete="current-password"
        required
        error={errors.password}
      />
      <SubmitButton pendingLabel="Entrando…">Entrar</SubmitButton>
      <Link
        href="/esqueci-a-senha"
        className="text-center text-small text-link"
      >
        Esqueci minha senha
      </Link>
    </form>
  );
}
