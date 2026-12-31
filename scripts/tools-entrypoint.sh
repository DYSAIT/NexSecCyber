#!/bin/sh
set -e

targets_file=/work/targets/targets.json
active=""
if [ -f "$targets_file" ]; then
  active=$(jq -r '.active // empty' "$targets_file" 2>/dev/null || true)
fi

if [ -z "$active" ]; then
  echo "[ERRO] Nenhum Target Worker ativo. Cadastre ou selecione um alvo já cadastrado e clique em Ativar no dashboard (Target Workers)." >&2
  exit 1
fi

export TARGET="$active"
host=$(printf '%s' "$active" | sed -E 's#^[a-zA-Z][a-zA-Z0-9+.-]*://##; s#/.*$##; s#:[0-9]+$##')
slug=$(printf '%s' "$host" | tr -c 'A-Za-z0-9._-' '_')
export EVIDENCE_DIR="/work/workers/$slug"

exec "$@"
