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
export EVIDENCE_DIR="/work/workers/$SLUG"

echo "Iniciando ZAP + Faraday e abrindo shell no container (TARGET=$TARGET)..."
echo "Evidências: $PWD/workers/$SLUG (no container: $EVIDENCE_DIR)"
echo "Faraday: http://127.0.0.1:5985 (usuário: faraday, senha: docker compose logs faraday-server | grep 'Admin password')"
docker compose up -d zap faraday-server faraday-worker faraday-beat
exec docker compose run --rm tools
