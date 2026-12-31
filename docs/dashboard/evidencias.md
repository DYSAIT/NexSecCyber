# Evidências — padrão de organização

Estrutura simples, um diretório por alvo em `workers/<projeto>/`.

```text
workers/<projeto>/
  findings.json           # achados (docs/findings.schema.json)
  RELATORIO.md            # relatório principal
  CORRECOES.md            # recomendações de correção (opcional)
  reports/<nome>.md       # relatórios parciais, provas e resumos
  evidence/
    manual/*              # curl, browser, payloads, testes manuais
    <ferramenta>/*        # saída bruta da ferramenta
```

## Regras

- Pastas permitidas: `evidence/<ferramenta>/`, `evidence/manual/` e `reports/`; sem subpastas por etapa/tema.
- Contexto no nome do arquivo quando necessário (`dalfox-revalidacao.txt`, `sqlmap_salvar_texto_folha.log`, `RESUMO-revalidacao.md`).
- Saída de ferramenta mantém a extensão original (`*.out`, `*.err`, `*.rc`, `*.txt`, `*.json`, `*.jsonl`); sessões com pasta própria do alvo ficam em `evidence/<ferramenta>/<alvo>/`.
- Evidência manual em `evidence/manual/`, com nome `snake_case` descritivo (`login_conta1.hdr`, `cookies_conta1.txt`).
- `findings.json` referencia evidências por relpath a partir da raiz do projeto (ex.: `evidence/nuclei/nuclei.jsonl`), nunca caminho absoluto.
- O dashboard indexa `workers/` automaticamente e categoriza pelo caminho (`evidence/<ferramenta>/` → ferramenta, `evidence/manual/` → manual, `reports/` → relatórios, raiz → documentos do projeto).
- Na aba **Evidências**, os arquivos são agrupados primeiro por worker (cabeçalho com contagem e tamanho total) e depois por ferramenta, ordenados por tipo (`kind`) e caminho; a barra superior resume o total e permite **Expandir tudo** / **Recolher tudo**. Arquivos vinculados a achados exibem `↳ #<número>` do achado. Cada linha traz um ícone SVG de acordo com o tipo (`kind`) do arquivo (imagem, PDF/relatório, JSON/XML/HTML, banco, saída/log ou genérico).

## Acessibilidade dos achados (tags no dashboard)

Classificação no início de `description`, antes de `DETALHE:`:

```text
ACESSIBILIDADE [web-parcial][scanner-nao][fonte-dep]: texto explicativo.

DETALHE: causa raiz, arquivos e impacto.
```

- Tags canônicas: `web-sem-auth`, `web-auth`, `web-parcial`, `web-dificil`, `scanner-ok`, `scanner-parcial`, `scanner-nao`, `fonte-dep`, `fonte-conf`, `so-fonte`, `git-history`, `infra`.
- O dashboard exibe as tags como badges suaves apenas no detalhe do achado; `ACESSIBILIDADE` vira bloco destacado e `DETALHE` uma seção separada.
- Sem campo novo no schema: a convenção usa `description`, preservando `docs/findings.schema.json`.
- Exemplo aplicado: `workers/eadapp.senairs.org.br/findings.json` e relatório consolidado em `workers/eadapp.senairs.org.br/reports/acessibilidade-achados-2026-12-31.md`.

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

- `id` é opcional e recomendado: identificador curto e estável. Editar o `title` mantém status, notas e histórico enquanto o `id` não mudar; sem `id`, a chave deriva do título.
- Achados removidos do arquivo são arquivados no banco, não apagados.
- `findings.json` vazio (`[]`) faz o dashboard ler `RELATORIO.md` como fallback.

## Template e novo projeto

Template em `templates/projeto/` (`RELATORIO.md`, `CORRECOES.md`, `findings.json`). O `start.sh` copia arquivos que faltam; cópia manual:

```bash
cp -rn templates/projeto/. workers/<projeto>/
```
