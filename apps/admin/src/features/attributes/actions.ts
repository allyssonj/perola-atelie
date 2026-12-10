"use server";

import { mutate, uuid } from "@/lib/mutation";
import type { AttributeValues } from "./schema";

const body = (values: AttributeValues) => {
  const isSelect = values.inputType === "select";
  return {
    name: values.name,
    slug: values.slug,
    inputType: values.inputType,
    isVariant: isSelect && values.isVariant,
    status: values.status,
    position: Number(values.position),
    options: isSelect
      ? values.options.map((option) => ({
          ...(option.optionId ? { id: option.optionId } : {}),
          label: option.label,
          colorHex: option.colorHex || null,
          status: option.status,
        }))
      : [],
  };
};

export async function createAttributeAction(values: AttributeValues) {
  return mutate((api) =>
    api.POST("/v1/admin/attributes", { body: body(values) }),
  );
}

export async function updateAttributeAction(
  id: string,
  values: AttributeValues,
) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.PUT("/v1/admin/attributes/{id}", {
      params: { path },
      body: body(values),
    }),
  );
}

export async function deleteAttributeAction(id: string) {
  const path = { id: uuid(id) };
  return mutate((api) =>
    api.DELETE("/v1/admin/attributes/{id}", { params: { path } }),
  );
}
