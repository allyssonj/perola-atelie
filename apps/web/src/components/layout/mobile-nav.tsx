"use client";

import { Button } from "@perola-atelie/ui/components/button";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@perola-atelie/ui/components/sheet";
import { MenuIcon } from "lucide-react";
import { useState } from "react";
import { Bow } from "@/components/shared/ornaments";
import { WhatsAppLink } from "@/components/shared/whatsapp-link";
import { navigation } from "@/content/navigation";
import { useSheetHashLink } from "@/lib/use-sheet-hash-link";

/** Menu do celular: abre em painel lateral e fecha ao escolher um link. */
export function MobileNav() {
  const [open, setOpen] = useState(false);
  const { onLinkClick, onCloseAutoFocus } = useSheetHashLink(() =>
    setOpen(false),
  );

  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger asChild>
        <Button
          variant="ghost"
          size="icon"
          className="lg:hidden"
          aria-label="Abrir menu"
        >
          <MenuIcon aria-hidden="true" className="size-6" />
        </Button>
      </SheetTrigger>
      <SheetContent
        className="w-full sm:max-w-sm"
        onCloseAutoFocus={onCloseAutoFocus}
      >
        <SheetHeader className="p-5 pr-14">
          <SheetTitle className="flex items-center gap-2 text-2xl">
            <Bow className="w-9 text-primary" />
            Menu
          </SheetTitle>
          <SheetDescription className="sr-only">
            Navegue pelas seções da página.
          </SheetDescription>
        </SheetHeader>
        <nav aria-label="Seções da página" className="px-5">
          <ul className="flex flex-col">
            {navigation.map((item) => (
              <li key={item.href} className="border-b border-border">
                <a
                  href={item.href}
                  onClick={onLinkClick}
                  className="flex min-h-14 items-center rounded-lg font-heading text-2xl outline-none hover:text-primary-deep focus-visible:ring-3 focus-visible:ring-ring/50"
                >
                  {item.label}
                </a>
              </li>
            ))}
          </ul>
        </nav>
        <SheetFooter className="p-5">
          <WhatsAppLink>Pedir pelo WhatsApp</WhatsAppLink>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
