# @perola-atelie/api-client

Tipos e cliente TypeScript da API, **gerados** de
[`apps/api/api/openapi.yaml`](../../apps/api/api/openapi.yaml) com
`openapi-typescript` + `openapi-fetch`. `src/schema.d.ts` não se edita à mão:
rode `make gen` (ou `pnpm --filter @perola-atelie/api-client generate`) e faça
commit. O CI falha se estiver desatualizado.

```ts
import { createApiClient } from "@perola-atelie/api-client";

const api = createApiClient({
  baseUrl: process.env.API_URL!,
  internalToken: process.env.API_INTERNAL_TOKEN!,
  clientIp, // IP do visitante, para rate limit e auditoria
});

const { data, error } = await api.GET("/v1/status");
```

**Só use em código de servidor** (Server Components, Server Actions, Route
Handlers): o cliente carrega o `X-Internal-Token`, que nunca pode ir para o
navegador. Erros da API chegam em `error` no formato `problem+json`
(`isProblem(error)`).
