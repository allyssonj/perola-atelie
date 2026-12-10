# Atalhos do monorepo. Rode `make help` para ver a lista.
SHELL := /bin/bash
.DEFAULT_GOAL := help

API := apps/api
API_ENV := $(API)/.env

# Carrega apps/api/.env (se existir) nos comandos que sobem a API.
LOAD_ENV = set -a; [ -f $(API_ENV) ] && . ./$(API_ENV); set +a;

.PHONY: help
help: ## Lista os comandos
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

$(API_ENV):
	cp $(API)/.env.example $(API_ENV)
	@echo "criado $(API_ENV) a partir do exemplo"

.PHONY: install
install: ## Instala as dependências (pnpm e módulos Go)
	pnpm install
	cd $(API) && go mod download

.PHONY: up
up: ## Sobe PostgreSQL, Valkey e Mailpit e espera ficarem saudáveis
	docker compose up -d --wait

.PHONY: down
down: ## Para os serviços (mantém os dados)
	docker compose --profile dev down

.PHONY: migrate
migrate: $(API_ENV) ## Aplica as migrações do banco
	$(LOAD_ENV) cd $(API) && go run ./cmd/api migrate up

.PHONY: dev
dev: $(API_ENV) migrate ## Migra o banco e sobe a API em http://localhost:8080
	$(LOAD_ENV) cd $(API) && go run ./cmd/api serve

.PHONY: seed
seed: $(API_ENV) ## Cria o super admin (SEED_SUPER_ADMIN_NAME/EMAIL) e mostra o link de convite
	$(LOAD_ENV) cd $(API) && go run ./cmd/api seed

.PHONY: dev-admin
dev-admin: ## Sobe o painel em http://localhost:3200 (a API precisa estar no ar: make dev)
	pnpm --filter @perola-atelie/admin dev

.PHONY: gen
gen: ## Regenera o código: sqlc, OpenAPI (Go) e cliente TypeScript
	cd $(API) && go tool sqlc generate
	cd $(API)/api && go generate ./...
	pnpm --filter @perola-atelie/api-client generate

.PHONY: lint
lint: ## Biome (TS) + gofumpt e golangci-lint (Go)
	pnpm lint
	cd $(API) && test -z "$$(go tool gofumpt -l .)" || (go tool gofumpt -l . && echo "rode: go tool gofumpt -w ." && exit 1)
	cd $(API) && go tool golangci-lint run ./...

.PHONY: test
test: ## Testes de unidade e de integração (os de Go precisam do Docker)
	cd $(API) && go test -race -shuffle=on -count=1 ./...
	pnpm test

.PHONY: e2e-api
e2e-api: $(API_ENV) ## Integração site e painel <-> API real (precisa de `make up`; sobe e derruba a API sozinho)
	./scripts/e2e-api.sh

.PHONY: check
check: ## Tudo o que o CI exige: rode antes de dar push na main
	$(MAKE) lint
	cd $(API) && go vet ./...
	$(MAKE) gen-check
	cd $(API) && go tool govulncheck ./...
	$(MAKE) test
	pnpm typecheck

.PHONY: gen-check
gen-check: gen ## Falha se o código gerado não estiver em dia
	@git diff --exit-code -- $(API)/db/gen $(API)/api/gen packages/api-client/src || \
		(echo "código gerado desatualizado: rode 'make gen' e faça commit" && exit 1)
