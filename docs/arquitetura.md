# Arquitetura

Monorepo pnpm (`pnpm-workspace.yaml`) com a landing, a API em Go e pacotes
compartilhados. O painel administrativo (`apps/admin`) vem nas próximas fases.

```
perola-atelie/
├── apps/
│   ├── web/        Next.js — landing page (este é o que está no ar)
│   └── api/        Go — API (Fases 0–1: servidor, banco, cache, contrato OpenAPI, contato)
├── packages/
│   ├── ui/         Tokens da marca (CSS) e componentes shadcn compartilhados
│   └── api-client/ Tipos e cliente TypeScript gerados do OpenAPI
├── docs/           Decisões e contratos
├── compose.yaml    PostgreSQL, Valkey e Mailpit para desenvolvimento
├── Makefile        up, dev, migrate, gen, lint, test, check
└── DESIGN.md       Sistema de design (cores, tipografia, componentes)
```

## Frontend — `apps/web`

| Item        | Escolha                                                  |
| ----------- | -------------------------------------------------------- |
| Framework   | Next.js 16 (App Router, Cache Components, Turbopack)     |
| Linguagem   | TypeScript estrito                                       |
| Estilo      | Tailwind CSS 4 + tokens em `packages/ui` (`tokens.css`)  |
| Componentes | shadcn/ui (Radix) em `packages/ui`                       |
| Lint/format | Biome                                                    |
| Validação   | Zod (mesmo schema no cliente e na Server Action)         |
| Testes      | Vitest + Testing Library (unidade), Playwright + axe (E2E e acessibilidade) |

A página é pré-renderizada. Os produtos são lidos por `getProducts()` com
`"use cache"` (revalidação de hora em hora, tag `products`), então a API não é
consultada a cada visita.

## Backend — `apps/api`

| Item           | Escolha                                   | Imagem Docker             |
| -------------- | ----------------------------------------- | ------------------------- |
| Linguagem      | Go                                        | —                         |
| Banco de dados | PostgreSQL 19                             | `postgres:19-alpine`      |
| Cache e limites | Valkey 9 (compatível com o protocolo Redis) | `valkey/valkey:9-alpine` |

O plano detalhado (stack, modelo de dados, autenticação, permissões e fases)
está em [`plano-backend-admin.md`](./plano-backend-admin.md). As Fases 0 e 1 estão
prontas: servidor HTTP, `healthz`/`readyz`, `problem+json`, PostgreSQL com
`goose` e `sqlc`, Valkey, `X-Internal-Token`, o pipeline OpenAPI → Go/TypeScript e o formulário de contato
(validação, limite de envios, fila River e e-mail de aviso).

Responsabilidades previstas:

- **Área administrativa**: cadastro de produtos (nome, descrição, fotos, preço,
  disponibilidade) e leitura das mensagens de contato.
- **API pública** consumida pelo `apps/web`: lista de produtos e recebimento do
  formulário de contato. O contrato já usado pelo front está em
  [`api-contrato.md`](./api-contrato.md).
- **Valkey**: rate limit do formulário de contato por IP, sessão do admin e
  cache de leitura do catálogo.
- **PostgreSQL**: produtos, mensagens de contato (com registro do consentimento
  LGPD: data, origem e texto aceito) e usuários do admin.

Os serviços de infraestrutura para desenvolvimento local (PostgreSQL, Valkey e
Mailpit) estão em [`compose.yaml`](../compose.yaml), na raiz: `make up`.

## Como o front conversa com o backend

```
navegador ──► Next.js (apps/web)   ──► API Go (apps/api) ──► PostgreSQL / Valkey
                 │
                 └─ sem API_URL: catálogo local + formulário cai para o WhatsApp

navegador ──► Next.js (apps/admin) ──► API Go (apps/api)
                 └─ cookie de sessão HttpOnly (__Host-pa_session); o token vai
                    à API em Authorization: Bearer + X-Internal-Token
```

- O navegador **nunca** chama a API Go diretamente: produtos são buscados no
  servidor do Next e o formulário passa por uma Server Action. Isso evita CORS,
  mantém a URL da API privada e deixa a validação duplicada (front + API).
- Enquanto `API_URL` não estiver definida, o site funciona sozinho: mostra o
  catálogo de `src/features/products/catalog.ts` (sem preço) e, ao enviar o
  formulário, oferece o WhatsApp com a mensagem já escrita — nenhum contato se
  perde antes do backend existir.

## Carrinho

O carrinho vive só no navegador (`src/features/cart`): os itens ficam no
`localStorage` (`perola:carrinho:v1`) e o pedido é fechado pelo WhatsApp, com a
lista já escrita na mensagem. Não há checkout nem pagamento no site.

- Só o `slug` e a quantidade são guardados; nome e preço vêm sempre do catálogo
  atual, então um preço alterado no admin nunca fica "preso" no navegador.
- Quando a API passar a devolver `priceCents`, o carrinho soma o total
  sozinho; enquanto algum item estiver sem preço, o total aparece como
  "A confirmar".
- Pagamento online (PIX com QR Code, por exemplo) é uma etapa futura do
  backend: exige pedido gravado no banco, cálculo de frete e confirmação de
  pagamento por webhook.

## LGPD

- O formulário só envia com consentimento explícito (checkbox não pré-marcado).
- A política de privacidade fica em `/politica-de-privacidade`.
- Quando a API existir, ela deve gravar data/hora do consentimento e permitir
  excluir uma mensagem a pedido do titular.
- Nenhum script de rastreamento (Analytics, Pixel) é carregado hoje. Se forem
  adicionados, é preciso um aviso de cookies com opção de recusa.
