# shellcheck shell=bash
_refresh_nexsec_target() {
  active=""
  if [ -f /work/targets/targets.json ]; then
    active=$(jq -r '.active // empty' /work/targets/targets.json 2>/dev/null || true)
  fi
  if [ -z "$active" ]; then
    if [ "${_NEXSEC_TARGET_WARNED:-}" != "1" ]; then
      echo "[ERRO] Nenhum Target Worker ativo. Cadastre ou selecione um alvo já cadastrado e clique em Ativar no dashboard (Target Workers)." >&2
      _NEXSEC_TARGET_WARNED=1
    fi
    unset TARGET EVIDENCE_DIR
    return 0
  fi
  _NEXSEC_TARGET_WARNED=0
  export TARGET="$active"
  host=$(printf '%s' "$active" | sed -E 's#^[a-zA-Z][a-zA-Z0-9+.-]*://##; s#/.*$##; s#:[0-9]+$##')
  slug=$(printf '%s' "$host" | tr -c 'A-Za-z0-9._-' '_')
  export EVIDENCE_DIR="/work/workers/$slug"
}

_refresh_nexsec_target

if [ "${PROMPT_COMMAND:-}" = "PROMPT_COMMAND=echo" ]; then
  PROMPT_COMMAND="_refresh_nexsec_target; echo"
else
  case ";${PROMPT_COMMAND:-};" in
    *";_refresh_nexsec_target;"*) ;;
    *) PROMPT_COMMAND="_refresh_nexsec_target${PROMPT_COMMAND:+; $PROMPT_COMMAND}" ;;
  esac
fi
