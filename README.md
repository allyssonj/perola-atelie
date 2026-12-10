# Pérola Ateliê

Site da Pérola Ateliê — crochê feito à mão em Altamira-PA, com envio para todo
o Brasil. Hoje o projeto é a landing page (kit sousplat + xícara e sousplat
avulso); a área administrativa vem depois.

| Pasta       | O que é                                               | Estado          |
| ----------- | ----------------------------------------------------- | --------------- |
| `apps/web`  | Landing page em Next.js                               | Pronta          |
| `apps/api`  | API em Go + PostgreSQL + Valkey                       | Fases 0 a 2 prontas |
| `apps/admin` | Painel administrativo em Next.js (login, 2FA, conta) | Fase 2 pronta   |
| `packages/ui` | Tokens da marca e componentes shadcn compartilhados | Pronto          |
| `packages/api-client` | Cliente TypeScript gerado do OpenAPI          | Pronto          |
| `docs/`     | Arquitetura, contrato da API e plano do backend       | —               |
| `DESIGN.md` | Cores, tipografia, enfeites, componentes e movimento  | —               |

## Rodar a landing page

Requisitos: Node 22.22+ e pnpm 10.

```bash
pnpm install                 # na raiz: instala o monorepo inteiro
cd apps/web
cp .env.example .env.local   # opcional em desenvolvimento
pnpm dev                     # http://localhost:3000
```

Sem `API_URL` o site funciona sozinho: mostra o catálogo local (sem preço) e o
formulário oferece o WhatsApp com a mensagem pronta.

## Rodar a API (Go)

Requisitos: Go 1.27 (o `go.mod` baixa o toolchain certo sozinho), Docker com
Compose e pnpm.

```bash
make install   # pnpm install + módulos Go
make up        # PostgreSQL 19, Valkey 9 e Mailpit (http://localhost:8025)
make dev       # migra o banco e sobe a API em http://localhost:8080
```

```bash
curl localhost:8080/readyz   # {"checks":{"cache":"ok","database":"ok"},"status":"ok"}
```

| Comando          | O que faz                                                         |
| ---------------- | ----------------------------------------------------------------- |
| `make up`/`down` | Sobe/para os serviços do `compose.yaml`                           |
| `make migrate`   | Aplica as migrações (goose)                                       |
| `make seed`      | Cria o super admin (`SEED_SUPER_ADMIN_NAME/EMAIL`) e mostra o link de convite |
| `make dev-admin` | Painel em http://localhost:3200 (com a API no ar)                 |
| `make gen`       | Regenera sqlc, código Go do OpenAPI e o cliente TypeScript        |
| `make lint`      | Biome + gofumpt + golangci-lint                                   |
| `make test`      | Testes de Go (com Docker: PostgreSQL e Valkey reais) e do pnpm    |
| `make check`     | Tudo o que o CI exige. **Rode antes de dar push na `main`.**      |

Detalhes e variáveis em [`apps/api/README.md`](apps/api/README.md).

### Entrar no painel pela primeira vez

```bash
SEED_SUPER_ADMIN_NAME="Seu Nome" SEED_SUPER_ADMIN_EMAIL=voce@exemplo.com make seed
# abra o link impresso (ou o e-mail no Mailpit, http://localhost:8025),
# defina a senha e configure o 2FA em http://localhost:3200
```

Perdeu a senha e o 2FA? `go run ./cmd/api admin reset-access voce@exemplo.com`
(em `apps/api`) imprime um link novo e desliga o 2FA.

## Scripts (`apps/web`)

| Comando          | O que faz                                              |
| ---------------- | ------------------------------------------------------ |
| `pnpm dev`       | Servidor de desenvolvimento                            |
| `pnpm build`     | Build de produção                                      |
| `pnpm start`     | Sobe o build                                           |
| `pnpm lint`      | Biome (lint + formatação, sem alterar)                 |
| `pnpm format`    | Biome corrigindo o que for seguro                      |
| `pnpm typecheck` | Tipos das rotas + `tsc --noEmit`                       |
| `pnpm test`      | Testes de unidade e de componente (Vitest)             |
| `pnpm test:e2e`  | Testes ponta a ponta e de acessibilidade (Playwright)  |
| `pnpm check`     | Lint + tipos + testes de unidade                       |

O Playwright faz o build e sobe o site sozinho na porta 3100. Na primeira vez
em uma máquina nova: `pnpm exec playwright install chromium`.

## Variáveis de ambiente (`apps/web/.env.example`)

| Variável               | Para quê                                                        |
| ---------------------- | --------------------------------------------------------------- |
| `NEXT_PUBLIC_SITE_URL` | Endereço público do site (canonical, sitemap, Open Graph)       |
| `API_URL`              | URL da API Go. Vazia = catálogo local e formulário via WhatsApp |
| `API_INTERNAL_TOKEN`   | Segredo compartilhado com a API (`INTERNAL_TOKEN`); obrigatório se `API_URL` existir |
| `MEDIA_HOSTS`          | Domínios de onde as fotos dos produtos podem ser carregadas     |

## Antes de publicar

O build avisa no terminal enquanto houver dado provisório. O que falta trocar:

- [ ] `apps/web/src/config/site.ts`: WhatsApp, e-mail, Instagram e Facebook
      reais (hoje estão marcados com `TROCAR`).
- [ ] `NEXT_PUBLIC_SITE_URL` com o domínio definitivo.
- [ ] Fotos reais das peças (hoje são ilustrações).
- [ ] Revisar a política de privacidade (`/politica-de-privacidade`) com os
      dados do ateliê.
- [ ] Conferir com a artesã os textos de `apps/web/src/content/landing.ts`:
      formas de pagamento, cuidados com a peça, prazo e o que vem no kit.

## Documentação

- [Arquitetura](docs/arquitetura.md) — estrutura, stack e backend
  (Go, `postgres:19-alpine`, `valkey/valkey:9-alpine`).
- [Contrato da API](docs/api-contrato.md) — o que o front já espera do backend.
- [Plano do backend e do painel](docs/plano-backend-admin.md) — o que será
  implementado no `apps/api` e no painel administrativo, por fases (as Fases 0, 1 e 2
  estão prontas).
- [Design](DESIGN.md) — sistema visual.
