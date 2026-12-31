# Dashboard local (SQLite)

Dashboard próprio, simples e local, backend Go + SQLite lendo `workers/<projeto>/` (sem DB externo) e frontend React (Vite) embutido no binário. UI full screen; design system em [`docs/desenvolvimento/design-system.md`](https://github.com/DYSAIT/NexSecCyber/blob/main/docs/desenvolvimento/design-system.md).

## Rodar

Em container (recomendado, sobe junto com o lab):

```bash
docker compose up -d --build dashboard    # http://127.0.0.1:8787
```

Container `dashboard` é buildado por `dashboard/Dockerfile` (Node builda o React, Go embute `web/dist` e gera binário estático em `alpine`), monta `./workers` como leitura (`:ro`) e persiste o SQLite no volume `dashboard_data` (`/data/workers.db`). Porta publicada só em `127.0.0.1`.

Local (sem container):

```bash
cd dashboard/web && npm ci && npm run build   # gera web/dist
cd ../.. && (cd dashboard && DASHBOARD_PASSWORD=sua-senha-forte go run .)   # http://127.0.0.1:8787 (db em dashboard/workers.db)
```

`DASHBOARD_PASSWORD` é obrigatória; `DASHBOARD_USER` é opcional (padrão `admin`).

Flags opcionais: `--host`, `--port`, `--workers`, `--db`. Buildar binário: `cd dashboard && go build -o dashboard .`.

### Verificação rápida

```bash
docker compose ps dashboard
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8787/
curl -s -c /tmp/nexsec.cookie -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"sua-senha-forte"}' http://127.0.0.1:8787/api/login
curl -s -b /tmp/nexsec.cookie http://127.0.0.1:8787/api/data | jq '{projects: (.projects|length), findings: (.findings|length), files: (.files|length)}'   # requer jq
```

Resposta esperada: container `Up`, HTTP `200` e contagens coerentes com `workers/` (ex.: 2 projetos, 26 findings, 248 arquivos no estado validado em 30/12/2026).

### Solução de problemas

- `sync inicial: attempt to write a readonly database`: o container roda como UID `10001`; volume criado por versão antiga (root) fica sem escrita. O `Dockerfile` já cria `/data` com dono correto para volumes novos. Para volume existente:
  ```bash
  docker compose down dashboard
  docker volume rm nexseccyber_dashboard_data   # apaga histórico/status do SQLite; re-sync recria a partir de workers/
  docker compose up -d dashboard
  ```
  Alternativa sem apagar dados: `docker run --rm -v nexseccyber_dashboard_data:/data alpine chown -R 10001:10001 /data`.
- `dashboard/web/dist` ausente no build local: rode `cd dashboard/web && npm ci && npm run build` antes de `go run .`/`go build`.
- Tela de login retorna `usuário ou senha inválidos`: confira `DASHBOARD_USER`/`DASHBOARD_PASSWORD` e recrie o container após alterar o `.env` (`docker compose up -d --force-recreate dashboard`).
- Dashboard não carrega após login: falhas em `/api/data` exibem mensagem de erro com botão **Tentar novamente** (e o auto-sync de 3 s continua tentando); confira no DevTools se `/api/data` retorna `200` (sessão válida) ou `401` (sessão expirada/container reiniciado).
- Alterações em `dashboard/Dockerfile`, `web/` ou Go exigem rebuild: `docker compose up -d --build dashboard`. O `start.sh` executa `docker compose --progress=auto build tools dashboard` antes de subir, então sempre rebuilda dashboard e ferramentas com progresso visível.

## UI

- Terminologia visível: **Vulnerabilidades** (nomes internos/API continuam `findings`).
- Sidebar esquerda (**NexSecCyber**): logo PNG conforme tema (`/logo-light.png` ou `/logo-dark.png`), nome do projeto, botão open/close flutuando sobre a linha divisória (`#railToggle`; estado em `localStorage`), navegação apenas **Vulnerabilidades** (`#navFindings`) e **Evidências** (`#navFiles`), sincronizada com as abas; sem botão de sincronizar.
- Topo: busca, seletor de worker centralizado/destacado (`Todos os workers`), status, categoria (só em Evidências), auto-sync.
- Principal: card **Vulnerabilidades/Evidências** ocupando até o rodapé; lista e detalhe rolam internamente; detalhe ocupa ~60%.
- Lateral (260px, mesma altura do grid): **Resumo** (abertos + severidades), **Arquivos** (total + chips de tipos), **Severidade**, **Progresso**, **Atividade** (recolhível, aberta por padrão).
- Aba **Evidências** (botão com ícone de pasta): grupos recolhíveis por categoria (`Documentos do projeto`, `Evidências manuais`, `Ferramenta: <nome>`, `Relatórios`), filtro por categoria; estado dos grupos preservado entre refreshs.
- Aba **Vulnerabilidades** (botão com ícone de escudo): lista de achados + painel de detalhe.
- Clique em evidência abre **modal interno** com Markdown renderizado, JSON/JSONL indentado, código-fonte com highlighting leve por extensão (mapa `EXT_LANG`, tokens `tok-*`), texto em `<pre>` claro suave (`--code-bg`), imagem/PDF em viewer; também tem “Abrir em nova aba”. Fecha só por botão ou Esc (clique fora não fecha).
- Troca de status pelo detalhe (`open`, `closed`, `re-opened`, `risk-accepted`). Botão `+` ao lado de **Histórico** abre modal **Nova anotação** compacto (`min(760px,92vw)`, editor Quill `min(42vh,340px)`, botão `X` no topo direito, `Cancelar`/`Registrar` no rodapé) com editor WYSIWYG **Quill 2** (pacote npm `quill`, empacotado pelo Vite, sem CDN): toolbar com títulos, negrito/itálico/sublinhado, listas, citação, código, link e limpar; Ctrl/Cmd+Enter/S salva, Esc fecha; `Editar` reabre preenchido; `Excluir` remove entrada (`confirm` + `DELETE /api/history/<id>`); anotações salvas como HTML sanitizado e exibidas no histórico (anotações antigas em Markdown continuam suportadas); trocar status sem anotação preserva a última anotação.
- Auto-refresh de 3s só re-renderiza quando `/api/data` muda.
- Botão de tema na topbar alterna entre tema claro (padrão) e dark; preferência salva em `localStorage` (`theme`).

## Sync automático

`syncWorkers()` (`dashboard/store.go`) varre `workers/` e registra no SQLite:

- `projects` — um por pasta em `workers/`
- `findings` — achados de `findings.json` (ver `docs/findings.schema.json`) ou fallback de `RELATORIO.md` (`## Achados`, `### <severidade> — <título>`), com severidade (aceita `Alta`/`Média`/`Baixa`/`Crítica` e inglês), CWE/CVSS (score real, sem confundir versão), resolução e status inicial; achados que somem da fonte são arquivados (`archived=1`) e voltam com o mesmo ID/status se reaparecerem
- `files` — todas evidências (relpath, tipo, tamanho, mtime, sha256), ligando `evidence` do JSON (ou arquivo citado na descrição) ao finding; symlinks são ignorados e o sha256 só é recalculado quando tamanho/mtime mudam
- `finding_history` — histórico de mudanças de status (exibido só para achados ativos)

Ordem de leitura por projeto: `findings.json` com achados → `RELATORIO.md` (também quando o JSON está vazio) → `findings.json` vazio. Use o campo opcional `id` no JSON para manter status/notas/histórico ao editar o título; sem `id`, a chave deriva do título. Re-sync preserva status manual; status/anotação do JSON valem só ao criar o finding. Arquivos apagados são removidos do banco. Projeto com JSON inválido é logado e ignorado sem afetar os demais; o boot não aborta por erro de sync.

Sync automático: goroutine `watchWorkers` em `dashboard/main.go` varre `workers/` a cada 2s e sincroniza quando aparece projeto/arquivo novo ou mudança; UI atualiza a cada 3s. `POST /api/sync` (com `Content-Type: application/json` e `{}`) força manualmente (sem botão na UI).

## Padrão de evidências

Estrutura e regras em `docs/dashboard/evidencias.md` (template em `templates/projeto/`, copiado pelo `start.sh`):

```
workers/<projeto>/
  findings.json  RELATORIO.md  CORRECOES.md
  reports/<nome>.md
  evidence/<ferramenta>/* | evidence/manual/*
```

Cada arquivo recebe `tool` derivado do caminho no `/api/data`: `evidence/<tool>/...` → nome da ferramenta; `evidence/manual/...` → `manual`; `reports/...` → `reports`; raiz → `project`.

## Status

`open`, `closed`, `re-opened`, `risk-accepted` (aceita aliases `close`, `re-open`, `risk-acepto`).

Testes (Go, sem framework):

```bash
cd dashboard && go test ./...
```

Build do frontend (React/Vite): `cd dashboard/web && npm ci && npm run build`.

## Endpoints

- `GET /` — UI React (assets em `/assets/*`, logos em `/logo-light.png` e `/logo-dark.png`)
- `GET /logo-light.png` / `GET /logo-dark.png` — logos do sidebar (`dashboard/web/public/`, `image/png`)
- `GET /api/data` — JSON com `projects`, `findings`, `files`, `history`, `statuses` (faz sync);
  - `files[]`: `id`, `project_id`, `project`, `relpath`, `kind`, `size`, `mtime`, `finding_id`, `sha256`, `tool`
  - `history[]`: `id`, `finding_id`, `from_status`, `to_status`, `note`, `changed_at` (ISO UTC, mais recente primeiro; exibido em `pt-BR` no fuso `America/Sao_Paulo` como `dd/mm/aaaa hh:mm`)
- `POST /api/findings/<id>/status` — `{"status":"closed","note":"..."}` (exige `Content-Type: application/json`)
- `POST /api/sync` — força sync
- `POST /api/history/<id>` — `{"note":"..."}` edita a anotação do histórico
- `DELETE /api/history/<id>` — exclui entrada do histórico
- `GET /file?project=<p>&path=<relpath>` — abre/baixa evidência (path validado dentro de `workers/<p>`, symlinks resolvidos); textos `.hdr/.body/.txt/.log/.jsonl/.out/.err/.rc/.md/.html/.htm/.xhtml` servidos como `text/plain; charset=utf-8` (HTML nunca executa); inclui `CSP sandbox`, `nosniff`, `X-Frame-Options: SAMEORIGIN`, `Referrer-Policy: no-referrer`

## Autenticação

- Login com `DASHBOARD_USER` (padrão `admin`) e senha `DASHBOARD_PASSWORD` (hash PBKDF2-SHA256 em memória), sessão em cookie `HttpOnly` + `SameSite=Strict` (+ `Secure` atrás de HTTPS), TTL 12 h, logout invalida a sessão.
- Bloqueio temporário de 5 min após 5 falhas por IP; endpoints `/api/*` e `/file` exigem sessão (401 sem cookie válido).
- `POST /api/login` (`{"username":"admin","password":"..."}`), `POST /api/logout`, `GET /api/session` (`{"authenticated":bool}`).
- UI: tela de login (Usuário pré-preenchido `admin` + Senha), botão **Sair** no topo. Sessões ficam em memória — reiniciar o container invalida e volta ao login.
- Detalhes completos de segurança: [`seguranca.md`](../operacao/seguranca.md#dashboard).

## Hardening

- `Host` aceito só para `localhost`/`127.0.0.1`/`::1` (ou `DASHBOARD_ALLOWED_HOSTS` separado por vírgula).
- Requisições não-GET com `Origin` de outro host são rejeitadas (403).
- Mutações exigem `Content-Type: application/json` (415), corpo limitado a 1 MB.
- Página e evidências recebem CSP restritiva; assets embutidos no binário Go (exceto `/file`).
