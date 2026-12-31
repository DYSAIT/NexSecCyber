---
layout: default
---

# Design System — Pentest Dashboard

Interface **light, soft e leve** por padrão, full screen (`100vw × 100vh`), CSS vanilla sem dependências, em `dashboard/index.html`. O dashboard é um ambiente calmo de análise; o peso/hostilidade fica nas ferramentas de pentest. Tema **dark é opcional**, ativado pelo botão de tema na topbar (ícone lua/sol, ao lado de `Sair`), persistido em `localStorage` (`theme`) e aplicado em `:root[data-theme="dark"]`. Adaptação do layout modular W. ao fluxo `workers/` (vulnerabilidades/evidências).

## Tokens visuais

| Categoria | Variável CSS | Valor | Uso |
|---|---|---|---|
| Fundo da app | `--bg` | `#f2f4f7` | Fundo geral |
| Superfície janela | `--window` | `#f7f9fc` | Container principal |
| Superfície painel | `--panel` | `#ffffff` | Cartões, modais |
| Superfície recessed | `--panel2` | `#f3f6fa` | Inputs, listas, cards internos |
| Linha/borda | `--line` / `--line-strong` | `#e3e8ef` / `#cfd8e3` | Divisões sutis, hover/ênfase |
| Texto principal | `--txt` | `#26323f` | Títulos, corpo |
| Texto secundário | `--muted` | `#6b7a8c` | Metadados, eixos, labels |
| Destaque | `--accent` / `--accent2` | `#2f7d8c` / `#23687e` | Ativo, links, foco |
| Destaque suave | `--accent-soft` / `--accent-line` / `--accent-ink` | `#e9f4f5` / `#bfdde1` / `#1f5561` | Fundo/borda/texto de seleção |
| Hover / seleção | `--hover` / `--selected` | `#eef2f6` / `#e8f2f5` | Interação e item selecionado |
| Código | `--code-bg` | `#f6f8fb` | Blocos `<pre>`, editor |
| Backdrop | `--backdrop` | `rgba(15,23,42,.32)` | Fundo de modais |
| Crítico | `--critical` | `#d94848` | Severidade |
| Alto | `--high` | `#d97706` | Severidade |
| Médio | `--medium` | `#b58900` | Severidade |
| Baixo | `--low` | `#2f6fde` | Severidade |
| Info | `--info` | `#6b7a8c` | Severidade |
| Resolvido | `--ok` | `#2e9e63` | Status `closed`, dot auto-sync |
| Risco aceito | `--purple` | `#7c5cbf` | Status `risk-accepted` |

Tipografia: `system-ui`; KPIs `.big` 24–30px bold, donut 16px bold, título de card 14px 600, título de gráfico compacto 11px, labels 10–11px uppercase.

Raio: cartões `16px`, cards internos `12–14px`, inputs/botões `10px`, badges/chips `999px`.

Elevação: sombras suaves (`--shadow`, `rgba(15,23,42,.04)` em cards/topbar); ativo por borda `--accent` e fundo `--accent-soft`.

## Layout

- **Rail esquerdo** (`#rail`, fundo gradiente `#ffffff→#f1f5f9`): colapsado `96px`, aberto `212px` (`grid-template-columns` com transição `.18s`), estado persistido em `localStorage` (`railOpen`, padrão aberto).
  - Cabeçalho: logo PNG por tema (`/logo-light.png` no claro, `/logo-dark.png` no dark; cópia de `LLIGHT.png`/`LDARK.png` em `dashboard/web/public/`; `38×38`, raio 11px, `object-fit:contain`); nome **NexSecCyber** (`#railProject`, 13px/600, `ellipsis` + `title`) visível só aberto; toggle `#railToggle` (ícone painel + seta; aberto `←` recolher, colapsado `→` expandir; `26×26`, raio 8, fundo `--panel2`, borda `--line`, sombra, `z-index:5`) flutua centralizado sobre o `border-right` (`position:absolute; right:-13px; top:20px` no `.rail`).
  - Navegação: `#navFindings` (Vulnerabilidades, escudo, ativo inicial) e `#navFiles` (Evidências, pasta); botões `42×42`, raio 12, hover `--hover`, ativo `--accent-soft` + barra `--accent` (`left:-27px` colapsado, `-12px` aberto); labels `.nav-label` só no aberto. `setTab`/`syncNav` sincronizam rail e abas do card; sem botão duplicado de visão geral nem botão de sincronizar.
  - Colapsado: logo centralizado no eixo dos ícones, toggle na linha; aberto: logo à esquerda, nome flexível, toggle na linha (`header` com `padding-right:18px`).
- **Topbar** (3 colunas): busca à esquerda; seletor de worker centralizado e destacado (`#project`, borda `--accent-line`, fundo `--accent-soft`, texto `--accent-ink`); status/categoria/auto-sync à direita. `≤900px` empilha.
- **Overview** (`#overview.overview-layout`): 2 colunas no desktop (`minmax(0,1fr) 260px`):
  - **Principal** (`overview-main`): card **Vulnerabilidades/Evidências** esticando até o rodapé da viewport; lista, detalhe e aba Evidências rolam internamente (`overflow:auto`).
  - **Lateral** (`charts-side`, 260px, mesma altura do grid, `space-between`, scroll interno se necessário): **Resumo** compacto (número + “vulnerabilidades abertas” + severidades em 5 mini-cols), **Arquivos** (total + chips de tipos), **Severidade**, **Progresso** e **Atividade** (recolhível por botão de ícone; aberta por padrão).
- **Gráficos**: discretos (`.chartcard`: fundo `--panel2`, título menor/cinza); donut 72px; spark da Atividade próprio em `viewBox 260×90` / 88px de altura (sem esticar).
- **Responsividade**:
  - `≤1100px`: overview vira 1 coluna, scroll normal da página, lateral desce em 3 colunas.
  - `≤1050px`: lista e detalhe empilham (`list` com `max-height:420px`).
  - `≤900px`: topbar empilha.
  - `≤700px`: lateral dos gráficos vira 1 coluna.
  - `≤820px`: rail oculto, página rola normal (`body overflow:auto`).

## Componentes

- **Resumo**: abertos (`open` + `re-opened`) + texto curto; strip de severidades clicável (5 mini-cards, filtro).
- **Arquivos**: total de evidências + chips dos 6 tipos mais comuns (`text 48`, `json 17`...) + chip `+N tipos` com tooltip.
- **Donut Chart**: `conic-gradient` CSS + miolo `::after`; centro só com número/percentual (label no título do card: `Severidade 4 vulnerabilidade(s)`, `Progresso 0% resolvido`).
- **Activity Chart**: SVG inline 260×90, gridlines tracejadas, linha `--accent2`, área com gradiente, pontos e datas a cada 2 dias; dados de `mtime` das últimas 10 dias; botão chevron alterna `hidden`/`aria-expanded`.
- **Vulnerability Card** (`.finding`): borda esquerda pela severidade, badges severidade/status, título branco 14px, metadados em pills (projeto, CWE, CVSS, evidências); anotação não aparece no card, só no histórico do detalhe; selecionado com borda/box-shadow de destaque.
- **Detail Panel** (`.detail`): ~60% da largura (`0.8fr / 1.2fr`), card com borda esquerda na cor da severidade, badges maiores, título 18px, metadados em chips (`dmeta`), seções com divisória, descrição em `<pre>` (line-height 1.7, max-height 420px), resolução em caixa verde; status (`open`, `closed`, `re-opened`, `risk-accepted`); evidências agrupadas; seção **Histórico** no rodapé com transições de status/anotações (`.history`, `.hist-item`, `.hist-note`), mais recente primeiro; data/hora em `.hist-time` (`<time>` com `datetime` ISO original e tooltip), formatada em `pt-BR` no fuso `America/Sao_Paulo` (ex.: `2026-12-30T04:51:03+00:00` → `30/12/2026 01:51`, via `fmtTime` com fallback para o texto cru se inválido).
  - **Acessibilidade do achado** (`FindingDescription`): o prefixo `ACESSIBILIDADE [tags]: ...` do `description` renderiza um bloco `.acc-box` tingido pela primeira tag (borda lateral de 5px) com badges `.access-tags` e o texto explicativo; o restante (`DETALHE: ...`) vira rótulo `.detail-head` + `<pre>`. As tags aparecem somente no detalhe (nunca na lista). Cores dos badges em `.access-tags .t-*` (seletor com dois níveis para vencer `.access-tags .badge`): `web-sem-auth`/`scanner-ok` verde, `web-auth` azul, `web-parcial`/`scanner-parcial` âmbar, `web-dificil` laranja, `source`/`so-fonte` roxo, `git-history` rosa, `scanner-nao` vermelho, `infra` cinza-azulado; sempre com fundo pastel, borda e texto da mesma família em light e variantes escuras em `:root[data-theme="dark"]`.
  - Botão `+` (`#historyAdd`) abre modal compacto de **Nova anotação** (`#noteModal.note-box`, `min(760px,92vw)` × altura automática `max-height:88vh`; a regra `.note-box` fica após `.modal-box` para sobrepor o `80vw×80vh` do visualizador de arquivos): layout flex em coluna — cabeçalho (título + botão `X` `#noteClose` no canto direito), corpo `#noteEditor` (`min(42vh,340px)`) e rodapé `.note-foot` (`Cancelar`/`Registrar` ou `Salvar`, alinhados à direita, `padding:8px 14px`, primário com borda ciano). Fundo unificado `--panel` em cabeçalho, corpo, toolbar/editor e rodapé. Editor WYSIWYG **Quill 2** via npm (`quill`, empacotado pelo Vite): tema `snow` customizado light (`.ql-*`, botões `28×24` com hover `--hover` sem borda, ícones `--muted`), toolbar (título H2/H3, negrito, itálico, sublinhado, listas, citação, bloco de código, link, limpar). Esc fecha, Ctrl/Cmd+Enter ou Ctrl/Cmd+S salvam; vazio é ignorado; clique fora não fecha.
  - **Nova anotação** grava HTML semântico (`getSemanticHTML`) via `POST /api/findings/<id>/status` (`note_only`); `Editar` reabre via `dangerouslyPasteHTML` (`POST /api/history/<id>`); `Excluir` remove (`confirm` + `DELETE /api/history/<id>`).
  - Histórico renderiza HTML sanitizado (whitelist `NOTE_TAGS`/`sanitizeNoteHtml`: sem scripts/eventos, links só http(s)/mailto/`/` com `target=_blank rel=noopener`); anotações antigas em Markdown continuam suportadas (`renderNote`). Após salvar/editar/excluir, `load(true)` preserva scroll de lista/detalhe/arquivos (`scrollPositions`/`restoreScroll`); `status_note` do finding acompanha a anotação mais recente restante.
- **File Groups** (`.filegroup`): `<details>` por categoria (`Documentos do projeto`, `Evidências manuais`, `Ferramenta: <nome>`, `Relatórios`); estado aberto/fechado mantido em `groupOpen`; no detalhe começam abertos; nome do arquivo destacado, pasta em cinza, tipo/tamanho à direita.
- **File Modal** (`#fileModal`): `80vw × 80vh`; clique em evidência abre preview interno: Markdown renderizado (títulos/listas/código/tabelas), JSON/JSONL indentado, código-fonte com syntax highlighting leve por extensão, texto/log em `<pre>` claro suave (`--code-bg`), imagem/PDF em viewer próprio, vazio/erro com mensagem; “Abrir em nova aba”, `Fechar` e Esc (clique fora não fecha); Ctrl/Cmd/clique mantém nova aba. Conteúdo HTML de evidência é tratado como texto (escapado), sem executar scripts.
  - **Syntax highlighting** (`.modal-body pre.code`, sem dependências): mapa `EXT_LANG` cobre `py/pyw`, `js/mjs/cjs/jsx/ts/tsx`, `sh/bash/zsh`, `json/jsonl`, `html/htm`, `xml/svg`, `css`, `sql`, `php`, `c/cpp/cc/h/hpp`, `java`, `go`, `rs`, `rb`, `yml/yaml/toml/ini`.
  - **Tokens** (`.tok-*`): keyword `--purple`, string `--ok`, comentário `--muted` itálico, número `--high`, tag HTML/XML `--accent2`. Comentários por linguagem (`#`, `//`, `/* */`, `--`); HTML/XML escapa tudo e colore tags/comentários.
  - Extensões fora do mapa (`.txt`, `.log`, `.out`, `.err`, `.rc`, `.hdr`, etc.) continuam como texto puro em `<pre>`.
- **Tabs**: `#tabs.seg` com botões de ícone + descrição (escudo = `Vulnerabilidades`, pasta = `Evidências`); contêiner com padding/borda própria, botões arredondados com borda transparente e ativo com borda `--accent` (sem `box-shadow` inset cortado); na aba Evidências aparece o filtro `Todas as categorias`.
- **Badges**: severidade (`b-critical` etc.) e status (`b-open` âmbar, `b-re-opened` laranja, `b-closed` verde, `b-risk-accepted` roxo).
- **Accessibility tags** (`.access-tags .badge`, `.t-*`): chips suaves com dot `currentColor`, label sem uppercase, exibidos apenas no detalhe do achado; mapeamento canônico de `[web-*]`, `[scanner-*]`, `[fonte-*]`, `[so-fonte]`, `[git-history]` e `[infra]` conforme `docs/evidencias.md`.
- **Pill live**: dot verde + `auto-sync HH:MM:SS`.

## Interações

- Busca global + filtro de worker (`#project`) + status + categoria (arquivos) + severidade (chips) combinam em `renderOverview`/`renderContent`.
- Troca de status via `POST /api/findings/<id>/status` com anotação; recarrega forçado (`load(true)`).
- `POST /api/sync` (endpoint disponível, sem botão na UI); backend sincroniza `workers/` a cada 2s; UI consulta `/api/data` a cada 3s e só re-renderiza se o JSON mudar (`LAST_RAW`), preservando grupos abertos.
- Evidências abertas no modal interno via `/file?project=...&path=...` (modal busca texto para formatar).
- Terminologia visível: “Vulnerabilidades”; nomes internos/API mantêm `findings`.

## Acessibilidade

- Modal com `role="dialog"`, `aria-modal`, fecha com Esc/botão/fundo.
- Botão da Atividade com `aria-expanded`/`title`; selects com `aria-label` quando necessário.
- Contraste: `--txt` sobre `--panel` ok; `--muted` é discreto por design — não reduzir mais o tom.
- Sem imagens/fontes externas; funciona offline (assets embutidos no binário Go).

## Arquivos

- UI: `dashboard/web/src/App.jsx`, `dashboard/web/src/utils.js`, `dashboard/web/src/styles.css`
- API/estado: `dashboard/main.go`, `dashboard/store.go` (Go + SQLite)
- Uso: `docs/dashboard.md`
