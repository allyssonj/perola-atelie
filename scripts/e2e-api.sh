#!/usr/bin/env bash
# Integração site <-> API real: sobe a API (já migrada), roda os testes do Playwright
# em apps/web/e2e-integration e derruba a API no fim.
#
# Pré-requisitos: `make up` (PostgreSQL, Valkey e Mailpit) e `pnpm install`.
# A API usa apps/api/.env quando existir; no CI as variáveis vêm do ambiente.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
api_dir="$root/apps/api"
log="$(mktemp -t perola-api.XXXXXX.log)"
api_pid=""

cleanup() {
  if [[ -n "$api_pid" ]] && kill -0 "$api_pid" 2>/dev/null; then
    kill -TERM "$api_pid" 2>/dev/null || true
    wait "$api_pid" 2>/dev/null || true
  fi
}
trap cleanup EXIT

if [[ -f "$api_dir/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  . "$api_dir/.env"
  set +a
fi

: "${INTERNAL_TOKEN:?INTERNAL_TOKEN não definido (copie apps/api/.env.example para apps/api/.env)}"
export HTTP_ADDR="${E2E_API_ADDR:-127.0.0.1:8080}"
export E2E_API_URL="http://$HTTP_ADDR"
export E2E_API_TOKEN="$INTERNAL_TOKEN"

echo "==> compilando a API"
(cd "$api_dir" && go build -o "$root/.api-e2e.bin" ./cmd/api)
trap 'cleanup; rm -f "$root/.api-e2e.bin"' EXIT

echo "==> migrando o banco"
"$root/.api-e2e.bin" migrate up

echo "==> subindo a API em $HTTP_ADDR (log: $log)"
"$root/.api-e2e.bin" serve >"$log" 2>&1 &
api_pid=$!

for _ in $(seq 1 60); do
  if curl -fsS "$E2E_API_URL/readyz" >/dev/null 2>&1; then
    ready=1
    break
  fi
  if ! kill -0 "$api_pid" 2>/dev/null; then
    echo "a API encerrou antes de ficar pronta:" >&2
    cat "$log" >&2
    exit 1
  fi
  sleep 0.5
done
if [[ -z "${ready:-}" ]]; then
  echo "a API não ficou pronta a tempo:" >&2
  cat "$log" >&2
  exit 1
fi

echo "==> rodando os testes de integração"
if ! pnpm --filter @perola-atelie/web test:integration "$@"; then
  echo "---- log da API ----" >&2
  cat "$log" >&2
  exit 1
fi
