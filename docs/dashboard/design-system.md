# Dashboard — Design system

Interface **light, soft e leve** por padrão, full screen (`100vw × 100vh`), implementada em React com CSS vanilla em `dashboard/web/src/styles.css`. Tema **dark é opcional**, alternado pelo botão da topbar, persistido em `localStorage` (`theme`) e aplicado em `:root[data-theme="dark"]`.

## Tokens visuais

| Categoria | Variável CSS | Light | Dark |
|---|---|---|---|
| Fundo da app | `--bg` | `#f2f4f7` | `#0a0f14` |
| Superfície janela | `--window` | `#f7f9fc` | `#12171d` |
| Superfície painel | `--panel` | `#ffffff` | `#1a2028` |
| Superfície recessed | `--panel2` | `#f3f6fa` | `#141a21` |
| Linha/borda | `--line` / `--line-strong` | `#e3e8ef` / `#cfd8e3` | `#26303b` / `#374654` |
| Texto principal | `--txt` | `#26323f` | `#e8eef5` |
| Texto secundário | `--muted` | `#6b7a8c` | `#8b98a8` |
| Destaque | `--accent` / `--accent2` | `#2f7d8c` / `#23687e` | `#35b6d6` / `#5fd6f2` |
| Destaque suave | `--accent-soft` / `--accent-line` / `--accent-ink` | `#e9f4f5` / `#bfdde1` / `#1f5561` | `#172630` / `#23404b` / `#bfeaf5` |
| Hover / seleção | `--hover` / `--selected` | `#eef2f6` / `#e8f2f5` | `#18212a` / `#16232e` |
| Código | `--code-bg` | `#f6f8fb` | `#0b1117` |
| Backdrop | `--backdrop` | `rgba(15,23,42,.32)` | `rgba(3,7,11,.72)` |
| Severidade | `--critical` / `--high` / `--medium` / `--low` / `--info` | `#d94848` / `#d97706` / `#b58900` / `#2f6fde` / `#6b7a8c` | `#ff5c5c` / `#ff9f43` / `#ffd93d` / `#4da3ff` / `#8b98a8` |
| Status | `--open` / `--ok` / `--purple` | `#b7791f` / `#2e9e63` / `#7c5cbf` | `#ffb454` / `#6fdd8b` / `#c39bff` |

- Tipografia: `system-ui, -apple-system, "Segoe UI", sans-serif`, base 14px/1.45; títulos de card 14px/600; KPIs 24–30px; labels 10–11px uppercase.
- Raios: cartões 16px, painéis internos 12–14px, inputs/botões 10px, badges/chips 999px.
- Sem fontes/imagens externas: logos e assets ficam em `dashboard/web/public/` e são embutidos no binário.

## Layout

- **Rail esquerdo** (`.rail`): recolhido `96px` ou aberto `212px`, transição `.18s`; estado em `localStorage` (`railOpen`). Contém logo por tema (`/logo-light.png` ou `/logo-dark.png`), nome do projeto e navegação **Vulnerabilidades** / **Evidências** / **Target Workers** (abre o modal de gerenciamento de alvos com opção **Nenhum** e aviso quando não há alvo ativo); toggle flutua sobre a borda direita.
- **Topbar** (`.topbar`): busca (placeholder “Buscar #ID, título, CWE, descrição, arquivo…”; `#N` faz busca exata pelo número global), seletor de worker (`#project` com destaque ciano), filtro de status, filtro de categoria (só em Evidências), pill de auto-sync, botão de tema e **Sair**.
  - O `input` interno de `.search` zera `appearance`, `border`, `border-radius`, `box-shadow`, `margin` e `padding` e ocupa `height:100%`; só o container `.search` tem borda/fundo arredondados — evita borda interna cortando o início do texto digitado.
- **Conteúdo** (`.overview-layout`): coluna principal flexível + lateral de `260px` com Resumo, Arquivos, Severidade, Progresso e Atividade.
  - Aba **Vulnerabilidades**: lista (`0.8fr`) + detalhe (`1.2fr`), com scroll interno.
  - Aba **Evidências**: `.panel.files-panel` (`display:flex; flex-direction:column; overflow:hidden`) contém a toolbar fixa e `.files` (`flex:1; min-height:0; overflow:auto`); apenas `.files` rola, evitando scroll duplo. Dentro, seções por worker e grupos `<details>` por categoria.
- **Responsividade:** `≤1100px` lateral desce e vira grid; `≤1050px` lista/detalhe empilham; `≤1000px` topbar quebra em linhas; `≤820px` rail oculta e página rola; `≤700px` lateral vira uma coluna; `≤640px` strip de severidade em 2 colunas.

## Componentes

### Estrutura e navegação

- **Login** (`.login-card`): logo, campos Usuário/Senha, erro com `role="alert"` e botão **Entrar** desabilitado durante envio.
- **Resumo** (`.resumo`): total de abertos (`open` + `re-opened`) e strip de severidades clicável (filtra a lista).
- **Arquivos:** total de evidências e chips com os 6 tipos mais comuns + `+N tipos` com tooltip.
- **Severidade:** donut CSS (`conic-gradient`) com contagem por severidade e legenda.
- **Progresso:** donut CSS com percentual resolvido (`closed` + `risk-accepted`) e contagem por status.
- **Atividade:** SVG inline `260×90` com área/linha dos últimos 10 dias por `mtime`; cabeçalho recolhível com `aria-expanded`.
- **Tabs** (`.seg`): alternância entre Vulnerabilidades e Evidências; botões com ícone + label e estado ativo com borda `--accent`.

### Target Workers

- **Target Workers** no rail abre `TargetsModal`: campo URL + **Adicionar**, lista com **Ativar**/**Remover**, item **Nenhum** e alerta `role="alert"` quando `active` está vazio.
- Modal usa `.modal-box.note-box.target-box`/`target-body`/`target-list`/`target-item` (item ativo destacado com `--accent-soft`).
- Trocar o alvo não altera o seletor de workers nem o filtro **Todos os workers**.

### Achados e evidências

- **Finding card** (`.finding`): borda esquerda pela severidade, número global `#N` (`.fid`, vindo de `finding.number`), título, badges de severidade/status e metadados (projeto, CWE, CVSS, evidências); selecionado com destaque `--selected`.
- **Numeração global:** `#N` é único e sequencial `1..N` entre todos os workers (sem herdar buracos do ID interno do SQLite); o detalhe repete `#N` no título.
- **Detail** (`.detail`): badges, título, metadados em chips, seletor de status, descrição, resolução em bloco verde e evidências vinculadas.
- **Descrição com acessibilidade:** bloco `.acc-box` com barra lateral colorida pela primeira tag + badges `.access-tags .t-*`; `DETALHE:` em seção separada. Tags nunca aparecem na lista.
- **Histórico:** itens `.hist-item` com transição de status, data/hora (`fmtTime`, `America/Sao_Paulo`), anotação renderizada e ações **Editar**/**Excluir**.
- **Editor de anotação:** modal `.note-box` com Quill 2 tema snow customizado; toolbar com títulos, negrito/itálico/sublinhado, listas, citação, código, link e limpar.
- **FileGroups:** `<details class="filegroup">` por categoria, com nome do arquivo, caminho, tipo e tamanho; estado aberto/fechado preservado em `openMap`.
- **FileModal:** preview Markdown/JSON/código/imagem/PDF/texto, botão **Abrir em nova aba** e **Fechar**; HTML de evidência é escapado.
- **Badges:** severidades `.b-critical/.b-high/.b-medium/.b-low/.b-info`, status `.b-open/.b-closed/.b-re-opened/.b-risk-accepted` e tags de acessibilidade com fundo pastel.

### Tema e acessibilidade

- Botão de tema (lua/sol) alterna claro/dark e salva em `localStorage` (`theme`); logos trocam junto.
- Modais usam `role="dialog"`, `aria-modal` e `aria-label`; fecham com `Esc` e botões.
- Controles têm `aria-label`/`title`; grupo de atividade usa `aria-expanded`; itens de achado e chips de severidade são `<button>` com `aria-pressed`.
- Contraste preservado nos dois temas; `--muted` é discreto por design e não deve ser reduzido.
- Sem dependências visuais externas; interface funciona offline com assets embutidos.

## Referências

- Implementação: `dashboard/web/src/App.jsx`, `dashboard/web/src/components/`, `dashboard/web/src/utils.js`, `dashboard/web/src/styles.css`.
- Arquitetura e fluxos: [Frontend](frontend.md).
- Padrão de evidências e tags: [Evidências](evidencias.md).
