#!/usr/bin/env bash
# Restaura um dump em um banco NOVO. Nunca sobrescreve um que já existe.
# Uso: deploy/restore.sh arquivo.dump nome_do_banco
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
file="${1:?uso: restore.sh arquivo.dump nome_do_banco}"
db="${2:?uso: restore.sh arquivo.dump nome_do_banco}"
read -ra pg <<<"${PG_EXEC:-docker compose -f $here/compose.yaml --env-file $here/.env exec -T postgres}"

[[ -r "$file" ]] || { echo "não consigo ler $file" >&2; exit 1; }

# createdb falha se o banco existir, e o script para aqui.
"${pg[@]}" createdb -U perola "$db"
"${pg[@]}" pg_restore -U perola -d "$db" --exit-on-error --no-owner <"$file"
echo "restaurado em $db"
