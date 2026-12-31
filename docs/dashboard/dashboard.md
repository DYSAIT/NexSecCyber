# Dashboard local (SQLite)

Dashboard próprio e local: backend Go + SQLite lendo `workers/<projeto>/`, frontend React (Vite) embutido no binário, sem DB externo. Design system em [`docs/desenvolvimento/design-system.md`](https://github.com/DYSAIT/NexSecCyber/blob/main/docs/desenvolvimento/design-system.md).

## Rodar

Em container (recomendado):

```bash
docker compose up -d --build dashboard    # http://127.0.0.1:8787
```

O container builda o React, embute `web/dist` no binário Go estático (`alpine`), monta `./workers` como leitura (`:ro`) e persiste o SQLite no volume `dashboard_data` (`/data/workers.db`). Porta publicada só em `127.0.0.1`.

Local (sem container):

```bash
cd dashboard/web && npm ci && npm run build
cd dashboard && DASHBOARD_PASSWORD=sua-senha-forte go run .   # http://127.0.0.1:8787
```

`DASHBOARD_PASSWORD` é obrigatória; `DASHBOARD_USER` é opcional (padrão `admin`). Flags opcionais: `--host`, `--port`, `--workers`, `--db`.

## Verificação rápida

```bash
docker compose ps dashboard
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8787/
curl -s -c /tmp/nexsec.cookie -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"sua-senha-forte"}' http://127.0.0.1:8787/api/login
curl -s -b /tmp/nexsec.cookie http://127.0.0.1:8787/api/data | jq '{projects: (.projects|length), findings: (.findings|length), files: (.files|length)}'
```

Resposta esperada: container `Up`, HTTP `200` e contagens coerentes com `workers/`.

## UI

- **Sidebar:** logo, nome do projeto, navegação em **Vulnerabilidades** e **Evidências**, recolhível.
- **Topo:** busca, seletor de worker, status/categoria, auto-sync e tema claro/escuro.
- **Vulnerabilidades:** lista de achados + detalhe com status, histórico e anotações.
- **Evidências:** grupos por categoria (`Documentos do projeto`, `Evidências manuais`, `Ferramenta: <nome>`, `Relatórios`), visualização de Markdown, JSON, código, imagem/PDF e abertura em nova aba.
- **Detalhe:** status (`open`, `closed`, `re-opened`, `risk-accepted`), histórico com anotações em editor WYSIWYG (Quill 2), salvar com Ctrl/Cmd+Enter ou S, editar/excluir anotações.
- **Auto-refresh:** 3 s, re-renderiza apenas quando `/api/data` muda.

## Sync automático

`syncWorkers()` (`dashboard/store.go`) varre `workers/` e grava no SQLite:

- `projects`: um por pasta em `workers/`.
- `findings`: de `findings.json` (schema em `docs/findings.schema.json`) ou fallback de `RELATORIO.md` (`## Achados`), com severidade, CWE/CVSS, resolução e status. Achados removidos são arquivados e voltam com o mesmo ID/status se reaparecerem.
- `files`: evidências (relpath, tipo, tamanho, mtime, sha256), vinculadas ao finding pelo campo `evidence`; symlinks ignorados e hash recalculado só quando tamanho/mtime mudam.
- `finding_history`: histórico de mudanças de status e anotações.

Ordem de leitura por projeto: `findings.json` com achados → `RELATORIO.md` (inclusive com JSON vazio) → JSON vazio. Use `id` estável no JSON para preservar status/notas ao editar o título; sem `id`, a chave deriva do título. Re-sync preserva status manual; status/anotação do JSON valem apenas na criação. JSON inválido é logado e ignorado sem afetar os demais projetos.

Sync automático por goroutine a cada 2 s (UI a cada 3 s). `POST /api/sync` com `{}` força sync manual.

## Padrão de evidências

Regras completas em [`evidencias.md`](evidencias.md):

```text
workers/<projeto>/
  findings.json  RELATORIO.md  CORRECOES.md
  reports/<nome>.md
  evidence/<ferramenta>/* | evidence/manual/*
```

## Endpoints

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/` | UI React |
| `GET` | `/logo-light.png`, `/logo-dark.png` | Logos do sidebar |
| `GET` | `/api/data` | Projetos, findings, files, history e statuses (faz sync) |
| `POST` | `/api/findings/<id>/status` | `{"status":"closed","note":"..."}` |
| `POST` | `/api/sync` | Força sincronização |
| `POST` | `/api/history/<id>` | Edita anotação do histórico |
| `DELETE` | `/api/history/<id>` | Exclui entrada do histórico |
| `GET` | `/file?project=<p>&path=<relpath>` | Abre/baixa evidência com validação de path e headers seguros |

Endpoints `/api/*` e `/file` exigem sessão (exceto login/logout/session). Detalhes de autenticação e hardening em [`seguranca.md`](../operacao/seguranca.md#dashboard).

## Testes e build

```bash
cd dashboard && go test ./...
cd dashboard/web && npm ci && npm run build
```

## Solução de problemas

- **`attempt to write a readonly database`**: volume antigo com dono root. Recrie o volume (`docker compose down dashboard && docker volume rm nexseccyber_dashboard_data && docker compose up -d dashboard`) ou ajuste o dono: `docker run --rm -v nexseccyber_dashboard_data:/data alpine chown -R 10001:10001 /data`.
- **`dashboard/web/dist` ausente**: rode `npm ci && npm run build` em `dashboard/web` antes do `go run`/`go build`.
- **Login `401` / sessão expirada**: confira `.env`, recrie o container se mudou variáveis; sessões ficam em memória.
- **Erro ao carregar `/api/data`**: verifique no DevTools se retorna `200` ou `401`; a UI mostra botão **Tentar novamente**.
- **Alterações em `web/`, Go ou `Dockerfile`**: rebuild com `docker compose up -d --build dashboard`.
