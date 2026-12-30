# Resultados

Evidências ficam em `workers/<projeto>/`, um diretório por alvo (host/IP do `TARGET`):

```
workers/
  giftsdesing.dysait.dpdns.org/
```

`./start.sh` cria `workers/<host-do-alvo>` e exporta `EVIDENCE_DIR=/work/workers/<host>`.

Ferramentas ficam dentro do container (instaladas pelo `Dockerfile`), não na raiz do projeto.
