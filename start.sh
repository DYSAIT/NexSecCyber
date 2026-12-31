#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

cat <<'EOF'
[AVISO] NexSecCyber destina-se apenas a testes em alvos autorizados.
O autor e a DYSAIT não se responsabilizam por uso indevido ou ilegal.
Ao prosseguir, você declara possuir autorização formal para testar o alvo.
EOF

[ -f .env ] || { echo "Arquivo .env não encontrado" >&2; exit 1; }
while IFS= read -r line || [[ -n "$line" ]]; do
  line="${line%$'\r'}"
  [[ -z "$line" || "$line" == \#* ]] && continue
  key="${line%%=*}"
  [[ "$line" == *=* && "$key" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || { echo "Linha inválida no .env (esperado KEY=valor)" >&2; exit 1; }
  val="${line#*=}"
  if [[ ${#val} -ge 2 ]]; then
    case "$val" in
      \"*\") val="${val:1:${#val}-2}" ;;
      \'*\') val="${val:1:${#val}-2}" ;;
    esac
  fi
  export "$key=$val"
done < .env
TARGETS_DIR="$PWD/targets"
TARGETS_FILE="$TARGETS_DIR/targets.json"
mkdir -p "$TARGETS_DIR"
export TARGETS_GID="${TARGETS_GID:-$(id -g)}"
chmod 0770 "$TARGETS_DIR" 2>/dev/null || true

save_target() {
  python3 - "$TARGETS_FILE" "$1" <<'PY'
import json, os, sys
path, url = sys.argv[1], sys.argv[2]
try:
    with open(path, encoding="utf-8") as f:
        data = json.load(f)
except (FileNotFoundError, ValueError):
    data = {}
targets = [t for t in data.get("targets", []) if isinstance(t, str)]
if url not in targets:
    targets.append(url)
tmp = path + ".tmp"
with open(tmp, "w", encoding="utf-8") as f:
    json.dump({"active": url, "targets": targets}, f, indent=2)
    f.write("\n")
os.replace(tmp, path)
PY
}

read_active_target() {
  [ -f "$TARGETS_FILE" ] || return 0
  python3 - "$TARGETS_FILE" <<'PY'
import json, sys
try:
    with open(sys.argv[1], encoding="utf-8") as f:
        active = json.load(f).get("active", "")
    if isinstance(active, str):
        print(active)
except (OSError, ValueError):
    pass
PY
}

if [ -n "${1:-}" ]; then
  TARGET="$1"
  save_target "$TARGET"
else
  TARGET=$(read_active_target)
  [ -n "$TARGET" ] || {
    echo "[ERRO] Nenhum Target Worker ativo. Cadastre ou selecione um alvo já cadastrado e clique em Ativar no dashboard (Target Workers), ou rode ./start.sh <URL>." >&2
    exit 1
  }
fi
export TARGET

read -r -p "Você possui autorização formal para testar o alvo? [Yes/No]: " answer || answer=""
if [[ ! "$answer" =~ ^[Yy][Ee][Ss]$ ]]; then
  echo "Execução cancelada." >&2
  exit 1
fi
[ -n "${DASHBOARD_PASSWORD:-}" ] || { echo "DASHBOARD_PASSWORD não definido no .env" >&2; exit 1; }
[ -n "${ZAP_API_KEY:-}" ] || { echo "ZAP_API_KEY não definido no .env" >&2; exit 1; }

HOST=$(printf '%s' "$TARGET" | sed -E 's#^[a-zA-Z][a-zA-Z0-9+.-]*://##; s#/.*$##; s#:[0-9]+$##')
SLUG=$(printf '%s' "$HOST" | tr -c 'A-Za-z0-9._-' '_')
mkdir -p "$PWD/workers/$SLUG"
printf '%s | alvo=%s | operador=%s | confirmacao=Yes\n' \
  "$(date -u +%FT%TZ)" "$TARGET" "${USER:-$(id -un)}" >> "$PWD/workers/$SLUG/.aceite-autorizacao.log"
if [ -d "$PWD/templates/projeto" ]; then
  cp -rn "$PWD/templates/projeto"/. "$PWD/workers/$SLUG"/
fi

echo "[build] Buildando imagens tools + dashboard (primeira vez pode levar alguns minutos)..."
docker compose --progress=auto build tools dashboard

docker compose run --rm --no-deps -T tools chown -R "$(id -u):$(id -g)" /work/workers
export EVIDENCE_DIR="/work/workers/$SLUG"

echo "[AVISO] Uso autorizado declarado (confirmação Yes). Alvo: $TARGET"
echo "[start] Subindo ZAP + dashboard..."
echo "Evidências: $PWD/workers/$SLUG (no container: $EVIDENCE_DIR)"
echo "Dashboard: http://127.0.0.1:${DASHBOARD_PORT:-8787}"
docker compose up -d zap dashboard
echo "[tools] Abrindo shell Kali (TARGET=$TARGET)..."
exec docker compose run --rm tools
