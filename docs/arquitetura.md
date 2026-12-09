# Arquitetura

Monorepo com dois aplicativos. Só o `apps/web` existe hoje; o `apps/api` é a
próxima etapa (área administrativa).

```
perola-atelie/
├── apps/
│   ├── web/        Next.js — landing page (este é o que está no ar)
│   └── api/        Go — API + área administrativa (ainda não implementado)
├── docs/           Decisões e contratos
└── DESIGN.md       Sistema de design (cores, tipografia, componentes)
```

## Frontend — `apps/web`

| Item        | Escolha                                                  |
| ----------- | -------------------------------------------------------- |
| Framework   | Next.js 16 (App Router, Cache Components, Turbopack)     |
| Linguagem   | TypeScript estrito                                       |
| Estilo      | Tailwind CSS 4 + tokens em `src/app/globals.css`         |
| Componentes | shadcn/ui (Radix) em `src/components/ui`                 |
| Lint/format | Biome                                                    |
| Validação   | Zod (mesmo schema no cliente e na Server Action)         |
| Testes      | Vitest + Testing Library (unidade), Playwright + axe (E2E e acessibilidade) |

A página é pré-renderizada. Os produtos são lidos por `getProducts()` com
`"use cache"` (revalidação de hora em hora, tag `products`), então a API não é
consultada a cada visita.

## Backend — `apps/api` (planejado)

| Item           | Escolha                                   | Imagem Docker             |
| -------------- | ----------------------------------------- | ------------------------- |
| Linguagem      | Go                                        | —                         |
| Banco de dados | PostgreSQL 19                             | `postgres:19-alpine`      |
| Cache e limites | Valkey 9 (compatível com o protocolo Redis) | `valkey/valkey:9-alpine` |

O plano detalhado (stack, modelo de dados, autenticação, permissões e fases)
está em [`plano-backend-admin.md`](./plano-backend-admin.md).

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

Serviços de infraestrutura para desenvolvimento local (referência para quando o
backend for criado):

```yaml
# compose.yaml
services:
  postgres:
    image: postgres:19-alpine
    environment:
      POSTGRES_DB: perola
      POSTGRES_USER: perola
      POSTGRES_PASSWORD: perola
    ports: ["5432:5432"]
    volumes: ["pgdata:/var/lib/postgresql"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U perola -d perola"]
      interval: 5s
      retries: 10

  valkey:
    image: valkey/valkey:9-alpine
    ports: ["6379:6379"]
    healthcheck:
      test: ["CMD", "valkey-cli", "ping"]
      interval: 5s
      retries: 10

volumes:
  pgdata:
```

## Como o front conversa com o backend

```
navegador ──► Next.js (apps/web) ──► API Go (apps/api) ──► PostgreSQL / Valkey
                 │
                 └─ sem API_URL: catálogo local + formulário cai para o WhatsApp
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
