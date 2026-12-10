"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { getApi } from "@/lib/api";
import { nextSessionCookies } from "@/lib/cookies";
import {
  type Deps,
  processChangePassword,
  processConfirmTwoFactor,
  processDisableTwoFactor,
  processForgotPassword,
  processLogin,
  processLoginTwoFactor,
  processLogout,
  processRegenerateRecoveryCodes,
  processRevokeSession,
  processSetPassword,
  processSetupTwoFactor,
} from "./process";
import type { FormState, Outcome } from "./state";

async function deps(): Promise<Deps> {
  return { api: await getApi(), cookies: await nextSessionCookies() };
}

/** Segue o resultado: redireciona ou devolve o estado ao formulário. */
function finish<T>(outcome: Outcome<T>, revalidate?: string): FormState<T> {
  if (outcome.kind === "redirect") redirect(outcome.to);
  if (revalidate && outcome.state.status === "success") {
    revalidatePath(revalidate, "layout");
  }
  return outcome.state;
}

export async function loginAction(_: FormState, formData: FormData) {
  return finish(await processLogin(formData, await deps()));
}

export async function loginTwoFactorAction(_: FormState, formData: FormData) {
  return finish(await processLoginTwoFactor(formData, await deps()));
}

export async function logoutAction() {
  const outcome = await processLogout(await deps());
  finish(outcome);
}

export async function forgotPasswordAction(_: FormState, formData: FormData) {
  return finish(await processForgotPassword(formData, await deps()));
}

export async function resetPasswordAction(_: FormState, formData: FormData) {
  return finish(await processSetPassword("reset", formData, await deps()));
}

export async function acceptInviteAction(_: FormState, formData: FormData) {
  return finish(await processSetPassword("invite", formData, await deps()));
}

export async function changePasswordAction(_: FormState, formData: FormData) {
  return finish(await processChangePassword(formData, await deps()), "/conta");
}

export async function setupTwoFactorAction() {
  return finish(await processSetupTwoFactor(await deps()));
}

export async function confirmTwoFactorAction(
  _: FormState<{ recoveryCodes: string[] }>,
  formData: FormData,
) {
  return finish(await processConfirmTwoFactor(formData, await deps()));
}

export async function disableTwoFactorAction(_: FormState, formData: FormData) {
  return finish(
    await processDisableTwoFactor(formData, await deps()),
    "/conta",
  );
}

export async function regenerateRecoveryCodesAction(
  _: FormState<{ recoveryCodes: string[] } | undefined>,
  formData: FormData,
) {
  return finish(await processRegenerateRecoveryCodes(formData, await deps()));
}

export async function revokeSessionAction(_: FormState, formData: FormData) {
  return finish(await processRevokeSession(formData, await deps()), "/conta");
}
