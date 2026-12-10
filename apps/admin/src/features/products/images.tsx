"use client";

import type { components } from "@perola-atelie/api-client";
import { Button } from "@perola-atelie/ui/components/button";
import { ArrowDownIcon, ArrowUpIcon } from "lucide-react";
import { useRouter } from "next/navigation";
import { type FormEvent, useRef, useState, useTransition } from "react";
import { toast } from "sonner";
import { ConfirmButton } from "@/components/resource/confirm-button";
import { FieldGroup } from "@/components/resource/fields";
import { Alert } from "@/components/ui/alert";
import { TextField } from "@/components/ui/text-field";
import type { MutationResult } from "@/lib/mutation";
import {
  arrangeImagesAction,
  deleteImageAction,
  uploadImageAction,
} from "./actions";

const MAX_BYTES = 10 * 1024 * 1024;
const MAX_IMAGES = 10;

type Image = components["schemas"]["ProductImage"];

/** Envio, ordem, texto alternativo e exclusão das fotos. */
export function ProductImages({
  productId,
  images,
}: {
  productId: string;
  images: Image[];
}) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [error, setError] = useState<string>();
  const [draft, setDraft] = useState(images);
  const upload = useRef<HTMLFormElement>(null);

  // A lista do servidor mudou (envio, exclusão): descarta o rascunho.
  const [source, setSource] = useState(images);
  if (source !== images) {
    setSource(images);
    setDraft(images);
  }
  const changed = draft.some(
    (image, i) => image.id !== images[i]?.id || image.alt !== images[i]?.alt,
  );

  function run(action: () => Promise<MutationResult>, success: string) {
    setError(undefined);
    startTransition(async () => {
      const result = await action();
      if (!result.ok) {
        setError(Object.values(result.fieldErrors)[0] ?? result.message);
        return;
      }
      toast.success(success);
      upload.current?.reset();
      router.refresh();
    });
  }

  function send(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const file = data.get("file");
    if (!(file instanceof File) || file.size === 0) {
      setError("Escolha uma foto.");
      return;
    }
    if (file.size > MAX_BYTES) {
      setError("A foto passa de 10 MB.");
      return;
    }
    run(() => uploadImageAction(productId, data), "Foto enviada.");
  }

  const move = (from: number, to: number) => {
    const next = [...draft];
    const [item] = next.splice(from, 1);
    if (item) next.splice(to, 0, item);
    setDraft(next);
  };

  return (
    <FieldGroup legend="Fotos">
      {error ? <Alert tone="error">{error}</Alert> : null}
      {draft.length === 0 ? (
        <p className="text-small text-muted-foreground">
          Sem fotos, o site mostra a ilustração padrão.
        </p>
      ) : (
        <ul className="flex flex-col gap-3">
          {draft.map((image, index) => {
            const position = index + 1;
            return (
              <li key={image.id} className="flex flex-wrap items-end gap-3">
                {/* biome-ignore lint/performance/noImgElement: prévia no painel, sem otimizador */}
                <img
                  src={image.url}
                  alt={image.alt}
                  className="size-20 rounded-lg border border-border object-cover"
                />
                <div className="min-w-56 flex-1">
                  <TextField
                    name={`alt-${image.id}`}
                    label={
                      index === 0
                        ? "Texto alternativo (capa)"
                        : `Texto alternativo da foto ${position}`
                    }
                    value={image.alt}
                    onChange={(event) =>
                      setDraft(
                        draft.map((item) =>
                          item.id === image.id
                            ? { ...item, alt: event.target.value }
                            : item,
                        ),
                      )
                    }
                  />
                </div>
                <div className="flex gap-1">
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Subir foto ${position}`}
                    disabled={index === 0}
                    onClick={() => move(index, index - 1)}
                  >
                    <ArrowUpIcon aria-hidden="true" />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Descer foto ${position}`}
                    disabled={index === draft.length - 1}
                    onClick={() => move(index, index + 1)}
                  >
                    <ArrowDownIcon aria-hidden="true" />
                  </Button>
                  <ConfirmButton
                    label="Excluir"
                    ariaLabel={`Excluir foto ${position}`}
                    confirmation={{
                      title: "Excluir foto?",
                      description: "A foto sai do produto e do site.",
                      confirmLabel: "Excluir",
                      successMessage: "Foto excluída.",
                      run: () => deleteImageAction(productId, image.id),
                    }}
                  />
                </div>
              </li>
            );
          })}
        </ul>
      )}
      {changed ? (
        <Button
          type="button"
          size="sm"
          className="self-start"
          disabled={pending}
          onClick={() =>
            run(
              () =>
                arrangeImagesAction(
                  productId,
                  draft.map(({ id, alt }) => ({ id, alt })),
                ),
              "Fotos atualizadas.",
            )
          }
        >
          Salvar ordem e textos
        </Button>
      ) : null}

      {images.length < MAX_IMAGES ? (
        <form
          ref={upload}
          onSubmit={send}
          noValidate
          className="flex flex-wrap items-end gap-3 border-t border-border pt-3"
        >
          <TextField
            name="file"
            type="file"
            label="Nova foto"
            accept="image/jpeg,image/png,image/webp"
            hint="JPEG, PNG ou WebP, até 10 MB."
          />
          <div className="min-w-56 flex-1">
            <TextField
              name="alt"
              label="Texto alternativo da nova foto"
              hint="Descreva a foto para quem não a vê."
              maxLength={200}
            />
          </div>
          <Button type="submit" variant="outline" disabled={pending}>
            {pending ? "Enviando…" : "Enviar foto"}
          </Button>
        </form>
      ) : (
        <p className="text-small text-muted-foreground">
          Limite de {MAX_IMAGES} fotos atingido.
        </p>
      )}
    </FieldGroup>
  );
}
