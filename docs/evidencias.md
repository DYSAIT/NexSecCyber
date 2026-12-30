# Evidências — padrão de organização

Estrutura simples, sem subpasta de tema:

```
workers/<projeto>/
  findings.json           # achados (docs/findings.schema.json)
  RELATORIO.md            # relatório principal
  CORRECOES.md            # recomendações de correção (opcional)
  reports/<nome>.md       # relatórios parciais, provas e resumos
  evidence/
    manual/*              # curl, browser, payloads, testes manuais
    <ferramenta>/*        # saída bruta da ferramenta (nuclei, ffuf, sqlmap...)
```

## Regras

- Pastas: só `evidence/<ferramenta>/`, `evidence/manual/` e `reports/`; nada de subpasta por etapa/tema.
- Contexto vai no **nome do arquivo** quando necessário:
  - repetição da mesma ferramenta: sufixo de contexto, ex.: `dalfox.txt` e `dalfox-revalidacao.txt`
  - casos específicos: prefixo/descritor, ex.: `sqlmap_salvar_texto_folha.log`, `api_versao.hdr`
  - relatórios parciais com nome repetido: `RESUMO-revalidacao.md`
- Saída de ferramenta mantém extensão gerada (`*.out`, `*.err`, `*.rc`, `*.txt`, `*.json`, `*.jsonl`); sessões com pasta própria do alvo ficam em `evidence/<ferramenta>/<alvo>/`.
- Evidência manual fica em `evidence/manual/` com nome `snake_case` descritivo (ex.: `login_conta1.hdr`, `cookies_conta1.txt`).
- `findings.json` referencia evidências por relpath a partir da raiz do projeto (ex.: `evidence/nuclei/nuclei.jsonl`), nunca caminho absoluto.
- Dashboard indexa `workers/` automaticamente; cada arquivo é categorizado pelo caminho (`evidence/<ferramenta>/` → ferramenta, `evidence/manual/` → evidências manuais, `reports/` → relatórios, raiz → documentos do projeto).

## `findings.json` — exemplo

```json
[
  {
    "id": "xss-login",
    "title": "Título objetivo do achado",
    "severity": "medium",
    "status": "open",
    "cwe": "CWE-79",
    "cvss": 6.1,
    "description": "O que foi observado, onde e impacto.",
    "resolution": "Como corrigir.",
    "status_note": "Nota da última validação.",
    "evidence": [
      "evidence/manual/api_versao.hdr",
      "reports/RESUMO-recon.md"
    ]
  }
]
```

- `id` é opcional e recomendado: use um identificador curto e estável (ex.: `xss-login`). Editar o `title` mantém status, notas e histórico enquanto o `id` não mudar. Sem `id`, a chave é derivada do título. Achados removidos do arquivo são arquivados no banco, não apagados.
- `findings.json` vazio (`[]`) faz o dashboard ler `RELATORIO.md` como fallback.

## Template e novo projeto

Template em `templates/projeto/` (`RELATORIO.md`, `CORRECOES.md`, `findings.json`). O `start.sh` copia arquivos que faltam ao criar `workers/<slug>/`; cópia manual:

```bash
cp -rn templates/projeto/. workers/<projeto>/
```
