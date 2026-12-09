import { beforeEach, describe, expect, it, vi } from "vitest";
import { CART_STORAGE_KEY } from "./cart";
import { cartStore } from "./cart-store";

describe("cartStore", () => {
  beforeEach(() => {
    window.localStorage.clear();
    cartStore.resetForTests();
  });

  it("começa vazio no servidor e no navegador", () => {
    expect(cartStore.getServerSnapshot()).toEqual([]);
    expect(cartStore.getSnapshot()).toEqual([]);
  });

  it("lê o que estava salvo no navegador", () => {
    window.localStorage.setItem(
      CART_STORAGE_KEY,
      '[{"slug":"kit","quantity":3}]',
    );

    expect(cartStore.getSnapshot()).toEqual([{ slug: "kit", quantity: 3 }]);
  });

  it("ignora lixo salvo no navegador", () => {
    window.localStorage.setItem(CART_STORAGE_KEY, "não é json");

    expect(cartStore.getSnapshot()).toEqual([]);
  });

  it("salva no navegador e avisa quem está inscrito", () => {
    const listener = vi.fn();
    const unsubscribe = cartStore.subscribe(listener);

    cartStore.add("kit");
    cartStore.add("kit");
    cartStore.setQuantity("kit", 5);

    expect(listener).toHaveBeenCalledTimes(3);
    expect(cartStore.getSnapshot()).toEqual([{ slug: "kit", quantity: 5 }]);
    expect(window.localStorage.getItem(CART_STORAGE_KEY)).toBe(
      '[{"slug":"kit","quantity":5}]',
    );

    unsubscribe();
    cartStore.remove("kit");
    expect(listener).toHaveBeenCalledTimes(3);
    expect(cartStore.getSnapshot()).toEqual([]);
  });

  it("mantém a mesma referência enquanto nada muda (exigência do useSyncExternalStore)", () => {
    cartStore.add("kit");

    expect(cartStore.getSnapshot()).toBe(cartStore.getSnapshot());
  });

  it("continua funcionando se o navegador bloquear o armazenamento", () => {
    const setItem = vi
      .spyOn(Storage.prototype, "setItem")
      .mockImplementation(() => {
        throw new Error("QuotaExceededError");
      });

    expect(() => cartStore.add("kit")).not.toThrow();
    expect(cartStore.getSnapshot()).toEqual([{ slug: "kit", quantity: 1 }]);

    setItem.mockRestore();
  });

  it("acompanha mudanças feitas em outra aba", () => {
    const listener = vi.fn();
    const unsubscribe = cartStore.subscribe(listener);

    window.dispatchEvent(
      new StorageEvent("storage", {
        key: CART_STORAGE_KEY,
        newValue: '[{"slug":"avulso","quantity":2}]',
      }),
    );

    expect(cartStore.getSnapshot()).toEqual([{ slug: "avulso", quantity: 2 }]);
    expect(listener).toHaveBeenCalledOnce();
    unsubscribe();
  });

  it("esvazia o carrinho", () => {
    cartStore.add("kit");
    cartStore.clear();

    expect(cartStore.getSnapshot()).toEqual([]);
  });
});
