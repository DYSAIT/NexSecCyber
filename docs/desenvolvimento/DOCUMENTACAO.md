# Documentação (MkDocs)

Documenta a estrutura e o tema do site publicado em <https://dysait.github.io/NexSecCyber/>.

## Estrutura

O conteúdo publicado vive em `docs/` e é organizado no `nav` de `mkdocs.yml` em três seções:

- **Laboratório** (`docs/laboratorio/`): visão geral, uso, serviços, ferramentas, Obscura Browser, segurança/hardening e checklist PHP legado.
- **Dashboard** (`docs/dashboard/`): visão geral, frontend React/Vite, design system, API/sincronização, evidências e workers.
- **Legal** (`docs/legal/` + links externos): aviso legal, autorização e documentos do repositório.

`docs/desenvolvimento/` está listado em `exclude_docs` no `mkdocs.yml` — fica fora do site publicado. Para adicionar uma página pública, crie o `.md` em `docs/` e registre no `nav`; para comandos de preview/build use `mkdocs serve` e `mkdocs build --strict`.

## Tema e layout

Tema base `readthedocs` adaptado em `docs/stylesheets/extra.css` e `docs/javascripts/extra.js` ao visual do Laravel Docs com a paleta teal do projeto.

- **Fonte:** Inter (`400/500/600/700`) via Google Fonts, aplicada em corpo, títulos, sidebar, TOC, tabelas, botões e rodapé; código permanece monoespaçado.
- **Paleta:** tokens CSS em `:root` (light) e `html[data-theme="dark"]`; destaque `#23687e` no claro e `#5fd6f2` no escuro.
- **Dark/light:** botão `☾ Escuro`/`☀ Claro` no topo do conteúdo (e na topbar no mobile), persistido em `localStorage` (`docs-theme`).
- **Layout:** três colunas — sidebar esquerda, conteúdo e “Nesta página” gerado por JS com scroll spy; `max-width: 1420px` centralizado com padding lateral `32px` (`18px` no mobile) em todas as páginas.
- **Sidebar:** títulos de seção destacados, itens compactos, item ativo com fundo `--accent-soft` e barra lateral; rolagem inicial resetada no topo.
- **Código:** blocos com cabeçalho de linguagem e botão **Copiar**; tema claro no light e escuro no dark.
- **Tabelas:** largura total da área disponível, borda/radius próprios, cabeçalho e células `14px`; `min-width: 720px` com scroll horizontal do wrapper em telas estreitas.
- **Home:** hero com CTAs e badges, links do GitHub e três painéis de seção; breadcrumbs/footer padrão simplificados.
- **TOC responsivo:** índice lateral oculto até `1280px` para liberar largura do conteúdo.

## Artefatos para LLMs

O hook `hooks/llms.py` (`hooks` no `mkdocs.yml`) gera no build:

- `site/llms.txt`: índice curto por seção com URLs e resumos das páginas publicadas.
- `site/llms-full.txt`: documentação consolidada em texto, com o aviso legal no topo e os `.md` publicados na ordem do `nav`.

Páginas fora do `nav` (como `docs/desenvolvimento/`) não entram nos artefatos. URLs publicadas: `https://dysait.github.io/NexSecCyber/llms.txt` e `https://dysait.github.io/NexSecCyber/llms-full.txt`.

## Validação

```bash
mkdocs build --strict
mkdocs serve
```

O build `--strict` precisa passar sem warnings; o visual deve ser conferido em light/dark e em larguras desktop e mobile sem overflow horizontal.
