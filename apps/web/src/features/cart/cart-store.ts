import {
  addLine,
  CART_STORAGE_KEY,
  type CartLine,
  parseStoredCart,
  removeLine,
  setLineQuantity,
} from "./cart";

/**
 * Carrinho guardado no navegador (localStorage), exposto no formato que o
 * `useSyncExternalStore` espera. Não há servidor envolvido: o pedido é fechado
 * pelo WhatsApp.
 */
const EMPTY: CartLine[] = [];

let lines: CartLine[] = EMPTY;
let loaded = false;
const listeners = new Set<() => void>();

function load(): void {
  if (loaded || typeof window === "undefined") return;
  loaded = true;

  try {
    const stored = parseStoredCart(
      window.localStorage.getItem(CART_STORAGE_KEY),
    );
    lines = stored.length > 0 ? stored : EMPTY;
  } catch {
    lines = EMPTY;
  }
}

function commit(next: CartLine[]): void {
  lines = next.length > 0 ? next : EMPTY;

  try {
    window.localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(lines));
  } catch {
    // Navegação privada ou armazenamento cheio: o carrinho segue só na memória.
  }

  for (const listener of listeners) listener();
}

function handleStorage(event: StorageEvent): void {
  if (event.key !== CART_STORAGE_KEY) return;

  const stored = parseStoredCart(event.newValue);
  // O evento já traz o estado mais novo: não precisa (nem pode) reler depois.
  loaded = true;
  lines = stored.length > 0 ? stored : EMPTY;
  for (const listener of listeners) listener();
}

export const cartStore = {
  subscribe(listener: () => void): () => void {
    listeners.add(listener);
    if (listeners.size === 1) window.addEventListener("storage", handleStorage);

    return () => {
      listeners.delete(listener);
      if (listeners.size === 0) {
        window.removeEventListener("storage", handleStorage);
      }
    };
  },
  getSnapshot(): CartLine[] {
    load();
    return lines;
  },
  getServerSnapshot(): CartLine[] {
    return EMPTY;
  },
  add(slug: string, quantity = 1): void {
    load();
    commit(addLine(lines, slug, quantity));
  },
  setQuantity(slug: string, quantity: number): void {
    load();
    commit(setLineQuantity(lines, slug, quantity));
  },
  remove(slug: string): void {
    load();
    commit(removeLine(lines, slug));
  },
  clear(): void {
    load();
    commit([]);
  },
  /** Só para testes: volta ao estado de antes de ler o navegador. */
  resetForTests(): void {
    lines = EMPTY;
    loaded = false;
  },
};
