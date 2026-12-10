#!/usr/bin/env bash
# Sobe tudo para desenvolvimento: serviços e API no Docker, site e painel com Next.
set -euo pipefail
cd "$(dirname "$0")/.."

# Portas deslocadas para não bater com outros Postgres/Redis/Mailhog da máquina.
export PG_HOST_PORT="${PG_HOST_PORT:-15432}" VALKEY_HOST_PORT="${VALKEY_HOST_PORT:-16379}"
export SMTP_HOST_PORT="${SMTP_HOST_PORT:-11025}" MAILPIT_HOST_PORT="${MAILPIT_HOST_PORT:-18025}"

echo "==> subindo serviços e API (a primeira vez demora alguns minutos)"
docker compose --profile dev up -d --wait || {
  docker compose --profile dev logs --tail 50 api
  exit 1
}
docker compose --profile dev logs api | grep -A1 -E 'Link para definir|já está ativo' | tail -2 || true

export API_URL=http://127.0.0.1:8080
export API_INTERNAL_TOKEN
API_INTERNAL_TOKEN="$(sed -n 's/^INTERNAL_TOKEN=//p' apps/api/.env.example)"

# Catálogo: de onde o site e o painel carregam as fotos e o segredo do aviso de
# revalidação que a API manda para o site.
export MEDIA_HOSTS=http://localhost:8080
export WEB_REVALIDATE_TOKEN
WEB_REVALIDATE_TOKEN="$(sed -n 's/^WEB_REVALIDATE_TOKEN=//p' apps/api/.env.example)"

echo "==> site http://localhost:3001 · painel http://localhost:3200 · e-mails http://localhost:$MAILPIT_HOST_PORT"
# PORT só vale para o site; o painel fixa 3200 no próprio script.
PORT=3001 exec pnpm --parallel --filter './apps/*' dev
