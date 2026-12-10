# Plano — backend em Go e painel administrativo

Plano de implementação do `apps/api` (Go) e do painel administrativo da Pérola
Ateliê. **Fases 0 a 7 implementadas** (10/12/2026). Da Fase 8 faltam os itens
que dependem de servidor, contas e domínios reais (seção 16). Versões de bibliotecas conferidas em 09/12/2026.

Sumário:

1. [Escopo](#1-escopo)
2. [Decisões](#2-decisões)
3. [Pontos de atenção](#3-pontos-de-atenção)
4. [Arquitetura](#4-arquitetura)
5. [Stack do backend](#5-stack-do-backend)
6. [Estrutura do `apps/api`](#6-estrutura-do-appsapi)
7. [Convenções da API](#7-convenções-da-api)
8. [Modelo de dados](#8-modelo-de-dados)
9. [Autenticação e segurança](#9-autenticação-e-segurança)
10. [Roles e permissions](#10-roles-e-permissions)
11. [Módulos](#11-módulos)
12. [Painel (`apps/admin`)](#12-painel-appsadmin)
13. [Testes e qualidade](#13-testes-e-qualidade)
14. [Ambiente local, CI e deploy](#14-ambiente-local-ci-e-deploy)
15. [LGPD](#15-lgpd)
16. [Fases de implementação](#16-fases-de-implementação)
17. [Fora do escopo](#17-fora-do-escopo)

---

## 1. Escopo

Entra neste plano:

- API pública que a landing já espera: receber o formulário de contato e listar
  produtos (contrato em [`api-contrato.md`](./api-contrato.md)).
- Login sem cadastro público, "esqueci minha senha", 2FA, senhas em Argon2id.
- Usuários criados só pelo painel. Roles (label, slug, status) e permissions.
  Seed do **super admin** e da role **admin**.
- Uma permission para cada página e cada ação; permissions atribuídas a roles e
  roles atribuídas a usuários.
- Usuários, roles e permissions visíveis apenas para o super admin.
- Dashboard.
- Produtos com controle de estoque opcional e atributos personalizados.
- Fornecedores.
- Entradas e saídas de estoque.
- Mensagens do formulário de contato (leitura e tratamento).
- Páginas padronizadas: busca, filtros por página, data table, paginação,
  páginas próprias de adicionar/editar/detalhes, exclusão com confirmação.

Não entra (ver [seção 17](#17-fora-do-escopo)): pedidos/vendas, pagamento (PIX),
NFC-e, frete, área do cliente.

---

## 2. Decisões

### Decididas (10/12/2026)

| Decisão | Definido | Consequência |
| ------- | -------- | ------------ |
| Onde fica o painel | App Next.js separado, `apps/admin` | A landing segue estática e indexável; o painel é dinâmico, autenticado e `noindex`. Tokens e componentes base vão para `packages/ui`. |
| E-mail transacional | SMTP, atrás da interface `Mailer` | Mailpit em desenvolvimento. Em produção bastam as credenciais SMTP e os registros SPF, DKIM e DMARC do domínio remetente. |
| Fotos dos produtos | Cloudflare R2 | Ver [Arquivos no R2](#arquivos-no-r2). |
| 2FA | Obrigatório para o super admin; nas demais roles, ligado pelo campo `require2fa` da role | Quem tem 2FA exigido e ainda não configurou só consegue configurar. |
| Atributos e estoque | Produto com **variações** (ex.: Rosa/15 cm), estoque por variação | Produto sem variação tem uma variação padrão, escondida na tela. |
| Insumos (barbante, xícara) | Cadastrados como produto **não publicado** | Reaproveita estoque e fornecedores. |
| Kit (sousplat + xícara) | Produto próprio, com estoque próprio | Composição que baixa o estoque dos itens fica para depois. |

### Ainda abertas

Cada linha tem uma recomendação. Se nada for dito, a implementação segue a
coluna "Recomendado".

| Decisão | Recomendado | Alternativa | Por quê |
| ------- | ----------- | ----------- | ------- |
| Hospedagem | Uma VPS com Docker Compose + Caddy (TLS), backup diário do banco | PaaS gerenciado | Menor custo fixo. Precisa de alguém da equipe cuidando de atualização e backup. |
| Roles por usuário | Várias (N:N); permissões efetivas = união | Uma role por usuário | Evita criar role nova para cada combinação. |
| Saídas por venda | Lançadas manualmente (motivo "venda") | Esperar o módulo de pedidos | Não há pedidos neste escopo. |
| Domínios | `painel.<domínio>` para o painel, `midia.<domínio>` para as fotos; API sem endereço público | API pública em `api.<domínio>` | Só os servidores do Next falam com a API; menos superfície de ataque. |

Só são necessárias na Fase 8 (produção): hospedagem, domínios, conta SMTP e
conta/bucket do R2 de produção.

---

## 3. Pontos de atenção

Coisas do pedido que precisam de ajuste para não virar problema:

1. **"Excluir" não vale para movimentação de estoque.** Entrada/saída é
   histórico contábil: apagar ou editar quantidade quebra o saldo e a
   auditoria. No lugar de excluir, a ação é **estornar** (gera a movimentação
   inversa, com confirmação). Editar só altera observações.
2. **Permissions não são criadas pela tela.** Uma permission só tem efeito se o
   código a verifica. O catálogo fica no código e é sincronizado com o banco; a
   página de permissions é de consulta (lista e detalhes).
3. **O super admin precisa de saída de emergência.** Se a única conta
   super admin perder senha e 2FA, o e-mail pode não bastar. Haverá um comando
   de terminal no servidor (`api admin reset-access`) para isso. Além disso, o
   sistema impede excluir ou desativar o último super admin ativo.
4. **Senha inicial do seed não vai para o repositório** (que é público). O seed
   lê o e-mail de variável de ambiente e cria a conta como convite pendente ou
   com senha aleatória mostrada uma única vez no terminal, com troca obrigatória
   no primeiro acesso.
5. **Argon2id consome memória de propósito.** Com 64 MiB por verificação, 20
   logins simultâneos usam 1,3 GB. A API limita verificações em paralelo
   (semáforo) e tem rate limit no login.
6. **Sem módulo de vendas, o dashboard não mostra faturamento.** Ele mostra
   mensagens, catálogo e estoque. O estoque só fica correto se as saídas forem
   lançadas.
7. **Tudo direto na `main`, sem PR.** Um commit quebrado chega na `main` na
   hora. Mitigação: CI em todo push e `make check` local antes do push. Antes
   de produção, vale voltar a usar branches e PR.
8. **Fotos tiradas no celular carregam localização (EXIF).** O upload
   regrava a imagem removendo metadados.

---

## 4. Arquitetura

```
                       ┌──────────────────┐
 visitante ──────────► │ apps/web (Next)  │ ─┐
                       │ landing pública  │  │   rede privada
                       └──────────────────┘  │  X-Internal-Token
                                             ├────────────────► ┌───────────────┐ ──► PostgreSQL 19
                       ┌──────────────────┐  │                  │ apps/api (Go) │ ──► Valkey 9
 equipe ─────────────► │ apps/admin (Next)│ ─┘                  └───────────────┘ ──► R2 / SMTP
                       │ painel           │
                       └──────────────────┘
```

- O **navegador nunca chama a API Go**. Os dois apps Next falam com ela pelo
  servidor (Server Components, Server Actions, Route Handlers). Sem CORS, sem
  token no JavaScript do navegador.
- Toda chamada à API leva `X-Internal-Token` (segredo compartilhado, comparado
  em tempo constante). Só com ele a API confia no `X-Forwarded-For` para saber
  o IP real (rate limit e auditoria).
- A sessão do painel é um token opaco guardado em cookie `HttpOnly` pelo
  `apps/admin`, repassado à API como `Authorization: Bearer`.
- Quando um produto muda, a API avisa a landing por um endpoint protegido
  (`POST /api/revalidate`), que invalida a tag de cache `products`.

Monorepo depois da Fase 0:

```
perola-atelie/
├── apps/
│   ├── web/          landing (existe)
│   ├── admin/        painel (novo)
│   └── api/          Go (novo)
├── packages/
│   ├── ui/           tokens, componentes shadcn e enfeites compartilhados
│   └── api-client/   tipos e cliente gerados do OpenAPI
├── docs/
├── compose.yaml      postgres, valkey, mailpit
├── Makefile
└── pnpm-workspace.yaml
```

---

## 5. Stack do backend

| Tema | Escolha | Versão | Observação |
| ---- | ------- | ------ | ---------- |
| Linguagem | Go | 1.27 | Ferramentas fixadas pela diretiva `tool` do `go.mod` |
| HTTP | `net/http` (`ServeMux` com método e parâmetros de rota) | stdlib | Sem framework web |
| Contrato | OpenAPI 3 em `api/openapi.yaml` + `oapi-codegen` (servidor estrito) | 2.9 | A especificação é a fonte da verdade; gera Go e TypeScript |
| Banco | PostgreSQL 19 + `pgx/v5` (`pgxpool`) | 5.13 | Imagem `postgres:19-alpine` |
| Consultas | `sqlc` | 1.31 | SQL escrito à mão, código Go tipado gerado; sem ORM |
| Migrações | `goose` | 3.30 | SQL versionado, embutido no binário |
| Cache e limites | Valkey 9 + `valkey-go` | 1.0 | Imagem `valkey/valkey:9-alpine` |
| Tarefas em segundo plano | `river` (fila no próprio PostgreSQL) | 0.51 | E-mail entra na fila na mesma transação que o dado |
| Senhas | `golang.org/x/crypto/argon2` (Argon2id) | 0.61 | Formato PHC |
| 2FA | `pquerna/otp` (TOTP, RFC 6238) | 1.5 | |
| E-mail | `wneessen/go-mail` (SMTP) | 0.8 | Atrás da interface `Mailer` |
| Arquivos | Cloudflare R2 pela API S3 (`aws-sdk-go-v2`) | 1.49 | Atrás da interface `Storage` |
| Configuração | `caarlos0/env` | 11 | Variáveis de ambiente, validadas na partida |
| Log | `log/slog` em JSON | stdlib | Com `request_id` e `user_id` |
| Testes | `testing` + `testcontainers-go` | 0.45 | PostgreSQL e Valkey reais nos testes de integração |
| Lint | `golangci-lint` v2, `gofumpt`, `govulncheck` | 2.16 | |

Trade-offs das escolhas menos óbvias:

| Escolha | Alternativa | Motivo |
| ------- | ----------- | ------ |
| OpenAPI primeiro (`oapi-codegen`) | Código primeiro (Huma) ou rotas à mão (chi) | Um arquivo gera os handlers Go e os tipos TypeScript do painel; front e back não divergem. Huma é mais parecido com NestJS, mas amarra a API a um framework. |
| `sqlc` | GORM / ent | SQL explícito, sem mágica em relatório de estoque; erro de consulta aparece na compilação. |
| Sessão opaca no banco | JWT | Desativar usuário ou trocar role precisa valer na hora. JWT só expira. |
| `river` | Fila no Valkey (asynq) | Enfileirar o e-mail na mesma transação do cadastro evita "criou o usuário e perdeu o convite". Valkey fica só com o que pode ser perdido. |
| Injeção manual | Container de DI (wire, fx) | `main.go` monta as dependências à vista; menos indireção. |

Padrões de código Go:

- Pacotes **por funcionalidade** dentro de `internal/`, não por camada.
- Interfaces declaradas por quem consome, pequenas.
- `context.Context` em toda chamada de I/O; nenhum estado global.
- Erros de domínio tipados, embrulhados com `%w` e traduzidos para HTTP só na
  borda.
- Transação por caso de uso, com um auxiliar único (`db.InTx`).
- Desligamento gracioso com `signal.NotifyContext`.
- Um binário com subcomandos: `api serve`, `api migrate`, `api seed`,
  `api admin reset-access`.

---

## 6. Estrutura do `apps/api`

```
apps/api/
├── cmd/api/main.go            subcomandos e montagem das dependências
├── api/
│   ├── openapi.yaml           contrato (fonte da verdade)
│   └── gen/                   código gerado pelo oapi-codegen
├── db/
│   ├── migrations/            goose (SQL)
│   ├── queries/               SQL do sqlc, um arquivo por módulo
│   └── gen/                   código gerado pelo sqlc
├── internal/
│   ├── platform/
│   │   ├── config/            leitura e validação do ambiente
│   │   ├── database/          pool, transações, erros do PostgreSQL
│   │   ├── cache/             cliente Valkey, rate limit
│   │   ├── httpx/             middlewares, problem+json, paginação
│   │   ├── crypto/            argon2id, tokens, AES-GCM
│   │   ├── mailer/            SMTP + modelos de e-mail
│   │   ├── storage/           R2 (API S3) e disco para testes
│   │   ├── jobs/              river
│   │   └── validate/          regras de campo, CPF/CNPJ, telefone
│   ├── auth/                  login, sessão, 2FA, recuperação, convite
│   ├── rbac/                  roles, permissions, catálogo, autorização
│   ├── users/
│   ├── audit/
│   ├── contact/               formulário e mensagens
│   ├── catalog/               produtos, variações, atributos, imagens
│   ├── suppliers/
│   ├── inventory/             movimentações e posição de estoque
│   └── dashboard/
├── Dockerfile
├── sqlc.yaml
└── go.mod
```

Cada pacote de funcionalidade tem `handler.go` (HTTP), `service.go` (regras) e
`store.go` (consultas), com testes ao lado.

---

## 7. Convenções da API

- **Prefixos**: `/v1/...` público (landing), `/v1/auth/...` autenticação,
  `/v1/admin/...` painel. `GET /healthz` e `GET /readyz` fora do versionamento.
- **JSON em `camelCase`**, datas em ISO 8601 UTC, dinheiro em **centavos
  inteiros** (`priceCents`), IDs em **UUID v7** (`uuidv7()` nativo do
  PostgreSQL).
- **Listagem** (todas iguais):

  ```
  GET /v1/admin/suppliers?page=1&perPage=20&sort=-createdAt&q=maria&status=active
  ```

  ```json
  {
    "data": [],
    "meta": { "page": 1, "perPage": 20, "total": 57, "totalPages": 3 }
  }
  ```

  `perPage` aceita 10, 20, 50 ou 100. `sort` só aceita campos da lista permitida
  de cada recurso. `q` busca sem diferenciar maiúsculas nem acentos (`unaccent`
  + `pg_trgm`). Filtros são parâmetros nomeados, declarados no OpenAPI.
- **Erros** em `application/problem+json` (RFC 9457):

  ```json
  {
    "type": "https://perolaatelie.com.br/erros/validacao",
    "title": "Dados inválidos",
    "status": 422,
    "requestId": "0196f1c2-...",
    "errors": [{ "field": "document", "code": "invalid_cnpj", "message": "CNPJ inválido." }]
  }
  ```

  | Status | Quando |
  | ------ | ------ |
  | 400 | JSON malformado ou fora do formato |
  | 401 | Sem sessão ou sessão expirada |
  | 403 | Sem a permission exigida |
  | 404 | Não existe (ou foi excluído) |
  | 409 | Conflito: slug duplicado, registro em uso, estoque insuficiente |
  | 422 | Validação de campo |
  | 429 | Rate limit (com `Retry-After`) |

- **Exclusão**: lógica (`deletedAt`) em produtos, atributos, fornecedores,
  usuários e roles, porque movimentações e auditoria apontam para eles.
  Definitiva em mensagens de contato (LGPD). Registro em uso responde 409 com o
  motivo.
- **Rotas por recurso** (padrão para todo CRUD):

  | Rota | Ação | Permission |
  | ---- | ---- | ---------- |
  | `GET /v1/admin/{recurso}` | Listar | `{recurso}.list` |
  | `GET /v1/admin/{recurso}/{id}` | Detalhar | `{recurso}.view` |
  | `POST /v1/admin/{recurso}` | Criar | `{recurso}.create` |
  | `PUT /v1/admin/{recurso}/{id}` | Editar | `{recurso}.update` |
  | `DELETE /v1/admin/{recurso}/{id}` | Excluir | `{recurso}.delete` |

---

## 8. Modelo de dados

Todas as tabelas têm `id uuid` (v7), `created_at` e `updated_at`. As marcadas
com † têm `deleted_at` (exclusão lógica).

### Acesso

| Tabela | Campos principais |
| ------ | ----------------- |
| `users` † | `name`, `email` (citext, único entre ativos), `password_hash` (nulo até aceitar o convite), `status` (`pending`, `active`, `inactive`), `must_change_password`, `totp_secret_enc`, `totp_enabled_at`, `totp_last_step`, `failed_login_count`, `locked_until`, `last_login_at`, `created_by` |
| `user_recovery_codes` | `user_id`, `code_hash`, `used_at` |
| `user_tokens` | `user_id`, `kind` (`invite`, `password_reset`), `token_hash`, `expires_at`, `used_at`, `requested_ip` |
| `sessions` | `user_id`, `token_hash` (único), `expires_at`, `idle_expires_at`, `last_seen_at`, `reauth_at`, `ip`, `user_agent`, `revoked_at` |
| `roles` † | `label`, `slug` (único), `status` (`active`, `inactive`), `description`, `is_system`, `require_2fa` |
| `permissions` | `slug` (único), `label`, `module`, `description`, `super_admin_only`, `deprecated_at` |
| `role_permissions` | `role_id`, `permission_id` |
| `user_roles` | `user_id`, `role_id`, `assigned_by`, `assigned_at` |
| `audit_logs` | `actor_user_id`, `action`, `entity_type`, `entity_id`, `changes` (jsonb, sem campos sensíveis), `ip`, `user_agent`, `request_id` |

### Contato

| Tabela | Campos principais |
| ------ | ----------------- |
| `contact_messages` | `name`, `phone`, `email`, `interest`, `message`, `source`, `status` (`new`, `read`, `answered`, `archived`), `consent_at`, `consent_text_version`, `ip_hash`, `notes`, `handled_by`, `handled_at`, `anonymized_at` |

### Catálogo

| Tabela | Campos principais |
| ------ | ----------------- |
| `attributes` † | `name`, `slug`, `input_type` (`select`, `text`, `number`), `is_variant` (só `select`), `status`, `position` |
| `attribute_options` † | `attribute_id`, `label`, `slug`, `color_hex`, `position`, `status` |
| `products` † | `name`, `slug` (único), `kind` (`kit`, `avulso`), `summary`, `description`, `includes text[]`, `price_cents`, `made_to_order`, `track_stock`, `status` (`draft`, `active`, `inactive`), `published`, `published_at`, `position` |
| `product_images` | `product_id`, `storage_key`, `alt`, `position` (a primeira é a capa), `width`, `height` |
| `product_attribute_values` | `product_id`, `attribute_id`, `option_id` ou `value_text` (atributos descritivos, ex.: Material) |
| `product_variants` † | `product_id`, `sku` (único), `options_key` (único por produto), `price_cents` (sobrescreve o do produto), `stock_quantity` (`CHECK >= 0`), `min_stock`, `avg_cost_cents`, `status`, `is_default` |
| `variant_options` | `variant_id`, `attribute_id`, `option_id` |
| `suppliers` † | `legal_name`, `trade_name`, `document_type` (`cpf`, `cnpj`), `document` (único quando preenchido), `contact_name`, `phone`, `email`, `zip`, `street`, `number`, `complement`, `district`, `city`, `state`, `notes`, `status` |

### Estoque

| Tabela | Campos principais |
| ------ | ----------------- |
| `stock_movements` | `number` (sequencial legível), `type` (`in`, `out`, `adjustment`), `reason`, `supplier_id`, `document_number`, `occurred_at`, `notes`, `status` (`posted`, `reversed`), `reverses_movement_id`, `reversed_by_movement_id`, `created_by` |
| `stock_movement_items` | `movement_id`, `variant_id`, `quantity` (> 0), `delta` (com sinal), `unit_cost_cents`, `balance_after` |

Motivos (`reason`): entrada — `purchase`, `production`, `return`; saída —
`sale`, `gift`, `loss`, `internal_use`; ajuste — `inventory_count`.

Regras do estoque:

- As linhas de `stock_movement_items` são o **razão**: nunca são alteradas nem
  apagadas. `stock_quantity` é o saldo, atualizado na mesma transação.
- A atualização é atômica e não deixa o saldo ficar negativo; se faltar
  estoque, a movimentação inteira falha com 409.
- Variações são travadas em ordem de ID para evitar deadlock.
- Entrada com custo recalcula o custo médio ponderado da variação.
- Um teste de integração confere que a soma do razão bate com o saldo.

### Contrato público × modelo

`GET /v1/products` continua com o formato atual. `available` é `true` quando o
produto está `published`, com `status = active` e, se controla estoque e não é
sob encomenda, tem saldo maior que zero. `priceCents` é o menor preço entre as
variações ativas (ou o do produto).

---

## 9. Autenticação e segurança

### Senhas

- **Argon2id** com 64 MiB de memória, 3 iterações, paralelismo 1, sal de 16
  bytes e hash de 32 bytes, guardado no formato PHC
  (`$argon2id$v=19$m=65536,t=3,p=1$...`). Parâmetros vêm da configuração.
- Se os parâmetros mudarem, o hash é refeito no próximo login bem-sucedido.
- Política: mínimo de 12 caracteres, sem regra de composição, recusando as
  senhas mais comuns (lista local) e o próprio e-mail/nome.
- Verificações em paralelo limitadas por semáforo.

### Sessão

- Token aleatório de 32 bytes; no banco fica só o SHA-256.
- Expira por inatividade (8 h) e por tempo total (7 dias).
- Cookie no `apps/admin`: prefixo `__Host-`, `HttpOnly`, `Secure`,
  `SameSite=Lax`.
- Usuário e permissions da sessão ficam em cache no Valkey por pouco tempo e
  são invalidados quando o usuário, suas roles ou as permissions das roles
  mudam.
- Trocar senha, desativar usuário ou resetar 2FA revoga todas as sessões.
- Ações sensíveis (desligar 2FA, trocar e-mail ou senha) pedem a senha de novo.

### Login

```
POST /v1/auth/login            e-mail + senha
  ├─ sem 2FA     → sessão
  ├─ com 2FA     → desafio (5 min, no Valkey)
  │                 POST /v1/auth/login/2fa   código TOTP ou de recuperação → sessão
  └─ 2FA exigido e ainda não configurado → sessão restrita, só permite configurar
```

- Resposta igual para "e-mail não existe" e "senha errada"; quando o e-mail
  não existe, um hash fictício é verificado para igualar o tempo.
- Rate limit por IP e por e-mail; bloqueio temporário e crescente após falhas
  seguidas (nunca permanente, para não virar forma de derrubar a conta de
  alguém).
- Usuário `inactive`, `pending` ou com todas as roles inativas não entra.

### 2FA (TOTP)

- Configuração em "Minha conta": QR Code, confirmação com um código e entrega
  de **10 códigos de recuperação** (mostrados uma vez, guardados com hash).
- Segredo cifrado no banco com AES-256-GCM; a chave vem do ambiente.
- Tolerância de ±1 janela de 30 s; o mesmo código não vale duas vezes.
- Perdeu o aparelho: código de recuperação. Sem os códigos: o super admin
  reseta o 2FA do usuário. Super admin sem acesso: comando de terminal.
- Redefinir a senha **não** desliga o 2FA.

### Esqueci minha senha e convite

- `POST /v1/auth/password/forgot` responde sempre a mesma coisa, exista o
  e-mail ou não.
- Token de uso único, 32 bytes, guardado com hash, válido por 30 minutos.
- Ao redefinir: sessões revogadas e e-mail avisando da troca.
- Usuário novo recebe **convite** por e-mail (mesmo mecanismo, 72 h) para
  definir a própria senha; ninguém digita a senha de outra pessoa. O painel
  permite reenviar o convite.

### Endpoints de autenticação

| Rota | Função |
| ---- | ------ |
| `POST /v1/auth/login` | E-mail e senha |
| `POST /v1/auth/login/2fa` | Segunda etapa |
| `POST /v1/auth/logout` | Encerra a sessão |
| `GET /v1/auth/me` | Usuário, roles e permissions efetivas |
| `POST /v1/auth/password/forgot` | Pede o link |
| `POST /v1/auth/password/reset` | Redefine com o token |
| `POST /v1/auth/invite/accept` | Define a senha do convite |
| `PUT /v1/auth/me/password` | Troca a própria senha |
| `POST /v1/auth/me/2fa/setup` · `confirm` · `disable` | Gerencia o 2FA |
| `POST /v1/auth/me/2fa/recovery-codes` | Gera novos códigos |
| `GET /v1/auth/me/sessions` · `DELETE .../{id}` | Sessões abertas |

### Outras proteções

- Rate limit no Valkey: login, 2FA, recuperação de senha e formulário de
  contato.
- Cabeçalhos de segurança e CSP no painel; `noindex` em todas as páginas.
- Server Actions conferem a origem da requisição (proteção contra CSRF), além
  do `SameSite`.
- Segredos só em variável de ambiente; `.env` fora do Git.
- Auditoria de login, falha de login, troca de senha, 2FA, e de toda escrita
  feita no painel.

---

## 10. Roles e permissions

### Modelo

- **Role**: `label`, `slug`, `status`. Role inativa não concede nada.
- **Permission**: `slug` no formato `recurso.acao`, `label`, `module`.
- Usuário ↔ roles (N:N) e role ↔ permissions (N:N). Permissões efetivas =
  união das permissions das roles **ativas** do usuário.

### Regras

- `super-admin` é role de sistema: não pode ser editada, desativada nem
  excluída, e **passa em qualquer verificação** sem depender de vínculos.
- `admin` vem no seed com todas as permissions que não são exclusivas do
  super admin. Pode ter as permissions ajustadas, mas não é excluída.
- Permissions de usuários, roles, permissions e auditoria têm
  `super_admin_only = true`: a API recusa atribuí-las a outra role. É assim que
  "só o super admin vê" fica garantido no modelo, e não só na tela.
- Não é possível excluir ou desativar o último super admin ativo, nem remover
  a própria role de super admin.
- Somente o super admin atribui a role `super-admin`.

### Catálogo no código

O catálogo vive no `openapi.yaml`: cada operação declara a permission exigida.

```yaml
/v1/admin/products:
  post:
    operationId: createProduct
    x-permission: products.create
```

- Operação pública usa `x-public: true`; operação que só exige login usa
  `x-authenticated: true`.
- Um teste falha se alguma operação não tiver exatamente uma dessas três
  marcas. **Não existe rota sem permission por esquecimento.**
- Do mesmo arquivo saem: o middleware de autorização do Go, a sincronização da
  tabela `permissions` na partida (permission removida vira `deprecated`) e o
  arquivo `permissions.ts` do painel.

### Permissions

| Módulo | Permissions | Só super admin |
| ------ | ----------- | -------------- |
| Dashboard | `dashboard.view` | |
| Mensagens | `contact-messages.list` · `view` · `update` · `delete` | |
| Produtos | `products.list` · `view` · `create` · `update` · `delete` · `publish` | |
| Atributos | `attributes.list` · `view` · `create` · `update` · `delete` | |
| Fornecedores | `suppliers.list` · `view` · `create` · `update` · `delete` | |
| Estoque | `stock.view` | |
| Movimentações | `stock-movements.list` · `view` · `create-entry` · `create-exit` · `adjust` · `reverse` | |
| Usuários | `users.list` · `view` · `create` · `update` · `delete` · `reset-access` | Sim |
| Roles | `roles.list` · `view` · `create` · `update` · `delete` | Sim |
| Permissions | `permissions.list` · `view` | Sim |
| Auditoria | `audit-logs.list` · `view` | Sim |

"Minha conta" (senha, 2FA, sessões) exige apenas estar logado.

---

## 11. Módulos

### Mensagens de contato

- `POST /v1/contact-messages` (público): repete a validação do front, aplica
  rate limit por IP, grava a mensagem com data e versão do texto de
  consentimento, e enfileira um e-mail de aviso para o ateliê.
- Painel: lista, detalhes, mudar situação (nova, lida, respondida, arquivada),
  anotação interna, botão "Responder no WhatsApp" e exclusão definitiva.
- A landing passa a enviar `X-Internal-Token`; o comportamento de cair para o
  WhatsApp quando a API falha continua.

### Atributos

- Cadastro livre de atributos (Cor, Tamanho, Material…) com tipo: lista de
  opções, texto ou número.
- Atributo de lista pode ser marcado como "gera variação".
- Atributo ou opção em uso não é excluído, só desativado.

### Produtos

- Dados gerais, tipo (kit/avulso), preço, "sob encomenda", "controla estoque",
  situação e publicação no site (permission própria: `products.publish`).
- Atributos descritivos (valor por produto) e atributos de variação. Ao
  escolher as opções, o formulário monta a grade de variações com SKU, preço
  opcional, estoque mínimo e situação.
- Produto sem atributo de variação tem uma variação padrão criada
  automaticamente; a tela mostra estoque e SKU direto no produto.
- Imagens: upload com validação de tipo real e tamanho, regravação sem
  metadados, ordenação, capa e texto alternativo obrigatório.
- `GET /v1/products` (público) com cache no Valkey; qualquer alteração limpa o
  cache e avisa a landing.

### Arquivos no R2

- O painel envia a foto para a API, que valida, regrava sem metadados e grava
  no R2 pela API S3 (endpoint `https://<conta>.r2.cloudflarestorage.com`,
  região `auto`). O navegador nunca recebe credencial do R2.
- O bucket é **privado para escrita**; a leitura pública é por um domínio
  próprio ligado ao bucket (`midia.<domínio>`), que fica em `MEDIA_PUBLIC_URL`.
  O endereço `r2.dev` é só para teste: tem limite de requisições.
- Token do R2 restrito a leitura e escrita de objetos **daquele bucket**.
- Um bucket por ambiente (`perola-dev`, `perola-prod`). Testes automatizados
  usam o driver de disco e não tocam no R2.
- Chave do objeto com UUID (`produtos/<id-do-produto>/<uuid>.jpg` ou `.png`): não dá
  para adivinhar nem sobrescrever, e o arquivo pode ter cache longo.
- Excluir a imagem no painel apaga o objeto por tarefa em segundo plano; uma
  tarefa periódica remove objetos sem registro no banco.
- Checksum do `aws-sdk-go-v2`: só quando a operação exige (`WhenRequired`).

### Fornecedores

- Razão social/nome, nome fantasia, CPF ou CNPJ com dígito verificador,
  contato, telefone, e-mail, endereço (CEP, UF), observações, situação.
- Fornecedor com movimentações não é excluído, só desativado.

### Estoque

- **Posição de estoque**: saldo por variação, custo médio, valor em estoque,
  alerta de mínimo.
- **Movimentações**: um documento com vários itens.
  - Entrada: motivo, fornecedor (obrigatório em compra), documento, data,
    itens com quantidade e custo unitário.
  - Saída: motivo, data, itens com quantidade.
  - Ajuste: informa a quantidade contada; o sistema calcula a diferença.
  - Estorno: gera a movimentação inversa e marca a original como estornada.
- Detalhes do produto mostram o extrato da variação (data, tipo, quantidade,
  saldo após).

### Dashboard

- Indicadores: mensagens novas, produtos publicados, itens abaixo do mínimo,
  valor em estoque.
- Gráfico de entradas × saídas nos últimos 30 dias.
- Listas: últimas mensagens, últimas movimentações, estoque baixo.
- Cada bloco só aparece para quem tem a permission do módulo correspondente.
- Um endpoint agregado (`GET /v1/admin/dashboard`) com cache curto.

### Auditoria

- Registro de quem fez o quê, quando, de onde e o que mudou (antes/depois, sem
  senha, token ou segredo).
- Página de consulta só para o super admin.

---

## 12. Painel (`apps/admin`)

### Stack

Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS 4, shadcn/ui,
Biome — igual à landing — mais:

| Tema | Escolha |
| ---- | ------- |
| Tabelas | TanStack Table 9 sobre o `Table` do shadcn (ordenação e paginação no servidor) |
| Estado na URL | `nuqs` (busca, filtros, página e ordenação ficam no endereço) |
| Formulários | `react-hook-form` + Zod, enviados por Server Actions |
| Cliente da API | `openapi-typescript` + `openapi-fetch`, gerados do `openapi.yaml` |
| Avisos | `sonner` |
| Gráficos | componente `Chart` do shadcn |

Visual: mesmos tokens da marca (rosa, Fraunces, Figtree), mas sem os enfeites
da landing — ferramenta de trabalho, densa e legível.

### Estrutura

```
apps/admin/src/
├── app/
│   ├── (auth)/                login, verificação 2FA, esqueci a senha,
│   │                          redefinir senha, aceitar convite
│   └── (painel)/              layout com menu lateral e cabeçalho
│       ├── page.tsx           dashboard
│       ├── mensagens/
│       ├── produtos/          page.tsx · novo/ · [id]/ · [id]/editar/
│       ├── atributos/
│       ├── fornecedores/
│       ├── estoque/           posição · movimentacoes/
│       ├── usuarios/
│       ├── roles/
│       ├── permissoes/
│       ├── auditoria/
│       └── conta/
├── components/
│   ├── layout/                menu lateral, cabeçalho, trilha
│   └── resource/              o "kit" de páginas padronizadas
├── features/                  um diretório por módulo (colunas, filtros,
│                              formulário, schema, actions)
└── lib/                       sessão, cliente da API, permissions
```

### Padrão de páginas

Todo recurso tem as mesmas quatro páginas:

| Página | Rota | Conteúdo |
| ------ | ---- | -------- |
| Lista | `/fornecedores` | Título, botão "Adicionar", busca, filtros, tabela, paginação |
| Adicionar | `/fornecedores/novo` | Formulário, "Salvar" e "Cancelar" |
| Detalhes | `/fornecedores/[id]` | Dados em leitura, botões "Editar" e "Excluir" |
| Editar | `/fornecedores/[id]/editar` | Mesmo formulário preenchido |

Peças compartilhadas (`components/resource`):

| Componente | Função |
| ---------- | ------ |
| `PageHeader` | Título, descrição, trilha e ação principal |
| `SearchInput` | Busca com atraso de digitação, sincronizada com `?q=` |
| `FilterBar` | Filtros da página (`FilterSelect`, `FilterDateRange`, `FilterToggle`) + "Limpar filtros" |
| `DataTable` | Colunas ordenáveis, carregando (esqueleto), vazio e erro |
| `DataTablePagination` | Página, itens por página e total |
| `RowActions` | **Botão de ícone "olho"** (detalhes) + **menu** com "Editar" e "Excluir" |
| `ConfirmDeleteDialog` | Confirmação com o nome do registro |
| `ResourceForm` | Layout de formulário, erros por campo vindos da API, aviso de alterações não salvas |
| `DetailsLayout` | Lista de descrição em seções |
| `Can` / `requirePermission` | Esconde na tela e bloqueia no servidor |

Regras:

- Busca, filtros, ordenação e página ficam na URL: dá para copiar o link de
  uma lista filtrada e o botão "voltar" funciona.
- Item do menu, botão "Adicionar", "olho", "Editar" e "Excluir" só aparecem
  para quem tem a permission. A página também confere no servidor e mostra
  "Sem permissão" (403) em acesso direto pela URL. A API confere de novo.
- Excluir sempre abre confirmação; depois, aviso de sucesso e volta para a
  lista. Se o registro estiver em uso, o aviso explica o motivo.
- Teclado e leitor de tela: foco visível, rótulos em todos os campos, tabela
  com cabeçalhos, diálogo devolvendo o foco.

### Páginas, permissions e filtros

| Página | Permission da página | Filtros |
| ------ | -------------------- | ------- |
| Dashboard | `dashboard.view` | Período |
| Mensagens | `contact-messages.list` | Situação, interesse, período |
| Produtos | `products.list` | Situação, tipo, publicado, controla estoque, estoque baixo |
| Atributos | `attributes.list` | Tipo, gera variação, situação |
| Fornecedores | `suppliers.list` | Situação, UF, CPF/CNPJ |
| Posição de estoque | `stock.view` | Produto, abaixo do mínimo, zerado |
| Movimentações | `stock-movements.list` | Tipo, motivo, fornecedor, produto, período, situação |
| Usuários | `users.list` | Situação, role, 2FA ativo |
| Roles | `roles.list` | Situação |
| Permissions | `permissions.list` | Módulo |
| Auditoria | `audit-logs.list` | Usuário, ação, entidade, período |

Ações de linha por página:

| Página | Olho | Menu |
| ------ | ---- | ---- |
| CRUDs comuns | Detalhes | Editar, Excluir |
| Mensagens | Detalhes | Marcar como respondida, Arquivar, Excluir |
| Movimentações | Detalhes | Editar observações, Estornar |
| Usuários | Detalhes | Editar, Reenviar convite, Resetar 2FA, Encerrar sessões, Excluir |
| Permissions, Auditoria | Detalhes | — |

---

## 13. Testes e qualidade

| Camada | Ferramenta | O que cobre |
| ------ | ---------- | ----------- |
| Unidade (Go) | `testing`, testes em tabela | Regras de domínio, validação (CPF/CNPJ, telefone), Argon2id, TOTP, cálculo de custo médio |
| Integração (Go) | `testcontainers-go` | Consultas, transações de estoque (inclusive concorrência), sessões, rate limit, sincronização de permissions |
| HTTP (Go) | `httptest` | Cada endpoint: sucesso, 401, 403, 422, 409 |
| Autorização | Teste gerado do OpenAPI | Toda operação recusa quem não tem a permission; toda operação tem marca de permission |
| Fuzz (Go) | `go test -fuzz` | Leitores de documento, do hash PHC e de filtros |
| Painel | Vitest + Testing Library | Peças do kit de páginas, formulários, `Can` |
| Ponta a ponta | Playwright + axe | Login com 2FA, recuperação de senha, um CRUD completo, entrada e saída de estoque, bloqueio por permission |

Portões de qualidade (falham o CI): `golangci-lint`, `go vet`,
`go test -race -shuffle=on`, `govulncheck`, código gerado em dia (sqlc e
OpenAPI sem diferença), Biome, `tsc`, Vitest, Playwright.

---

## 14. Ambiente local, CI e deploy

### Local

`compose.yaml` na raiz:

| Serviço | Imagem | Uso |
| ------- | ------ | --- |
| `postgres` | `postgres:19-alpine` | Banco |
| `valkey` | `valkey/valkey:9-alpine` | Cache, rate limit, desafios de 2FA |
| `mailpit` | `axllent/mailpit` | Caixa de e-mail de desenvolvimento |

`Makefile` na raiz: `make up`, `make dev`, `make migrate`, `make seed`,
`make gen`, `make check`, `make test`.

### Variáveis de ambiente da API

| Grupo | Variáveis |
| ----- | --------- |
| Servidor | `APP_ENV`, `HTTP_ADDR`, `APP_TIMEZONE`, `INTERNAL_TOKEN` |
| Banco e cache | `DATABASE_URL`, `VALKEY_URL` |
| Segurança | `ENCRYPTION_KEY`, `ARGON2_MEMORY_KIB`, `ARGON2_TIME`, `ARGON2_PARALLELISM`, `SESSION_IDLE_TTL`, `SESSION_ABSOLUTE_TTL` |
| E-mail | `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `MAIL_FROM`, `CONTACT_NOTIFY_TO` |
| Arquivos | `STORAGE_DRIVER` (`r2` ou `disk`), `R2_ACCOUNT_ID`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `MEDIA_PUBLIC_URL` |
| Integração | `ADMIN_URL`, `WEB_REVALIDATE_URL`, `WEB_REVALIDATE_TOKEN` |
| Seed | `SEED_SUPER_ADMIN_NAME`, `SEED_SUPER_ADMIN_EMAIL` |

### CI (GitHub Actions)

Um fluxo por app, disparado em push na `main`, rodando os portões da seção 13.

### Deploy

- Imagem da API: build em estágios, binário estático, imagem mínima, usuário
  sem privilégios.
- Migrações rodam como passo próprio (`api migrate`) antes de subir a versão
  nova.
- Antes de produção: backup diário do PostgreSQL com teste de restauração,
  logs centralizados, alerta de erro e rotação documentada dos segredos.

---

## 15. LGPD

- **Mensagens de contato**: consentimento registrado com data e versão do
  texto; IP guardado só como hash; exclusão definitiva pelo painel; mensagens
  arquivadas são anonimizadas após 12 meses por tarefa agendada.
- **Usuários do painel**: só nome e e-mail. Exclusão lógica preserva a
  auditoria, com nome e e-mail anonimizados.
- **Fornecedores**: dados de contato de pessoa física só o necessário.
- **Auditoria** não grava senha, token, segredo de 2FA nem corpo de mensagem.
- Atualizar a política de privacidade do site quando a API entrar no ar (quem
  acessa as mensagens e por quanto tempo ficam guardadas).

---

## 16. Fases de implementação

Tamanho relativo: **P** (pequena), **M** (média), **G** (grande). Cada fase
termina com a `main` verde no CI.

### Fase 0 — Fundação (M) — concluída em 10/12/2026

- [x] `pnpm-workspace.yaml` na raiz; extrair tokens e componentes base para
      `packages/ui` sem mudar a landing visualmente
- [x] `compose.yaml`, `Makefile`, `.env.example` da API
- [x] `apps/api`: configuração, log, servidor HTTP, `healthz`/`readyz`,
      desligamento gracioso, `problem+json`, `request_id`
- [x] Conexão com PostgreSQL e Valkey; `goose` e `sqlc` funcionando
- [x] Pipeline do OpenAPI: `oapi-codegen` (Go) e `packages/api-client` (TS)
- [x] Middleware do `X-Internal-Token` e leitura do IP real
- [x] Infra de testes com `testcontainers-go`; `golangci-lint`; CI dos apps

Pronto quando: `make up && make dev` sobe tudo, `GET /readyz` responde 200 e o
CI passa.

Como ficou (e o que difere do plano original):

- **`packages/ui`** recebeu tokens (`styles/tokens.css`), a base do Tailwind,
  `cn` e os componentes shadcn (`button`, `input`, `label`, `textarea`,
  `sheet`). Os **enfeites** (`ornaments`, `sousplat-art`, `logo`, animações de
  rolagem) continuaram em `apps/web`: o painel não usa enfeites (ver seção 12) e
  mover agora só criaria acoplamento. Se o painel precisar de algum, ele sobe
  para o pacote nesse momento. A equivalência visual foi conferida comparando o
  CSS gerado antes e depois (mesmas regras) e rodando os 90 testes E2E.
- **`apps/admin`** não foi criado na Fase 0 (não consta nos itens dela); nasce
  na Fase 2, quando o login precisa dele.
- **Rota `GET /v1/status`** (não estava no plano): exige o `X-Internal-Token` e
  consulta o banco pela query sqlc `ServerTime`. Serve de teste de integração
  entre os apps Next e a API e prova a cadeia OpenAPI → Go → sqlc → TypeScript.
- **Token interno "seguro por padrão"**: toda rota exige o token, exceto as que
  o OpenAPI declara com `security: []` (hoje `/healthz` e `/readyz`). Um teste
  percorre todas as operações do contrato e falha se alguma pública não estiver
  na lista permitida.
- **IP real**: com token válido, vale a **última** entrada válida de
  `X-Forwarded-For` (a mais próxima, mais difícil de forjar). Os apps Next devem
  enviar o IP do visitante nesse cabeçalho. Sem token, o cabeçalho é ignorado.
- **`make seed`** existe, mas só avisa que o seed do super admin entra na Fase 3.
- **Migração `00001_foundation`**: extensões `citext`, `unaccent`, `pg_trgm` e
  a função `set_updated_at()` (gatilho padrão de `updated_at`). As tabelas
  começam na Fase 1.
- **Go**: `go 1.27` com `toolchain go1.27.5`; ferramentas (`sqlc`,
  `oapi-codegen`, `goose`, `govulncheck`, `gofumpt`, `golangci-lint`) fixadas
  pela diretiva `tool` e chamadas com `go tool <nome>`.
- **Testes de integração** usam o contêiner `postgres:19-alpine` (banco modelo
  migrado uma vez, clonado por teste) e `valkey/valkey:9-alpine`. `go test
  -short` pula esses testes.

### Fase 1 — Formulário de contato (P) ✅

- [x] Migração de `contact_messages`
- [x] `POST /v1/contact-messages` com validação, rate limit e consentimento
- [x] Fila (`river`) e e-mail de aviso ao ateliê (Mailpit em desenvolvimento)
- [x] Landing envia `X-Internal-Token`; teste ponta a ponta com a API real

Pronto quando: enviar o formulário da landing grava a mensagem no banco, e
derrubar a API faz o site oferecer o WhatsApp como hoje. **Feito**: a
integração (`make e2e-api`) cobre os dois caminhos e o limite de envios.

**Como ficou / desvios do plano**

- **River dentro do goose**: o SQL das migrações do River (001–008, linha
  `main`, v0.51.2) está em `00002_river.sql`, gerado com `river migrate-get`.
  Assim há uma só ferramenta de migração e o `sqlc` enxerga as tabelas. Ao
  atualizar o River, gere uma migração nova com as versões que faltam.
- **Mesma transação**: `contact_messages` e o job `contact.notify` são gravados
  juntos (`InsertTx`). Sem aviso enfileirado não existe mensagem "órfã".
- **E-mail pelo menos uma vez**: até 12 tentativas com recuo; `notified_at`
  evita reenvio se o job reexecutar depois de um sucesso já marcado.
- **Rate limit com fail-open**: Valkey fora do ar não derruba o formulário.
  Regras: 5/10 min e 20/24 h por IP (`internal/contact/service.go`).
- **IP só como hash**: HMAC-SHA256 com `IP_HASH_SECRET` (nova variável, 32+
  caracteres, prefixo `dev-` recusado em produção). **Não troque a chave** em
  produção sem necessidade: os hashes antigos deixam de bater.
- **Versão do consentimento**: o front envia `consentTextVersion`
  (`apps/web/src/features/contact/consent.ts`). Mudou o texto da caixa de aceite
  ou a política de privacidade? Atualize a constante.
- **Novas variáveis da API**: `IP_HASH_SECRET`, `SMTP_HOST`, `SMTP_PORT`,
  `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_TLS` (`none` só fora de produção),
  `MAIL_FROM`, `CONTACT_NOTIFY_TO`. Do web: `API_INTERNAL_TOKEN` (obrigatória
  quando `API_URL` existe). O site falha ao iniciar se faltar.
- **Pendente antes de ir ao ar**: revisar o texto da política de privacidade
  (finalidade, prazo de retenção e o hash de IP) e definir o prazo de
  anonimização das mensagens (campo `anonymized_at` já existe; a rotina é da Fase 8).

### Fase 2 — Autenticação (G) ✅

- [x] Migrações de `users`, `sessions`, `user_tokens`, `user_recovery_codes`
- [x] Argon2id (hash, verificação, re-hash, semáforo)
- [x] Login, logout, `me`, sessões, rate limit e bloqueio temporário
- [x] Esqueci minha senha, redefinição, convite
- [x] 2FA: configurar, confirmar, códigos de recuperação, desligar
- [x] `api seed` (super admin) e `api admin reset-access`
- [x] `apps/admin`: páginas de autenticação, layout do painel, "Minha conta"

Pronto quando: o super admin do seed define a senha, ativa o 2FA, sai, entra
com 2FA e recupera a senha por e-mail — tudo coberto por Playwright. **Feito**:
`make e2e-api` roda esse fluxo no navegador contra a API real (convite lido do
Mailpit); `internal/auth` cobre o mesmo fluxo e os casos de borda via HTTP.

**Como ficou / desvios do plano**

- **Sessão opaca, token só como hash**: 32 bytes aleatórios; no banco fica o
  SHA-256. Expira após 8 h sem uso (`SESSION_IDLE_TTL`) e 7 dias no total
  (`SESSION_ABSOLUTE_TTL`). O navegador nunca fala com a API: o `apps/admin`
  guarda o token no cookie `__Host-pa_session` (HttpOnly, Secure, SameSite=Lax)
  e o repassa em `Authorization: Bearer` junto com o `X-Internal-Token`.
- **Autenticação por middleware HTTP derivado do OpenAPI**: operação com
  `SessionToken` em `security` exige sessão; `x-allow-restricted: true` libera
  a operação para sessão restrita. Um teste percorre o contrato e garante 401
  sem sessão em todas as operações protegidas, então rota nova não nasce aberta.
- **Sessão restrita**: super admin sem 2FA entra com sessão que só serve para
  configurar o 2FA (`me`, `logout`, `2fa/setup`, `2fa/confirm`); confirmar o
  2FA libera a mesma sessão.
- **2FA obrigatório para super admin** (`users.is_super_admin`). A coluna
  boolean é provisória: a Fase 3 migra para roles e passa a exigir 2FA por role.
  Não existe `must_change_password`: o seed usa convite, sem senha inicial.
- **Argon2id** (PHC, padrão 64 MiB / 3 passadas / 1 thread), semáforo
  (`ARGON2_MAX_CONCURRENCY`) para a memória não explodir sob ataque, re-hash
  transparente quando os parâmetros sobem e hash "fantasma" para e-mail
  inexistente (mesma resposta e custo parecido).
- **Política de senha**: 12–128 caracteres, sem regra de composição; recusa
  senhas comuns (lista embutida), com nome/e-mail da pessoa e sequências ou
  repetições óbvias.
- **Bloqueio**: 5 falhas seguidas (senha ou 2FA) bloqueiam a conta por 1, 2,
  4, 8, 16 min, teto de 30. Conta bloqueada responde igual a senha errada
  (não revela que existe). Só um login completo zera o contador.
- **Rate limit** (Valkey): login 8/10 min e 40/24 h por e-mail e 20/10 min por
  IP; 2FA 30/10 min por IP; esqueci a senha 3/h por e-mail e 10/h por IP;
  tokens de convite/redefinição 10/10 min por IP. Resposta 429 com
  `Retry-After`. Diferente do formulário de contato, aqui o limite **falha
  fechado**: com o Valkey fora do ar o login é negado.
- **2FA**: TOTP (±1 passo), segredo cifrado com AES-256-GCM
  (`ENCRYPTION_KEY`, AAD = id do usuário), código usado não vale de novo
  (`totp_last_step`), desafio de login em Valkey (5 min, 5 tentativas),
  10 códigos de recuperação `XXXX-XXXX-XXXX` (hash SHA-256, uso único).
  Desligar/regenerar exige senha + código do app; desligar derruba as outras
  sessões e é recusado para quem tem 2FA obrigatório.
- **Convite 72 h, redefinição 30 min**, uso único, só o hash no banco; pedir
  outro link invalida o anterior. O token vai **cifrado** nos argumentos do job
  do River (nunca em texto puro na fila). Redefinir derruba todas as sessões e
  mantém o 2FA; trocar a senha logado derruba só as outras.
- **Recuperação por terminal**: `api admin reset-access <e-mail>` desliga o
  2FA, apaga os códigos, remove o bloqueio, encerra as sessões e imprime um link
  (não é salvo nem enviado por e-mail).
- **Auditoria**: a tabela `audit_logs` é da Fase 3; até lá os eventos saem em
  log estruturado (`event: auth.*`) sem senha, token ou código.
- **Sem cache de sessão ainda**: cada requisição consulta o banco (índice por
  hash). Cache em Valkey só se a medição pedir.
- **LGPD**: `sessions` guarda IP e user-agent do **time interno** (para a lista
  "sessões abertas"), diferente do visitante do site, que só tem hash de IP.
  Mencionar na política de privacidade do painel e definir retenção na Fase 8.
- **Pendente antes de ir ao ar**: `ENCRYPTION_KEY` própria (a do `.env.example`
  é recusada em produção; trocá-la depois invalida os 2FA configurados) e
  `ADMIN_URL` em https.
- **Novas variáveis da API**: `ENCRYPTION_KEY`, `ADMIN_URL` (obrigatórias),
  `TOTP_ISSUER`, `ARGON2_*`, `SESSION_*`; só na CLI, `SEED_SUPER_ADMIN_NAME` e
  `SEED_SUPER_ADMIN_EMAIL`. Do painel: `API_URL` e `API_INTERNAL_TOKEN`.

### Fase 3 — Roles, permissions e usuários (G) ✅

- [x] Migrações de `roles`, `permissions`, `role_permissions`, `user_roles`,
      `audit_logs`
- [x] Catálogo de permissions no OpenAPI, sincronização e middleware
- [x] Teste que exige marca de permission em toda operação
- [x] Seed das roles `super-admin` e `admin`
- [x] **Kit de páginas padronizadas** (`components/resource`)
- [x] Páginas de usuários, roles, permissions e auditoria (só super admin)
- [x] Página de mensagens de contato
- [x] Menu lateral montado pelas permissions; página 403

Pronto quando: um usuário com role sem `suppliers.create` não vê o botão, não
abre `/fornecedores/novo` e recebe 403 direto na API.

**Como ficou / desvios do plano**

- **Pronto quando** foi demonstrado com `contact-messages.*` (fornecedores é da
  Fase 5): `apps/admin/e2e-integration/permissions-flow.ts` e, no Go, a matriz
  de autorização gerada do contrato (`internal/auth/rbac_test.go`).
- **Catálogo** em `x-permission-catalog`, no topo do `openapi.yaml`. A
  sincronização na partida dá à role `admin` as permissions novas que não são
  exclusivas do super admin. **Não** é gerado o `permissions.ts` do painel: ele
  usa os slugs como texto; gerar se um slug errado escapar dos testes.
- **`dashboard.view` ainda não existe**: o início só exige login até a Fase 7.
- **Permissions efetivas são lidas a cada requisição**, sem cache em Valkey:
  mudança de role vale na hora.
- **2FA por role** (`roles.require_2fa`), no lugar de `users.is_super_admin`
  (migração 00005). Quem não tem role ativa não entra.
- **Usuários**: excluir é soft delete com anonimização (inclusive nome e e-mail
  já gravados na auditoria). Ninguém desativa a si mesmo, tira a própria role
  de super admin ou troca o próprio e-mail. Reenviar convite, resetar 2FA e
  encerrar sessões usam `users.reset-access`.
- **Auditoria** grava na mesma transação da escrita; `audit_logs` não tem
  `updated_at`. Nunca guarda senha, token, código nem corpo de mensagem.
- **Busca** com `ILIKE`, sem índice trigram: suficiente para o volume atual.
- **Painel**: a página "Sem permissão" responde 200 (o `forbidden()` do Next é
  experimental); o aviso de alteração não salva não pega o botão "voltar"; os
  filtros e formulários carregam até 100 roles, permissions e usuários. Não
  foram criados `FilterToggle` nem `<Can>`: nada precisou deles.


### Fase 4 — Catálogo (G) ✅

- [x] Migrações de atributos, produtos, variações e imagens
- [x] CRUD de atributos e opções
- [x] CRUD de produtos com grade de variações
- [x] Upload de imagens para o R2 (`Storage`, regravação sem metadados)
- [x] Domínio de mídia em `MEDIA_HOSTS` do `apps/web` e do `apps/admin`
- [x] `GET /v1/products` público com cache; aviso de revalidação para a landing
- [x] Rota `/api/revalidate` no `apps/web`

Pronto quando: cadastrar e publicar um produto com preço no painel faz ele
aparecer com preço na landing, sem novo deploy.

**Como ficou / desvios do plano**

- **Pronto quando** é o `apps/admin/e2e-integration/catalog-flow.ts`: atributo,
  produto com grade, foto, publicar, preço e foto na landing, tirar do site.
- **R2 só foi testado contra um servidor falso.** Falta conferir com a conta
  real (bucket, token e domínio) antes de publicar. O driver pede checksum só
  quando a operação exige (`WhenRequired`).
- **Fotos** saem em JPEG, ou PNG se houver transparência (a biblioteca padrão do
  Go não grava WebP), com o lado maior em até 1600 px e a orientação do EXIF
  aplicada. Aceita JPEG, PNG e WebP de até 10 MB, até 10 por produto.
- **Sem `is_cover`** (a capa é a primeira foto) e **sem nome de variação** no
  banco (é montado na leitura).
- **Publicar é uma rota à parte** (`PUT .../publication`): criar e editar nunca
  publicam, e só produto ativo pode ser publicado.
- **Controla estoque**: enquanto não houver movimentação (Fase 6), o saldo é
  zero e o produto que controla estoque e não é sob encomenda **não aparece no
  site**.
- **Landing sem produto publicado** continua mostrando o catálogo local.
- Excluir produto é soft delete e mantém as fotos; excluir foto apaga o arquivo
  por tarefa, e uma faxina diária remove arquivo sem registro com mais de 24 h.
- Em produção a API só sobe com `STORAGE_DRIVER=r2` e `MEDIA_PUBLIC_URL` em
  https.

### Fase 5 — Fornecedores (P) ✅

- [x] Migração e CRUD completo, com validação de CPF/CNPJ

Pronto quando: as quatro páginas padrão funcionam com busca e filtros.

**Como ficou / desvios do plano**

- **CNPJ alfanumérico** (em vigor desde julho de 2026) é aceito, além do
  numérico e do CPF. O tipo do documento sai do próprio número; o documento é
  opcional e único entre os fornecedores não excluídos.
- Telefone e CEP guardados só com números. Na auditoria o CPF vai mascarado e
  as observações não vão.
- A exclusão de fornecedor com movimentações responde 409 (ver Fase 6).

### Fase 6 — Estoque (G) ✅

- [x] Migrações de `stock_movements` e `stock_movement_items`
- [x] Entrada, saída, ajuste e estorno, com transação e trava
- [x] Custo médio e alerta de estoque mínimo
- [x] Posição de estoque e extrato por variação
- [x] Testes de concorrência (duas saídas simultâneas do mesmo item)

Pronto quando: saídas concorrentes nunca deixam saldo negativo e a soma do
razão é igual ao saldo em todos os testes.

**Como ficou / desvios do plano**

- O razão é imutável também no banco: um gatilho recusa `UPDATE` e `DELETE` em
  `stock_movement_items`.
- **Permission nova `stock-movements.update`**, não prevista na seção 7: editar
  as observações, a única parte editável de uma movimentação.
- O **estorno** mantém o tipo e o motivo da original, com o sinal invertido.
  Um estorno não é estornado.
- O **extrato** é uma página própria (`/estoque/{id da variação}`), aberta pelo
  saldo na tela do produto e pela posição de estoque.
- No **ajuste**, itens com contagem igual ao saldo são ignorados; se todos
  forem iguais, responde 409.
- Excluir produto com saldo, ou desligar "controla estoque" com saldo, responde
  409.
- A data da movimentação não pode ser futura. Com data passada, grava o
  meio-dia de Belém.
- Os formulários carregam até 2000 variações de uma vez, sem busca no seletor.

### Fase 7 — Dashboard (M) ✅

- [x] Endpoint agregado com cache
- [x] Indicadores, gráfico e listas, respeitando as permissions

Pronto quando: cada role vê apenas os blocos dos módulos a que tem acesso.

**Como ficou / desvios do plano**

- `GET /v1/admin/dashboard?days=7|30|90` exige `dashboard.view`. Cada bloco só
  vem para quem tem a permission de listar o módulo; sem `dashboard.view`, o
  início mostra só a saudação.
- Cache de 30 s no Valkey com todos os blocos; o recorte por permission é feito
  a cada requisição. Os números podem atrasar até 30 s.
- **Gráfico em CSS**, sem o `Chart` do shadcn (seção 12): uma dependência a menos
  e a tela segue renderizada no servidor. Entradas para cima, saídas para baixo,
  com tabela para leitor de tela.
- O gráfico conta **unidades** de entradas e saídas, sem ajustes nem estornos.
- Período de 7, 30 (padrão) ou 90 dias.

### Fase 8 — Preparação para produção (M) — em parte

- [x] Revisão de segurança (autenticação, autorização, cabeçalhos, uploads)
- [x] Tarefa de anonimização de mensagens
- [x] Imagens Docker, compose de produção com Caddy e backup com restauração
      testada
- [ ] Primeiro deploy na VPS
- [ ] Conta SMTP de produção com SPF, DKIM e DMARC; bucket R2 de produção;
      domínios
- [x] Documentação de operação (subir, migrar, restaurar, trocar segredos):
      [`operacao.md`](operacao.md)
- [ ] Voltar a usar branches e PR (os fluxos do CI já rodam em PR)

**Como ficou / desvios do plano**

- A revisão não achou falha crítica ou alta. Corrigido: o limite de tentativas
  de login por e-mail passou a ser por **e-mail e IP** (só por e-mail, qualquer
  um trancava a conta alheia por um dia; o bloqueio temporário da conta segue
  valendo); a imagem da API define `APP_ENV=production`; foto com lado acima de
  20.000 px é recusada; o site envia HSTS pelo Caddy.
- **Risco aceito:** quem sabe o e-mail de alguém ainda consegue manter a conta
  em bloqueio temporário com um erro a cada 30 min. "Esqueci a senha" libera.
- A retenção também apaga sessões e links vencidos há mais de 30 dias. A
  política de privacidade do site foi reescrita nesses pontos (nova versão do
  consentimento): **revisar o texto antes de publicar**.
- Backup por `deploy/backup.sh` no cron do servidor. A cópia para fora da VPS
  fica por conta da operação.
- **Não feito:** logs centralizados e alerta de erro (seção 14). Dependem de um
  serviço externo.

Dependências: 0 → 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8. As fases 4 e 5 podem ser
feitas em paralelo por pessoas diferentes depois da 3.

---

## 17. Fora do escopo

Ficam para planos próprios:

- Pedidos e vendas (carrinho virando pedido, baixa automática de estoque)
- Pagamento por PIX e boleto
- NFC-e
- Cálculo de frete
- Composição de kit baixando o estoque dos itens
- Login por passkey (WebAuthn)
- Área do cliente
