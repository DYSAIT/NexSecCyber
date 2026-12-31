---
layout: default
---

# Resultados

Evidências ficam em `workers/<projeto>/`, um diretório por alvo (host/IP do `TARGET`):

```text
workers/
  exemplo.test/
```

`./start.sh` (após confirmação `Yes/No` de autorização) cria `workers/<host-do-alvo>`, exporta `EVIDENCE_DIR=/work/workers/<host>` e copia o template de `templates/projeto/`.

Cada execução registra o aceite em `workers/<alvo>/.aceite-autorizacao.log`:

```text
2026-12-30T12:00:00Z | alvo=https://exemplo.test | operador=usuario | confirmacao=Yes
```

A pasta `workers/` é ignorada pelo Git; guarde o documento de autorização (ver `docs/autorizacao-modelo.md`) junto às evidências.

Ferramentas ficam dentro do container (instaladas pelo `Dockerfile`), não na raiz do projeto.
