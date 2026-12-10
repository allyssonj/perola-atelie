"use client";

import { Button } from "@perola-atelie/ui/components/button";
import { useActionState } from "react";
import { FormAlerts } from "@/components/auth/form-alerts";
import { Alert } from "@/components/ui/alert";
import { SubmitButton } from "@/components/ui/submit-button";
import { TextField } from "@/components/ui/text-field";
import {
  confirmTwoFactorAction,
  setupTwoFactorAction,
} from "@/features/auth/actions";
import { idleState } from "@/features/auth/state";
import { RecoveryCodesPanel } from "./recovery-codes";

/**
 * Configuração do 2FA em três passos: gerar o QR Code, confirmar com um código
 * e guardar os códigos de recuperação.
 */
export function TwoFactorSetup() {
  const [setup, setupForm] = useActionState(
    async () => setupTwoFactorAction(),
    idleState,
  );
  const [confirm, confirmForm] = useActionState(
    confirmTwoFactorAction,
    idleState,
  );

  if (confirm.status === "success") {
    return (
      <div className="flex max-w-xl flex-col gap-5">
        <Alert tone="success">
          2FA ligado. Seu acesso agora tem duas etapas.
        </Alert>
        <RecoveryCodesPanel codes={confirm.data.recoveryCodes} />
        <div>
          {/* Navegação completa de propósito: o menu do painel (layout) foi montado
              com a sessão restrita e só se atualiza recarregando. */}
          <a
            href="/"
            className="inline-flex h-11 items-center justify-center rounded-full bg-primary px-5 font-semibold text-primary-foreground hover:bg-primary-deep focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            Ir para o painel
          </a>
        </div>
      </div>
    );
  }

  const errors = confirm.status === "error" ? confirm.fieldErrors : {};

  return (
    <div className="flex max-w-xl flex-col gap-5">
      <form action={setupForm} className="flex flex-col gap-3">
        <FormAlerts state={setup} />
        {setup.status === "success" ? null : (
          <div>
            <SubmitButton pendingLabel="Gerando…">
              Configurar autenticação em dois fatores
            </SubmitButton>
          </div>
        )}
      </form>

      {setup.status === "success" ? (
        <>
          <ol className="flex list-decimal flex-col gap-4 pl-5">
            <li>
              Abra um aplicativo autenticador (Google Authenticator, Microsoft
              Authenticator, 1Password, Aegis…) e leia o QR Code.
              {/* biome-ignore lint/performance/noImgElement: data URL gerada pela API; next/image não otimiza */}
              <img
                src={setup.data.qrCodeDataUrl}
                alt="QR Code para configurar o aplicativo autenticador"
                width={192}
                height={192}
                className="mt-3 rounded-lg border border-border bg-white p-2"
              />
              <p className="mt-2 text-small text-muted-foreground">
                Sem câmera? Digite este código no aplicativo:
              </p>
              <p
                data-testid="totp-secret"
                className="mt-1 w-fit rounded-md bg-secondary px-2 py-1 font-mono text-small tracking-wider select-all"
              >
                {setup.data.secret}
              </p>
            </li>
            <li>
              Digite abaixo o código de 6 dígitos que o aplicativo mostrar.
            </li>
          </ol>

          <form action={confirmForm} noValidate className="flex flex-col gap-4">
            <FormAlerts state={confirm} />
            <TextField
              name="code"
              label="Código do aplicativo"
              autoComplete="one-time-code"
              inputMode="numeric"
              maxLength={8}
              required
              error={errors.code}
            />
            <div className="flex flex-wrap items-center gap-3">
              <SubmitButton pendingLabel="Confirmando…">
                Confirmar e ativar
              </SubmitButton>
              <Button
                type="submit"
                variant="ghost"
                formAction={setupForm}
                formNoValidate
              >
                Gerar outro QR Code
              </Button>
            </div>
          </form>
        </>
      ) : null}
    </div>
  );
}
