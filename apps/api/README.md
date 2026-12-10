# apps/api

API da Pérola Ateliê em **Go**, com **PostgreSQL 19** (`postgres:19-alpine`) e
**Valkey 9** (`valkey/valkey:9-alpine`). Fase 0 (fundação) pronta; as próximas
fases estão em [`docs/plano-backend-admin.md`](../../docs/plano-backend-admin.md).

O navegador nunca chama esta API: só os servidores dos apps Next, pela rede
privada, com o cabeçalho `X-Internal-Token`.

## Rodar

Da raiz do repositório:

```bash
make up    # PostgreSQL, Valkey e Mailpit
make dev   # migra o banco e sobe em http://127.0.0.1:8080
```

Na primeira vez o `make dev` cria `apps/api/.env` a partir do
[`.env.example`](./.env.example).

## Rotas

| Rota | Credencial | O que faz |
| ---- | ---------- | --------- |
| `GET /healthz` | não | O processo está de pé |
| `GET /readyz` | não | PostgreSQL e Valkey respondem (503 se não, ou durante o desligamento) |
| `GET /v1/status` | `X-Internal-Token` | Versão, ambiente e hora do banco |

O contrato completo é [`api/openapi.yaml`](./api/openapi.yaml): dele saem o
servidor Go (`api/gen`) e o cliente TypeScript (`packages/api-client`). Para
**criar uma rota**: descreva no OpenAPI → `make gen` → implemente o método novo
em `StrictServerInterface`. Rota sem `security: []` exige o token por padrão.

## Variáveis de ambiente

| Variável | Padrão | Para quê |
| -------- | ------ | -------- |
| `APP_ENV` | `development` | `development`, `test` ou `production` |
| `HTTP_ADDR` | `:8080` | Endereço do servidor (o exemplo usa `127.0.0.1:8080`) |
| `APP_TIMEZONE` | `America/Belem` | Fuso do ateliê (as datas da API são sempre UTC) |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` ou `error` |
| `SHUTDOWN_TIMEOUT` | `20s` | Tempo para terminar as requisições ao desligar |
| `INTERNAL_TOKEN` | — (obrigatória) | Segredo dos apps Next, 32+ caracteres |
| `DATABASE_URL` | — (obrigatória) | Conexão do PostgreSQL |
| `VALKEY_URL` | — (obrigatória) | Conexão do Valkey |

Erros de configuração são listados todos juntos e a API não sobe.

## Comandos do binário

```
api serve                    servidor HTTP (desliga com SIGINT/SIGTERM)
api migrate [up|down|status] migrações (goose, com lock no PostgreSQL)
api healthcheck              consulta /healthz (usado pelo HEALTHCHECK do Docker)
api version
```

## Estrutura

```
cmd/api/             subcomandos
api/                 openapi.yaml, configuração do oapi-codegen, código gerado (gen/)
db/                  migrations/ (goose), queries/ (sqlc), gen/ (sqlc), embed.go
internal/
  platform/          config, database (pool, InTx, migrações), cache (Valkey),
                     httpx (problem+json, request_id, IP real, token), testenv
  system/            healthz, readyz, v1/status
  server/            roteador, middlewares, ciclo de vida
```

## Qualidade

```bash
make lint    # gofumpt + golangci-lint (+ Biome do monorepo)
make test    # go test -race -shuffle=on (precisa do Docker) + testes do pnpm
make check   # tudo, incluindo govulncheck e "código gerado em dia"
```

`go test -short ./...` roda só os testes que não precisam do Docker. Os de
integração sobem `postgres:19-alpine` e `valkey/valkey:9-alpine` com
testcontainers: cada teste recebe um banco novo, clonado de um modelo migrado.

As ferramentas (`sqlc`, `oapi-codegen`, `goose`, `govulncheck`, `gofumpt`,
`golangci-lint`) são fixadas no `go.mod`: use `go tool sqlc generate` etc.

## Imagem Docker

```bash
docker build -t perola-api --build-arg VERSION=$(git rev-parse --short HEAD) apps/api
```

Binário estático em `distroless/static` (sem shell), usuário `nonroot`. Rode
`api migrate up` como passo próprio antes de subir uma versão nova.
