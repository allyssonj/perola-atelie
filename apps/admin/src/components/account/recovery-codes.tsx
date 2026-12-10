"use client";

import { CheckIcon, CopyIcon } from "lucide-react";
import { useState } from "react";
import { Alert } from "@/components/ui/alert";

/** Os códigos de recuperação, mostrados uma única vez. */
export function RecoveryCodesPanel({ codes }: { codes: string[] }) {
  const [copied, setCopied] = useState(false);

  async function copy() {
    try {
      await navigator.clipboard.writeText(codes.join("\n"));
      setCopied(true);
    } catch {
      setCopied(false);
    }
  }

  return (
    <section aria-labelledby="recovery-title" className="flex flex-col gap-3">
      <h2 id="recovery-title" className="text-xl">
        Códigos de recuperação
      </h2>
      <Alert tone="info">
        <strong>Guarde agora.</strong> Estes códigos não serão mostrados de
        novo. Cada um vale uma vez e substitui o aplicativo se você perder o
        celular.
      </Alert>
      <ul
        aria-label="Códigos de recuperação"
        className="grid grid-cols-2 gap-2 rounded-xl border border-border bg-card p-4 font-mono text-small sm:grid-cols-3"
      >
        {codes.map((code) => (
          <li key={code}>{code}</li>
        ))}
      </ul>
      <div>
        <button
          type="button"
          onClick={copy}
          className="inline-flex h-9 items-center gap-2 rounded-lg border border-border px-3 text-small font-medium outline-none hover:bg-secondary focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          {copied ? (
            <CheckIcon aria-hidden="true" className="size-4" />
          ) : (
            <CopyIcon aria-hidden="true" className="size-4" />
          )}
          {copied ? "Copiados" : "Copiar códigos"}
        </button>
      </div>
    </section>
  );
}
