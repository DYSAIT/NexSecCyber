# Segurança e hardening

Controles aplicados ao próprio laboratório (dashboard, ZAP, containers, scripts e CI). Para reportar vulnerabilidade no projeto, ver [`SECURITY.md`](https://github.com/DYSAIT/NexSecCyber/blob/main/SECURITY.md).

## Variáveis de ambiente

Arquivo `.env` na raiz (modelo em [`.env.example`](https://github.com/DYSAIT/NexSecCyber/blob/main/.env.example), fora do Git). O `start.sh` lê apenas linhas `KEY=valor` (não executa comandos do arquivo).

| Variável | Obrigatória | Padrão | Descrição |
|---|---|---|---|
| `TARGET` | sim | — | URL do alvo autorizado (usada pelo `start.sh` e `tools`) |
| `DASHBOARD_USER` | não | `admin` | Usuário do login do dashboard |
| `DASHBOARD_PASSWORD` | sim | — | Senha do dashboard (compose exige; `start.sh` valida) |
| `ZAP_API_KEY` | sim | — | API key do ZAP (compose exige; `start.sh` valida) |
| `ZAP_PORT` | não | `8080` | Porta local do proxy/API ZAP (`127.0.0.1`) |
| `DASHBOARD_PORT` | não | `8787` | Porta local do dashboard (`127.0.0.1`) |
| `DASHBOARD_ALLOWED_HOSTS` | não | — | Hosts extras aceitos no header `Host`, separados por vírgula |
| `EVIDENCE_DIR` | não | `/work/workers/<host>` | Definida pelo `start.sh` dentro do container `tools` |

Exemplo:

```bash
cp .env.example .env
# edite TARGET, DASHBOARD_USER, DASHBOARD_PASSWORD e ZAP_API_KEY
```

Gere uma API key forte para o ZAP:

```bash
openssl rand -hex 16
```

## Dashboard

### Autenticação

- Login em duas etapas no frontend: `POST /api/login` com `{"username":"admin","password":"..."}`.
- Usuário configurável por `DASHBOARD_USER` (padrão `admin`); senha por `DASHBOARD_PASSWORD`.
- Senha nunca é persistida em texto puro pelo servidor: no boot é derivado hash PBKDF2-SHA256 (210.000 iterações, salt aleatório) mantido só em memória.
- Sessão: token aleatório de 32 bytes em cookie `nexsec_session` com `HttpOnly`, `SameSite=Strict`, `Path=/`, `Max-Age` 12 h e `Secure` quando atrás de HTTPS (`TLS` ou `X-Forwarded-Proto: https`).
- Logout (`POST /api/logout`) remove a sessão no servidor e apaga o cookie.
- Força bruta: após 5 falhas de login por IP, bloqueio de 5 min (`429` + `Retry-After`).
- Comparação de usuário/senha em tempo constante (`subtle.ConstantTimeCompare`).
- Sessões ficam em memória: reiniciar o container invalida todas as sessões (exige novo login); sessões expiradas são removidas também a cada novo login.
- O bloqueio por IP é adequado ao uso local; atrás de NAT/rede Docker vários clientes compartilham o IP do gateway e, portanto, o mesmo contador de falhas.
- Endpoints `/api/*` e `/file` retornam `401` sem sessão válida (exceto `/api/login`, `/api/logout` e `/api/session`).

### Dados e sincronização

- `findings.json` é lido quando contém achados; se estiver vazio (`[]`) ou ausente, o dashboard usa `RELATORIO.md` (`## Achados`).
- Cada achado pode ter um campo `id` estável; editar o título mantém status, notas e histórico. Sem `id`, a chave é derivada do título.
- Achados que somem da fonte são **arquivados** (`archived=1`), não excluídos; se voltarem, reaparecem com o mesmo ID, status e histórico.
- Severidades em português (`Alta`/`Média`/`Baixa`/`Crítica`) são reconhecidas; o CVSS do Markdown ignora o prefixo de versão (`CVSS:3.1/...`) e extrai o score.
- JSON inválido em um projeto é registrado no log e ignorado; os demais projetos continuam sincronizando.
- Links simbólicos dentro de `workers/` são ignorados pelo sync; `/file` continua validando caminho resolvido.
- O hash SHA-256 de cada arquivo só é recalculado quando tamanho ou mtime mudam.

### Hardening HTTP

- `Host` aceito apenas para `localhost`, `127.0.0.1`, `::1` (ou `DASHBOARD_ALLOWED_HOSTS`).
- Requisições não-GET com `Origin` de outro host são rejeitadas (`403`); ausência de `Origin` é permitida para clientes locais/CLI.
- Mutações exigem `Content-Type: application/json` (`415`) e corpo limitado a 1 MB.
- Headers em páginas/API: `Content-Security-Policy` restritiva (`default-src 'self'`, `script-src 'self'`, `object-src 'none'`, `base-uri 'none'`, `frame-ancestors 'self'`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, `Referrer-Policy: no-referrer`, `Cross-Origin-Resource-Policy: same-origin`.
- Evidências em `/file`: path validado dentro de `workers/<projeto>` (symlinks resolvidos); HTML/texto servido como `text/plain; charset=utf-8`; `CSP sandbox` + `nosniff` também em SVG/imagens.
- Porta publicada apenas em `127.0.0.1`; container roda como usuário não-root (`app`, UID 10001).

### Fluxo de login (UI)

1. Tela de login exibe campos **Usuário** (pré-preenchido `admin`) e **Senha**.
2. Sucesso → dashboard carrega `/api/data` e mantém auto-sync de 3 s.
3. Botão **Sair** no topo executa logout e volta para a tela de login.
4. Se a sessão expirar/reiniciar, o próximo poll recebe `401` e a UI volta ao login.

## ZAP

- API key obrigatória: `ZAP_API_KEY` passada via `-config api.key=...` (substitui o antigo `api.disablekey=true`).
- Acesso à API restrito por regex a faixas privadas Docker (`10.*`, `172.16-31.*`, `192.168.*`), `127.*`, `localhost` e `zap`.
- Porta continua publicada só em `127.0.0.1:${ZAP_PORT:-8080}`.
- Proxy HTTP/HTTPS **não** usa API key (browser e `curl -x http://zap:8080 ...` continuam iguais).
- API exige key por query string ou header:

```bash
curl "http://127.0.0.1:8080/JSON/core/view/version/?apikey=$ZAP_API_KEY"
curl -H "X-ZAP-API-Key: $ZAP_API_KEY" http://127.0.0.1:8080/JSON/core/view/version/
```

Sem key, o ZAP recusa a requisição (`API key incorrect or not supplied`).

## Containers e supply chain

- `tools`: monta apenas `./workers:/work/workers` (sem acesso ao `.env`, código ou `dashboard/`).
- `dashboard`: monta `./workers` como somente leitura (`:ro`) e persiste SQLite no volume `dashboard_data`.
- Imagens fixadas por digest:
  - `kalilinux/kali-rolling@sha256:571bb05a...`
  - `ghcr.io/zaproxy/zaproxy:stable@sha256:fe2488fe...`
  - `node:24-alpine@sha256:deb5d667...`
  - `golang:1.27-alpine@sha256:8a75a689...`
  - `alpine:3.22@sha256:49340b34...`
- `commix` fixado no commit `e2530c4385fac2a4ca89abea7859a89a58789053` (clone raso via `git fetch`).
- Templates do `nuclei` fixados na tag `v10.5.5` (clone raso via `git fetch`).
- Frontend: `quill` fixado em `2.0.2` (sem vulnerabilidades no `npm audit`); `npm ci` usa o lockfile.
- Actions do GitHub fixadas por SHA (`actions/checkout`, `actions/setup-go`, `actions/setup-node`).

## Scripts e CI

- `start.sh` não usa `source .env`: aceita somente linhas `KEY=valor`, ignora vazias/comentários, remove aspas externas (mesmo comportamento do Compose) e rejeita linhas inválidas; valida `TARGET`, `DASHBOARD_PASSWORD` e `ZAP_API_KEY`.
- Workflow `.github/workflows/ci.yml` (push/PR em `main`/`develop`): build do frontend, `go test ./...`, `go vet ./...` e `shellcheck start.sh scripts/*.sh`.
- Workflow `.github/workflows/release.yml`: dispara em tags `v*.*.*`, atualiza `CHANGELOG.md` na `main` e cria GitHub Release.

## Itens das avaliações externas

As avaliações em [`docs/desenvolvimento/avaliacoes/`](https://github.com/DYSAIT/NexSecCyber/tree/main/docs/desenvolvimento/avaliacoes) são registros históricos da versão inicial (dashboard Python). Itens técnicos já endereçados:

| Item | Status |
|---|---|
| Autenticação no dashboard | Feito (login `DASHBOARD_USER`/`DASHBOARD_PASSWORD`, sessão, lockout) |
| CSRF / `Origin` / `Content-Type` | Feito (`SameSite=Strict`, validação de `Origin`, JSON obrigatório) |
| `Host` forjado / DNS rebinding | Feito (allowlist de `Host`) |
| XSS em `/file` (HTML/SVG) | Feito (`text/plain`, `CSP sandbox`, `nosniff`) |
| ZAP sem API key | Feito (`ZAP_API_KEY` + restrição de endereços) |
| `tools` com escrita no repositório | Feito (monta só `workers/`) |
| Imagens/actions sem pinning | Feito (digests/SHAs; `commix` por commit) |
| CI sem testes/lint | Feito (`.github/workflows/ci.yml`) |
| `start.sh` usando `source` no `.env` | Feito (parser seguro `KEY=valor`, aspas externas removidas) |
| `findings.json` vazio ignorando `RELATORIO.md` | Feito (fallback para `RELATORIO.md`) |
| Re-sync apagando histórico de findings | Feito (`id` estável + arquivamento) |
| Severidade PT e CVSS extraído errado | Feito (`Alta`/`Média`/`Baixa`; score sem versão) |
| JSON inválido derrubando a sincronização | Feito (projeto isolado e logado; boot não aborta) |
| Symlinks e hash em todo sync | Feito (symlinks ignorados; hash por mtime/tamanho) |
| Quill 2.0.3 / templates nuclei sem versão | Feito (`quill@2.0.2`; templates `v10.5.5`) |
