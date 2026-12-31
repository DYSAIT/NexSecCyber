# Resultados (workers)

Evidências ficam em `workers/<projeto>/`, um diretório por alvo (host/IP do `TARGET`):

```text
workers/
  exemplo.test/
```

`./start.sh` (após confirmação `Yes`) cria `workers/<host-do-alvo>`, exporta `EVIDENCE_DIR=/work/workers/<host>` e copia `templates/projeto/`.

Cada execução registra o aceite em `workers/<alvo>/.aceite-autorizacao.log`:

```text
2026-12-30T12:00:00Z | alvo=https://exemplo.test | operador=usuario | confirmacao=Yes
```

`workers/` é ignorada pelo Git; guarde o documento de autorização (ver [`autorizacao-modelo.md`](../legal/autorizacao-modelo.md)) junto às evidências.

Ferramentas ficam dentro do container (instaladas pelo `Dockerfile`), não na raiz do projeto.
