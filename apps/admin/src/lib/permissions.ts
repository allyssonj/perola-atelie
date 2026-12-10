import type { Session } from "./session";
import { requireSession } from "./session";

/** O super admin recebe o catálogo inteiro da API: não há caso especial aqui. */
export function can(session: Session, permission: string): boolean {
  return session.permissions.includes(permission);
}

/**
 * Confere a permission da página no servidor. Quem não tem recebe a tela
 * "Sem permissão" (a API recusa de novo, com 403).
 */
export async function requirePermission(permission: string) {
  const session = await requireSession();
  return { session, allowed: can(session, permission) };
}
