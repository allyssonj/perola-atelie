# Pérola Ateliê

Site da Pérola Ateliê — crochê feito à mão em Altamira-PA, com envio para todo
o Brasil. Hoje o projeto é a landing page (kit sousplat + xícara e sousplat
avulso); a área administrativa vem depois.

| Pasta       | O que é                                               | Estado          |
| ----------- | ----------------------------------------------------- | --------------- |
| `apps/web`  | Landing page em Next.js                               | Pronta          |
| `apps/api`  | API e área administrativa em Go + PostgreSQL + Valkey | Não implementada|
| `docs/`     | Arquitetura e contrato da API                         | —               |
| `DESIGN.md` | Cores, tipografia, enfeites, componentes e movimento  | —               |

## Rodar a landing page

Requisitos: Node 22.22+ e pnpm 10.

```bash
cd apps/web
cp .env.example .env.local   # opcional em desenvolvimento
pnpm install
pnpm dev                     # http://localhost:3000
```

Sem `API_URL` o site funciona sozinho: mostra o catálogo local (sem preço) e o
formulário oferece o WhatsApp com a mensagem pronta.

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

- [Arquitetura](docs/arquitetura.md) — estrutura, stack e backend planejado
  (Go, `postgres:19-alpine`, `valkey/valkey:9-alpine`).
- [Contrato da API](docs/api-contrato.md) — o que o front já espera do backend.
- [Plano do backend e do painel](docs/plano-backend-admin.md) — o que será
  implementado no `apps/api` e no painel administrativo, por fases.
- [Design](DESIGN.md) — sistema visual.
