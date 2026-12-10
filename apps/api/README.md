# apps/api

API da Pérola Ateliê em **Go**, com **PostgreSQL 19** (`postgres:19-alpine`) e
**Valkey 9** (`valkey/valkey:9-alpine`). Fases 0 a 7 prontas (fundação,
contato, autenticação, roles e usuários, catálogo, fornecedores, estoque e
dashboard). O plano está em [`docs/plano-backend-admin.md`](../../docs/plano-backend-admin.md).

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
| `POST /v1/contact-messages` | `X-Internal-Token` | Recebe o formulário de contato (ver [`docs/api-contrato.md`](../../docs/api-contrato.md)) |
| `/v1/auth/*` | `X-Internal-Token` + `Authorization: Bearer` (exceto login, esqueci a senha, convite) | Login, 2FA, sessões, senha (ver [`docs/api-contrato.md`](../../docs/api-contrato.md)) |
| `GET /v1/products` | `X-Internal-Token` | Produtos publicados, para a landing (cache no Valkey) |
| `/v1/admin/*` | idem, com a permission da operação | Dashboard, produtos, atributos, fornecedores, estoque, mensagens, usuários, roles, permissions e auditoria |
| `GET /media/*` | não | Fotos, só com `STORAGE_DRIVER=disk` (desenvolvimento) |

O contrato completo é [`api/openapi.yaml`](./api/openapi.yaml): dele saem o
servidor Go (`api/gen`) e o cliente TypeScript (`packages/api-client`). Para
**criar uma rota**: descreva no OpenAPI → `make gen` → implemente o método novo
em `StrictServerInterface`. Rota sem `security: []` exige o token por padrão.

Toda operação tem **exatamente uma** marca: `x-public`, `x-authenticated` ou
`x-permission: recurso.acao` (a API não sobe sem isso). Permission nova entra em
`x-permission-catalog`, no mesmo arquivo; a sincronização na partida a grava no
banco e a dá à role `admin` quando não é exclusiva do super admin.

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
| `IP_HASH_SECRET` | — (obrigatória) | Chave do HMAC do IP do visitante (LGPD), 32+ caracteres; não troque depois |
| `SMTP_HOST` / `SMTP_PORT` | — / `587` | Servidor de e-mail (em dev, o Mailpit: `127.0.0.1:1025`) |
| `SMTP_TLS` | `starttls` | `none` (só fora de produção), `starttls` ou `tls` |
| `SMTP_USER` / `SMTP_PASSWORD` | vazios | Autenticação SMTP (sempre as duas juntas) |
| `MAIL_FROM` | — (obrigatória) | Remetente, ex.: `"Pérola Ateliê <site@perolaatelie.com.br>"` |
| `CONTACT_NOTIFY_TO` | — (obrigatória) | Quem recebe o aviso de nova mensagem (vários, separados por vírgula) |
| `ENCRYPTION_KEY` | — (obrigatória) | 64 hexadecimais (`openssl rand -hex 32`); cifra o segredo do 2FA. A do `.env.example` é recusada em produção; trocar invalida os 2FA |
| `ADMIN_URL` | — (obrigatória) | Endereço público do painel (links dos e-mails); https em produção |
| `TOTP_ISSUER` | `Pérola Ateliê` | Nome mostrado no aplicativo autenticador |
| `ARGON2_MEMORY_KIB` / `ARGON2_TIME` / `ARGON2_PARALLELISM` | `65536` / `3` / `1` | Custo do Argon2id (produção: memória ≥ 19456 e tempo ≥ 2) |
| `ARGON2_MAX_CONCURRENCY` | `4` | Hashes simultâneos (limita a memória sob ataque) |
| `SESSION_IDLE_TTL` / `SESSION_ABSOLUTE_TTL` | `8h` / `168h` | Expiração por inatividade e vida máxima da sessão |
| `STORAGE_DRIVER` | `disk` | `disk` ou `r2` (obrigatório em produção) |
| `STORAGE_DISK_PATH` | `var/media` | Pasta das fotos no driver de disco |
| `MEDIA_PUBLIC_URL` | `http://localhost:8080/media` | Endereço público das fotos; https em produção |
| `R2_ACCOUNT_ID` / `R2_BUCKET` / `R2_ACCESS_KEY_ID` / `R2_SECRET_ACCESS_KEY` | vazios | Cloudflare R2 (obrigatórias com `r2`) |
| `WEB_REVALIDATE_URL` / `WEB_REVALIDATE_TOKEN` | vazios | `/api/revalidate` do site e o segredo (32+ caracteres) |

Erros de configuração são listados todos juntos e a API não sobe.

## Comandos do binário

```
api serve                    servidor HTTP (desliga com SIGINT/SIGTERM)
api migrate [up|down|status] migrações (goose, com lock no PostgreSQL)
api healthcheck              consulta /healthz (usado pelo HEALTHCHECK do Docker)
api seed                     cria o super admin (SEED_SUPER_ADMIN_NAME/EMAIL) e imprime o link de convite
api admin reset-access <e-mail>  desliga o 2FA, limpa bloqueio e sessões e imprime um link de redefinição
api version
```

## Estrutura

```
cmd/api/             subcomandos
api/                 openapi.yaml, configuração do oapi-codegen, código gerado (gen/)
db/                  migrations/ (goose), queries/ (sqlc), gen/ (sqlc), embed.go
internal/
  platform/          config, database (pool, InTx, migrações), cache (Valkey),
                     httpx (problem+json, request_id, IP real, token), ratelimit (Valkey),
                     validate, storage (disco ou R2), images (regravação), mailer (SMTP), jobs (River), crypto (Argon2id, AES-GCM, tokens), testenv
  catalog/           atributos, produtos, variações, fotos, lista pública e tarefas
  contact/           formulário de contato: validação, serviço, fila, e-mail, handler
  suppliers/         fornecedores
  inventory/         movimentações, saldo, custo médio e extrato
  dashboard/         números do início do painel, com cache curto
  retention/         tarefa diária que anonimiza e apaga o que passou do prazo
  auth/              login, sessões, 2FA, convite/redefinição, seed e reset-access, middleware de sessão e permission
  rbac/              catálogo e sincronização de permissions, roles
  users/             equipe do painel
  audit/             registro e consulta de quem fez o quê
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

Binário estático em `distroless/static` (sem shell), usuário `nonroot`. A imagem
já define `APP_ENV=production`. Rode `api migrate up` como passo próprio antes de
subir uma versão nova; em produção, ver [`docs/operacao.md`](../../docs/operacao.md).
