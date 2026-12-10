#!/usr/bin/env bash
# Dump diário do PostgreSQL. Uso: deploy/backup.sh [pasta]
# No cron do servidor:  15 3 * * * /caminho/do/repo/deploy/backup.sh
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
dir="${1:-/var/backups/perola}"
db="${PG_DATABASE:-perola}"
# Comando que roda as ferramentas do PostgreSQL (trocado nos testes locais).
read -ra pg <<<"${PG_EXEC:-docker compose -f $here/compose.yaml --env-file $here/.env exec -T postgres}"

umask 077
mkdir -p "$dir"
file="$dir/perola-$(date -u +%Y%m%dT%H%M%SZ).dump"
trap 'rm -f "$file.part"' EXIT

"${pg[@]}" pg_dump -U perola -Fc "$db" >"$file.part"
# Um dump truncado não passa na leitura do índice.
"${pg[@]}" pg_restore --list <"$file.part" >/dev/null
mv "$file.part" "$file"

find "$dir" -name 'perola-*.dump' -mtime +"${KEEP_DAYS:-14}" -delete
echo "$file"
