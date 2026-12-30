# Dashboard local (SQLite)

Dashboard próprio, simples e local, lendo `workers/<projeto>/` direto via SQLite (sem DB externo). UI full screen; design system em `docs/design-system.md`.

## Rodar

Em container (recomendado, sobe junto com o lab):

```bash
docker compose up -d dashboard    # http://127.0.0.1:8787
```

Container `dashboard` usa `python:3.12-alpine`, monta `./dashboard` e `./workers` como leitura (`:ro`) e persiste o SQLite no volume `dashboard_data` (`/data/workers.db`). Porta publicada só em `127.0.0.1`.

Local (sem container):

```bash
python3 dashboard/app.py          # http://127.0.0.1:8787 (db em dashboard/workers.db)
```

`--host`, `--port`, `--workers`, `--db` opcionais.

## UI

- Terminologia visível: **Vulnerabilidades** (nomes internos/API continuam `findings`).
- Sidebar esquerda (**NexSecCyber**): logo PNG (`/logo.png`), nome do projeto, botão open/close flutuando sobre a linha divisória (`#railToggle`; estado em `localStorage`), navegação apenas **Vulnerabilidades** (`#navFindings`) e **Evidências** (`#navFiles`), sincronizada com as abas; sem botão de sincronizar.
- Topo: busca, seletor de worker centralizado/destacado (`Todos os workers`), status, categoria (só em Evidências), auto-sync.
- Principal: card **Vulnerabilidades/Evidências** ocupando até o rodapé; lista e detalhe rolam internamente; detalhe ocupa ~60%.
- Lateral (260px, mesma altura do grid): **Resumo** (abertos + severidades), **Arquivos** (total + chips de tipos), **Severidade**, **Progresso**, **Atividade** (recolhível, aberta por padrão).
- Aba **Evidências** (botão com ícone de pasta): grupos recolhíveis por categoria (`Documentos do projeto`, `Evidências manuais`, `Ferramenta: <nome>`, `Relatórios`), filtro por categoria; estado dos grupos preservado entre refreshs.
- Aba **Vulnerabilidades** (botão com ícone de escudo): lista de achados + painel de detalhe.
- Clique em evidência abre **modal interno** com Markdown renderizado, JSON/JSONL indentado, código-fonte com highlighting leve por extensão (mapa `EXT_LANG`, tokens `tok-*`), texto em `<pre>` escuro, imagem/PDF em viewer; também tem “Abrir em nova aba”. Fecha só por botão ou Esc (clique fora não fecha).
- Troca de status pelo detalhe (`open`, `closed`, `re-opened`, `risk-accepted`). Botão `+` ao lado de **Histórico** abre modal **Nova anotação** compacto (`min(760px,92vw)`, editor Quill `min(42vh,340px)`, botão `X` no topo direito, `Cancelar`/`Registrar` no rodapé) com editor WYSIWYG **Quill 2** (self-hosted em `dashboard/vendor/quill/`, sem CDN): toolbar com títulos, negrito/itálico/sublinhado, listas, citação, código, link e limpar; Ctrl/Cmd+Enter/S salva, Esc fecha; `Editar` reabre preenchido; `Excluir` remove entrada (`confirm` + `DELETE /api/history/<id>`); anotações salvas como HTML sanitizado e exibidas no histórico (anotações antigas em Markdown continuam suportadas); trocar status sem anotação preserva a última anotação.
- Auto-refresh de 3s só re-renderiza quando `/api/data` muda.

## Sync automático

`sync_workers()` (`dashboard/workers_db.py`) varre `workers/` e registra no SQLite:

- `projects` — um por pasta em `workers/`
- `findings` — achados de `findings.json` (padrão, ver `docs/findings.schema.json`) ou fallback de `RELATORIO.md` (`## Achados`, `### <severidade> — <título>`), com severidade, CWE/CVSS, resolução e status inicial; re-sync remove findings que sumiram da fonte
- `files` — todas evidências (relpath, tipo, tamanho, mtime, sha256), ligando `evidence` do JSON (ou arquivo citado na descrição) ao finding
- `finding_history` — histórico de mudanças de status

Ordem de leitura por projeto: `findings.json` → `RELATORIO.md`. Re-sync preserva status manual; status/anotação do JSON valem só ao criar o finding. Arquivos apagados são removidos do banco.

Sync automático: thread `watch_workers` em `app.py` varre `workers/` a cada 2s e sincroniza quando aparece projeto/arquivo novo ou mudança; UI atualiza a cada 3s. `POST /api/sync` força manualmente (sem botão na UI).

## Padrão de evidências

Estrutura e regras em `docs/evidencias.md` (template em `templates/projeto/`, copiado pelo `start.sh`):

```
workers/<projeto>/
  findings.json  RELATORIO.md  CORRECOES.md
  reports/<nome>.md
  evidence/<ferramenta>/* | evidence/manual/*
```

Cada arquivo recebe `tool` derivado do caminho no `/api/data`: `evidence/<tool>/...` → nome da ferramenta; `evidence/manual/...` → `manual`; `reports/...` → `reports`; raiz → `project`.

## Status

`open`, `closed`, `re-opened`, `risk-accepted` (aceita aliases `close`, `re-open`, `risk-acepto`).

CLI:

```bash
python3 dashboard/workers_db.py sync
python3 dashboard/workers_db.py findings [--project X] [--status open]
python3 dashboard/workers_db.py status 3 closed --note "corrigido"
```

Teste: `python3 dashboard/test_workers_db.py`.

## Endpoints

- `GET /` — UI (vulnerabilidades, arquivos, evidências, troca de status)
- `GET /logo.png` — logo do sidebar (`dashboard/logo.png`, `image/png`)
- `GET /vendor/<path>` — assets estáticos self-hosted (Quill; path validado dentro de `dashboard/vendor/`)
- `GET /api/data` — JSON com `projects`, `findings`, `files`, `history`, `statuses` (faz sync);
  - `files[]`: `id`, `project_id`, `project`, `relpath`, `kind`, `size`, `mtime`, `finding_id`, `sha256`, `tool`
  - `history[]`: `id`, `finding_id`, `from_status`, `to_status`, `note`, `changed_at` (ISO UTC, mais recente primeiro; exibido em `pt-BR` no fuso `America/Sao_Paulo` como `dd/mm/aaaa hh:mm`)
- `POST /api/findings/<id>/status` — `{"status":"closed","note":"..."}`
- `POST /api/sync` — força sync
- `POST /api/history/<id>` — `{"note":"..."}` edita a anotação do histórico
- `DELETE /api/history/<id>` — exclui entrada do histórico
- `GET /file?project=<p>&path=<relpath>` — abre/baixa evidência (path validado dentro de `workers/<p>`); textos `.hdr/.body/.txt/.log/.jsonl/.out/.err/.rc/.md` servidos como `text/plain; charset=utf-8` (preview legível)
