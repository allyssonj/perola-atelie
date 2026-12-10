"use client";

import { useActionState } from "react";
import { FormAlerts } from "@/components/auth/form-alerts";
import { SubmitButton } from "@/components/ui/submit-button";
import { TextField } from "@/components/ui/text-field";
import {
  disableTwoFactorAction,
  regenerateRecoveryCodesAction,
} from "@/features/auth/actions";
import { idleState } from "@/features/auth/state";
import { RecoveryCodesPanel } from "./recovery-codes";

function ReauthFields({ errors }: { errors: Record<string, string> }) {
  return (
    <>
      <TextField
        name="password"
        label="Senha"
        type="password"
        autoComplete="current-password"
        required
        error={errors.password}
      />
      <TextField
        name="code"
        label="Código do aplicativo"
        autoComplete="one-time-code"
        inputMode="numeric"
        maxLength={8}
        required
        error={errors.code}
      />
    </>
  );
}

/** 2FA já ligado: novos códigos de recuperação e (se permitido) desligar. */
export function TwoFactorManage({ required }: { required: boolean }) {
  const [regen, regenAction] = useActionState(
    regenerateRecoveryCodesAction,
    idleState,
  );
  const [disable, disableAction] = useActionState(
    disableTwoFactorAction,
    idleState,
  );

  const regenErrors = regen.status === "error" ? regen.fieldErrors : {};
  const disableErrors = disable.status === "error" ? disable.fieldErrors : {};

  return (
    <div className="flex max-w-md flex-col gap-8">
      <section aria-labelledby="regen-title" className="flex flex-col gap-3">
        <h2 id="regen-title" className="text-xl">
          Novos códigos de recuperação
        </h2>
        <p className="text-small text-muted-foreground">
          Os códigos antigos deixam de valer. Confirme com a sua senha e um
          código do aplicativo.
        </p>
        {regen.status === "success" && regen.data ? (
          <RecoveryCodesPanel codes={regen.data.recoveryCodes} />
        ) : (
          <form action={regenAction} noValidate className="flex flex-col gap-4">
            <FormAlerts state={regen} />
            <ReauthFields errors={regenErrors} />
            <div>
              <SubmitButton pendingLabel="Gerando…">
                Gerar novos códigos
              </SubmitButton>
            </div>
          </form>
        )}
      </section>

      <section aria-labelledby="disable-title" className="flex flex-col gap-3">
        <h2 id="disable-title" className="text-xl">
          Desligar o 2FA
        </h2>
        {required ? (
          <p className="text-small text-muted-foreground">
            O 2FA é obrigatório para o seu acesso e não pode ser desligado.
          </p>
        ) : (
          <>
            <p className="text-small text-muted-foreground">
              Sua conta passa a depender só da senha. Confirme com a senha e um
              código do aplicativo.
            </p>
            <form
              action={disableAction}
              noValidate
              className="flex flex-col gap-4"
            >
              <FormAlerts state={disable} />
              <ReauthFields errors={disableErrors} />
              <div>
                <SubmitButton variant="outline" pendingLabel="Desligando…">
                  Desligar 2FA
                </SubmitButton>
              </div>
            </form>
          </>
        )}
      </section>
    </div>
  );
}
