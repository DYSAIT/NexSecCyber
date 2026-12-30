#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

[ -f .env ] || { echo "Arquivo .env não encontrado" >&2; exit 1; }
set -a
. ./.env
set +a
[ -n "${TARGET:-}" ] || { echo "TARGET não definido no .env" >&2; exit 1; }

HOST=$(printf '%s' "$TARGET" | sed -E 's#^[a-zA-Z][a-zA-Z0-9+.-]*://##; s#/.*$##; s#:[0-9]+$##')
SLUG=$(printf '%s' "$HOST" | tr -c 'A-Za-z0-9._-' '_')
mkdir -p "$PWD/workers/$SLUG"
if [ -d "$PWD/templates/projeto" ]; then
  cp -rn "$PWD/templates/projeto"/. "$PWD/workers/$SLUG"/
fi
docker compose run --rm --no-deps -T tools chown -R "$(id -u):$(id -g)" /work/workers
export EVIDENCE_DIR="/work/workers/$SLUG"

echo "Iniciando ZAP + dashboard e abrindo shell no container (TARGET=$TARGET)..."
echo "Evidências: $PWD/workers/$SLUG (no container: $EVIDENCE_DIR)"
echo "Dashboard: http://127.0.0.1:8787"
docker compose up -d zap dashboard
exec docker compose run --rm tools
