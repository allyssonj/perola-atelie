"use client";

import { Button } from "@perola-atelie/ui/components/button";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@perola-atelie/ui/components/sheet";
import { MinusIcon, PlusIcon, Trash2Icon } from "lucide-react";
import { WhatsAppIcon } from "@/components/shared/brand-icons";
import { Bow } from "@/components/shared/ornaments";
import { SousplatArt } from "@/components/shared/sousplat-art";
import { whatsappLink } from "@/config/site";
import { formatBRL } from "@/lib/format";
import { useSheetHashLink } from "@/lib/use-sheet-hash-link";
import { buildCartWhatsAppMessage, MAX_QUANTITY } from "./cart";
import { useCart } from "./cart-provider";

export function CartSheet() {
  const { cart, isOpen, setOpen, setQuantity, remove } = useCart();
  const isEmpty = cart.items.length === 0;
  const { onLinkClick, onCloseAutoFocus } = useSheetHashLink(() =>
    setOpen(false),
  );

  return (
    <Sheet open={isOpen} onOpenChange={setOpen}>
      <SheetContent
        className="w-full gap-0 sm:max-w-md"
        onCloseAutoFocus={onCloseAutoFocus}
      >
        <SheetHeader className="border-b border-border p-5 pr-14">
          <SheetTitle className="flex items-center gap-2 text-2xl">
            <Bow className="w-9 text-primary" />
            Seu carrinho
          </SheetTitle>
          <SheetDescription>
            O pedido é fechado pelo WhatsApp: lá confirmamos cores, frete e
            prazo antes de você pagar.
          </SheetDescription>
        </SheetHeader>

        {isEmpty ? (
          <div className="flex flex-1 flex-col items-center justify-center gap-4 p-8 text-center">
            <SousplatArt className="w-32 opacity-80" />
            <p className="font-heading text-2xl">Ainda está vazio</p>
            <p className="max-w-xs text-muted-foreground">
              Escolha o kit ou o sousplat avulso e ele aparece aqui.
            </p>
            <Button asChild variant="outline">
              {/* biome-ignore lint/a11y/useValidAnchor: é navegação de verdade; o onClick só espera o painel fechar antes de rolar. */}
              <a href="/#produtos" onClick={onLinkClick}>
                Ver os produtos
              </a>
            </Button>
          </div>
        ) : (
          <>
            <ul className="flex-1 divide-y divide-border overflow-y-auto px-5">
              {cart.items.map(({ product, quantity, lineTotalCents }) => (
                <li key={product.slug} className="flex gap-4 py-5">
                  <SousplatArt
                    className="w-18 self-start"
                    tone={product.kind === "kit" ? "rosa" : "perola"}
                    withCup={product.kind === "kit"}
                  />
                  <div className="flex min-w-0 flex-1 flex-col gap-3">
                    <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
                      <p className="font-heading text-lg leading-tight">
                        {product.name}
                      </p>
                      <p className="shrink-0 text-small font-semibold">
                        {lineTotalCents === null
                          ? "Sob consulta"
                          : formatBRL(lineTotalCents)}
                      </p>
                    </div>
                    <div className="flex items-center justify-between gap-3">
                      <div className="flex items-center rounded-full border-2 border-border bg-card">
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon-sm"
                          aria-label={`Diminuir quantidade de ${product.name}`}
                          onClick={() =>
                            setQuantity(product.slug, quantity - 1)
                          }
                        >
                          <MinusIcon aria-hidden="true" className="size-4" />
                        </Button>
                        <span
                          className="min-w-8 text-center font-semibold tabular-nums"
                          aria-live="polite"
                        >
                          <span className="sr-only">Quantidade: </span>
                          {quantity}
                        </span>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon-sm"
                          aria-label={`Aumentar quantidade de ${product.name}`}
                          disabled={quantity >= MAX_QUANTITY}
                          onClick={() =>
                            setQuantity(product.slug, quantity + 1)
                          }
                        >
                          <PlusIcon aria-hidden="true" className="size-4" />
                        </Button>
                      </div>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon-sm"
                        className="text-muted-foreground"
                        aria-label={`Remover ${product.name} do carrinho`}
                        onClick={() => remove(product.slug)}
                      >
                        <Trash2Icon aria-hidden="true" className="size-4" />
                      </Button>
                    </div>
                  </div>
                </li>
              ))}
            </ul>

            <SheetFooter className="gap-4 border-t border-border bg-secondary p-5">
              <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <span className="font-semibold">Total dos produtos</span>
                <span className="whitespace-nowrap font-heading text-2xl">
                  {cart.totalCents === null
                    ? "A confirmar"
                    : formatBRL(cart.totalCents)}
                </span>
              </div>
              <p className="text-small text-muted-foreground">
                {cart.totalCents === null
                  ? "Os valores são informados no WhatsApp, junto com o frete."
                  : "O frete é calculado pelo seu CEP e informado no WhatsApp."}
              </p>
              <Button asChild variant="whatsapp" size="lg">
                <a
                  href={whatsappLink(buildCartWhatsAppMessage(cart))}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  <WhatsAppIcon />
                  Finalizar pelo WhatsApp
                </a>
              </Button>
            </SheetFooter>
          </>
        )}
      </SheetContent>
    </Sheet>
  );
}
