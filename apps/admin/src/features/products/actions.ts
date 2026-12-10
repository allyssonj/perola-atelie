"use server";

import type { components } from "@perola-atelie/api-client";
import { parseMoney } from "@/lib/format";
import { type MutationResult, mutate, uuid } from "@/lib/mutation";
import type { ProductValues } from "./schema";

const cents = (text: string) => (text.trim() ? parseMoney(text) : null);

const body = (
  values: ProductValues,
): components["schemas"]["ProductInput"] => ({
  name: values.name,
  slug: values.slug,
  kind: values.kind,
  status: values.status,
  summary: values.summary,
  description: values.description,
  includes: values.includes.split("\n"),
  priceCents: cents(values.price),
  madeToOrder: values.madeToOrder,
  trackStock: values.trackStock,
  position: Number(values.position),
  // Campo em branco: o produto não tem aquele atributo. A API decide se o
  // texto é uma opção da lista ou um valor livre pelo tipo do atributo.
  attributeValues: Object.entries(values.values)
    .filter(([, value]) => value.trim())
    .map(([attributeId, value]) =>
      /^[0-9a-f]{8}-[0-9a-f-]{27}$/.test(value)
        ? { attributeId, optionId: value, value }
        : { attributeId, value },
    ),
  variants: values.variants.map((variant) => ({
    optionIds: variant.optionIds,
    sku: variant.sku,
    priceCents: cents(variant.price),
    minStock: Number(variant.minStock),
    status: variant.status,
  })),
});

/** A API chama o campo de `priceCents`; a tela, de `price`. */
function renameFields(result: MutationResult): MutationResult {
  if (result.ok) return result;
  return {
    ...result,
    fieldErrors: Object.fromEntries(
      Object.entries(result.fieldErrors).map(([field, message]) => [
        field.replace("priceCents", "price"),
        message,
      ]),
    ),
  };
}

export async function createProductAction(values: ProductValues) {
  return renameFields(
    await mutate((api) =>
      api.POST("/v1/admin/products", { body: body(values) }),
    ),
  );
}

export async function updateProductAction(id: string, values: ProductValues) {
  const path = { id: uuid(id) };
  return renameFields(
    await mutate((api) =>
      api.PUT("/v1/admin/products/{id}", {
        params: { path },
        body: body(values),
      }),
    ),
  );
}

export async function deleteProductAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.DELETE("/v1/admin/products/{id}", { params: { path } }),
  );
}

export async function publishProductAction(id: string, published: boolean) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.PUT("/v1/admin/products/{id}/publication", {
      params: { path },
      body: { published },
    }),
  );
}

export async function uploadImageAction(id: string, form: FormData) {
  const path = { id: uuid(id) };
  const file = form.get("file");
  const alt = String(form.get("alt") ?? "");
  const upload = new FormData();
  upload.set("alt", alt);
  if (file instanceof File) upload.set("file", file);
  return mutate((api) =>
    api.POST("/v1/admin/products/{id}/images", {
      params: { path },
      body: { alt, file: "" },
      // O corpo de verdade é o multipart; o de cima só satisfaz o tipo.
      bodySerializer: () => upload,
    }),
  );
}

export async function arrangeImagesAction(
  id: string,
  images: { id: string; alt: string }[],
) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.PUT("/v1/admin/products/{id}/images", {
      params: { path },
      body: { images },
    }),
  );
}

export async function deleteImageAction(id: string, imageId: string) {
  const path = { id: uuid(id), imageId: uuid(imageId) };
  return mutate((api) =>
    api.DELETE("/v1/admin/products/{id}/images/{imageId}", {
      params: { path },
    }),
  );
}
