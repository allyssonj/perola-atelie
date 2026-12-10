import { Alert } from "@/components/ui/alert";
import type { FormState } from "@/features/auth/state";

/** Mostra o aviso geral de erro ou de sucesso de um formulário. */
export function FormAlerts<T>({ state }: { state: FormState<T> }) {
  if (state.status === "error" && state.message) {
    return <Alert tone="error">{state.message}</Alert>;
  }
  if (state.status === "success" && state.message) {
    return <Alert tone="success">{state.message}</Alert>;
  }
  return null;
}
