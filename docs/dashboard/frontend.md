# Dashboard — Frontend (React/Vite)

Frontend single-page do dashboard: React 19 + Vite 7, CSS vanilla (sem framework de UI) e Quill 2 para anotações. O build gera `dashboard/web/dist`, embutido no binário Go via `go:embed`.

## Arquivos

| Arquivo | Responsabilidade |
|---|---|
| `dashboard/web/src/main.jsx` | bootstrap do React; importa CSS do Quill e `styles.css` |
| `dashboard/web/src/App.jsx` | telas, estado, filtros, polling e composição dos componentes |
| `dashboard/web/src/components/` | `Login`, `FileModal`, `NoteModal`, `FileGroups`, `Spark`, `FindingDescription`, `AccessTags` |
| `dashboard/web/src/utils.js` | formatação, Markdown, syntax highlighting, sanitização, tags de acessibilidade e `readStored` (localStorage) |
| `dashboard/web/src/styles.css` | tokens, temas claro/dark, layout e componentes |
| `dashboard/web/vite.config.js` | build em `dist` e proxy `/api` + `/file` para `127.0.0.1:8787` no dev |
| `dashboard/web/package.json` | versões fixas: `react`/`react-dom` 19.3.1, `quill` 2.0.2, `vite` 7.3.8, `@vitejs/plugin-react` 5.2.0 |

## Estrutura de componentes

```text
App
├─ Login                       (sem sessão)
├─ Rail + Topbar               (navegação, busca, filtros, tema, logout)
├─ Overview
│  ├─ Aba Vulnerabilidades
│  │  ├─ lista de findings
│  │  └─ Detail
│  │     ├─ FindingDescription / AccessTags
│  │     └─ Histórico
│  └─ Aba Evidências
│     └─ FileGroups
├─ Sidebar (Resumo, Arquivos, Severidade, Progresso, Atividade/Spark)
├─ FileModal                   (preview de arquivo)
└─ NoteModal                   (editor Quill 2)
```

## Estado e persistência

O estado principal fica em `App` (`useState`/`useMemo`/`useCallback`); não há store externo.

| Estado | Função |
|---|---|
| `authed` | resultado de `GET /api/session`: `null` carregando, `false` login, `true` app |
| `data` / `dataRef` | resposta de `/api/data`; `lastRawRef` evita re-render quando o JSON não mudou |
| `live` | horário do último auto-sync exibido na pill |
| `loadError` | erro de rede/HTTP com botão **Tentar novamente** |
| `search`, `project`, `status`, `category`, `sevFilter` | filtros globais |
| `tab` | `findings` ou `files` |
| `selected` | ID do achado selecionado |
| `openMap` | estado aberto/fechado dos grupos de evidências |
| `railOpen`, `theme`, `activityOpen` | preferências de layout/tema |
| `fileModal`, `noteModal` | modais abertos (arquivo ou anotação) |

Preferências e filtros são persistidos em `localStorage`: `search`, `worker`, `status`, `category`, `tab`, `selected`, `sevFilter`, `openMap`, `railOpen`, `theme`, `activityOpen`. Leitura/escrita usam fallback silencioso se o storage estiver indisponível.

## Dados e filtros

- `GET /api/data` retorna `projects`, `findings`, `files`, `history` e `statuses`.
- Polling: a cada 3 s, apenas com a aba visível (`document.hidden`); compara o corpo bruto com `lastRawRef` e só atualiza o estado se mudou.
- `401` em qualquer poll derruba para a tela de login.
- Filtros combinam worker, busca textual (título, descrição, CWE, projeto e `#number` em findings; relpath/projeto em arquivos), status, categoria de arquivo e severidade (chips do Resumo).
  - Busca exata por número: `#31` (regex `^#\d+$`) compara `finding.number === 31`, sem casar com texto de outros achados.
- O `#` exibido na lista/detalhe é `finding.number` (numeração global sequencial `1..N` entre todos os workers, calculada no backend); `finding.id` continua sendo a PK interna usada em `selected`, status e histórico.
- `GET /api/findings/<number>` retorna o achado pelo número exibido (`404` se não existir).
- Findings são ordenados por severidade (`critical`, `high`, `medium`, `low`, `info`) e depois por `id` interno.
- Sem seleção válida, o detalhe abre no crítico ou no primeiro finding da lista.
- `syncWorkers` no backend é a fonte da verdade; o frontend não altera `workers/`, apenas consome a API.
- Aba **Evidências** usa um único contêiner de scroll (`.files-panel` sem rolagem; `.files` com `overflow:auto`), com a toolbar sempre visível.
- Aba **Evidências**: agrupada primeiro por worker (seção com total de arquivos e tamanho), depois por ferramenta (`toolLabel`); dentro do grupo, arquivos ordenados por tipo (`kind`) e depois naturalmente pelo caminho. Barra superior mostra total de arquivos/tamanho e botões **Expandir tudo** / **Recolher tudo** (`fileGroupKeys` + `openMap`). Evidências vinculadas a achados mostram `↳ #<número>`. Cada arquivo tem ícone SVG conforme o tipo (`kind`: imagem, PDF/relatório, JSON/XML/HTML, banco, saída/log, genérico), herdando a cor do tema e destacado no hover. O título do card alterna entre **Vulnerabilidades** e **Evidências** conforme a aba.

## Fluxos de UI

1. **Login:** `POST /api/login` com `{username, password}`; erro exibido em `role="alert"`; sucesso recarrega `/api/data`.
2. **Troca de status:** botões do detalhe chamam `POST /api/findings/<id>/status` e recarregam com `load(true)`.
3. **Nova anotação (`+` no Histórico):** abre `NoteModal` com Quill 2; salva HTML semântico sanitizado via `POST /api/findings/<id>/status` com `note_only: true`, preservando o status atual.
4. **Editar/excluir anotação:** edição via `POST /api/history/<id>`; exclusão com `confirm` + `DELETE /api/history/<id>`.
5. **Target Workers:** `TargetsModal` gerencia os alvos globais (`GET/POST /api/targets*`), com estado em `targetsData`, polling de 5 s e opção **Nenhum**; abrir/fechar pelo item **Target Workers** no rail.
6. **Evidências:** `FileGroups` agrupa por worker e, dentro dele, por `fileTool` (`Documentos do projeto`, `Evidências manuais`, `Ferramenta: <nome>`, `Relatórios`); ordena por tipo (`kind`) e caminho; clique abre `FileModal`; Ctrl/Cmd/Shift/botão do meio abre em nova aba.
6. **Preview:** Markdown renderizado localmente; JSON/JSONL indentados; código com highlighting próprio; imagens e PDFs em viewer; demais extensões como texto; HTML é exibido como texto (escapado).
7. **Atalhos:** `Esc` fecha `NoteModal`/`FileModal`; `Ctrl/Cmd+Enter` e `Ctrl/Cmd+S` salvam anotação; clique fora não fecha modais.

## Detalhes técnicos

### Acessibilidade e descrição do achado

- `FindingDescription` separa `ACESSIBILIDADE [tags]: ...` e `DETALHE: ...` no campo `description`.
- `AccessTags` converte as tags em badges suaves somente no detalhe; cores e labels vêm de `ACCESS_TAG` em `utils.js`.
- `renderNote` exibe HTML sanitizado (`sanitizeNoteHtml`) ou Markdown legado; `noteToEditorHtml` reabre anotações no Quill.
- `NoteModal` (e o CSS/JS do Quill) é carregado sob demanda via `React.lazy` + `Suspense`.
- Whitelist de tags/atributos em `NOTE_TAGS`; links permitidos só `http(s)`, `mailto` ou `/`, com `target="_blank"` e `rel="noopener"`.

### Renderização de arquivos (`utils.js`)

- `renderMarkdown` cobre títulos, listas, tabelas, blocos de código, links, negrito/itálico e inline code, escapando HTML antes.
- `highlight` usa mapa `EXT_LANG` (py, js/ts/jsx/tsx, sh, json/jsonl, html/xml/svg, css, sql, php, c/cpp, java, go, rs, rb, yml/yaml/toml/ini) e tokens CSS `.tok-*`.
- `formatText` formata JSON/JSONL; `langForExt` decide a linguagem.
- `fmtTime` formata `changed_at` em `pt-BR` no fuso `America/Sao_Paulo`; `size` formata B/KB/MB; `fileLink` monta `/file?project=...&path=...` com `encodeURIComponent`.

## Desenvolvimento e build

```bash
cd dashboard/web
npm ci
npm run dev      # Vite com proxy /api e /file para 127.0.0.1:8787
npm run build    # gera dashboard/web/dist
```

Para desenvolvimento local, rode o backend Go em outro terminal com `DASHBOARD_PASSWORD=... go run .` (e `--workers`/`--db` se necessário). O `npm run dev` aponta `/api` e `/file` para `http://127.0.0.1:8787`.

## Manutenção

- Componentes de UI extraídos ficam em `dashboard/web/src/components/`; `App.jsx` mantém estado, filtros, polling e composição das telas. Helpers puros e `readStored` vão para `utils.js`.
- Dependências do frontend são pinadas com versão exata em `package.json` (sem `^`); atualizações passam pelo `package-lock.json` e pelo CI (`npm ci`).
- Parser de `findings.json`/`RELATORIO.md` e sync têm testes de borda em `dashboard/main_test.go` (`TestParseFindingsJSONEdges`, `TestParseFindingsMarkdownEdges`).
- Estilos seguem os tokens de `styles.css` (sem cores hardcoded fora de tokens/badges temáticos); regras novas devem cobrir `:root[data-theme="dark"]` quando aplicável.
- Alterações no frontend exigem rebuild do container (`docker compose up -d --build dashboard`) ou `npm run build` antes de `go run`/`go build`.
- Contexto visual e tokens: [Design system](design-system.md). Contrato da API: [API e sincronização](api.md).
