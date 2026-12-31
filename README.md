<div align="center">

<img src="dashboard/logo.png" alt="NexSecCyber" width="140">

# NexSecCyber

**Laboratório Docker de pentest web com WSTG, ferramentas ofensivas, OWASP ZAP e dashboard local de vulnerabilidades e evidências.**

[![CI](https://github.com/DYSAIT/NexSecCyber/actions/workflows/ci.yml/badge.svg)](https://github.com/DYSAIT/NexSecCyber/actions/workflows/ci.yml)
[![Release workflow](https://github.com/DYSAIT/NexSecCyber/actions/workflows/release.yml/badge.svg)](https://github.com/DYSAIT/NexSecCyber/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/DYSAIT/NexSecCyber?sort=semver)](https://github.com/DYSAIT/NexSecCyber/releases/latest)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![SQLite](https://img.shields.io/badge/SQLite-local-003B57?logo=sqlite&logoColor=white)
![Docker Compose](https://img.shields.io/badge/Docker%20Compose-lab-2496ED?logo=docker&logoColor=white)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Docs](https://img.shields.io/badge/docs-GitHub%20Pages-blue)](https://dysait.github.io/NexSecCyber/)

</div>

## Sobre

O NexSecCyber reúne em um único laboratório Docker:

- **Ferramentas ofensivas** em um container Kali rolling (`nmap`, `nikto`, `sqlmap`, `ffuf`, `nuclei`, `whatweb`, `gobuster`, `feroxbuster`, `httpx-toolkit`, `subfinder`, `dalfox`, `testssl.sh`, `hydra`, `wafw00f`, `commix`, `dnsx`, `naabu`, `katana`, `sslyze` e `seclists`).
- **SAST, secrets, dependências e API/OAST**: `semgrep`, `gitleaks`, `trivy`, `syft`, `grype`, `schemathesis`, `interactsh-client`, `gau`, `arjun` e `impacket-scripts`.
- **OWASP ZAP** em daemon como proxy e API local (`127.0.0.1:8080`, com API key).
- **Dashboard local** em Go + React/SQLite (`127.0.0.1:8787`) com sincronização automática de `workers/`, achados, histórico e visualização de evidências.

## Requisitos

- Docker Engine + Docker Compose v2
- Bash 4+ e Git
- Portas `8080` e `8787` livres (ou `ZAP_PORT` / `DASHBOARD_PORT`)
- Espaço em disco para a imagem Kali + `seclists`

O dashboard roda em container multi-stage (Node builda React → Go embute `web/dist` → Alpine non-root). Para desenvolvimento local fora do container: Go 1.27 + Node 24.

## Início rápido

```bash
cp .env.example .env    # edite DASHBOARD_USER, DASHBOARD_PASSWORD e ZAP_API_KEY
./start.sh https://alvo-autorizado.example
```

O `start.sh` aceita o alvo como argumento (`./start.sh <URL>`, que cadastra/ativa) ou usa o alvo ativo salvo em `targets/targets.json` (gerenciável no dashboard: **Target Workers** no menu lateral). Sem alvo ativo, `start.sh` e `tools` são bloqueados com aviso para cadastrar/selecionar e ativar um alvo. O entrypoint de `tools` aplica o alvo ativo automaticamente em cada novo container; não é necessário editar o `.env` nem rodar `start.sh` para trocar de alvo. Exige confirmação `Yes` de autorização formal, cria `workers/<host-do-alvo>/` com o template, builda `tools` e `dashboard` com progresso visível, sobe `zap` e `dashboard` e abre o shell Kali em `tools` com `TARGET` e `EVIDENCE_DIR=/work/workers/<host>`.

Acesse o dashboard em <http://127.0.0.1:8787> e entre com `DASHBOARD_USER` (padrão `admin`) e `DASHBOARD_PASSWORD`.

Variáveis do `.env`:

| Variável | Obrigatória | Padrão | Descrição |
|---|---|---|---|
| `TARGET` | não | — | Não usado; alvo ativo fica em `targets/targets.json` (dashboard **Target Workers**) |
| `DASHBOARD_PASSWORD` | sim | — | Senha do dashboard |
| `ZAP_API_KEY` | sim | — | API key do ZAP |
| `DASHBOARD_USER` | não | `admin` | Usuário do dashboard |
| `ZAP_PORT` | não | `8080` | Porta local do ZAP |
| `DASHBOARD_PORT` | não | `8787` | Porta local do dashboard |
| `DASHBOARD_ALLOWED_HOSTS` | não | — | Hosts extras aceitos no header `Host` (vírgula) |

Detalhes de autenticação, ZAP, pinning e CI: [docs/laboratorio/seguranca.md](docs/laboratorio/seguranca.md).

## Serviços e comandos

| Serviço | Descrição | Endpoint |
|---|---|---|
| `tools` | Kali rolling com ferramentas de pentest e `seclists` (monta só `workers/`) | shell em `/work` |
| `zap` | OWASP ZAP em daemon (proxy + API com key, bind local) | `127.0.0.1:8080` |
| `dashboard` | Go + React/SQLite, lê `workers/` | `127.0.0.1:8787` |

```bash
docker compose up -d --build dashboard   # sobe só o dashboard
docker compose run --rm tools            # shell avulso
docker compose down                      # derruba os serviços
ZAP_PORT=8081 DASHBOARD_PORT=8788 ./start.sh
```

## Dashboard

- **Backend Go** com SQLite local via `modernc.org/sqlite` (sem CGO); sincroniza `workers/` automaticamente.
- **Frontend React 19 + Vite** embutido no binário (`go:embed`), sem CDN; editor de anotações Quill 2 via npm.
- **Achados**: severidade, CWE/CVSS, resolução, status (`open`, `closed`, `re-opened`, `risk-accepted`) e histórico.
- **Evidências**: preview de Markdown, JSON, código com highlighting, imagens e PDFs.
- **Autenticação**: login com `DASHBOARD_USER`/`DASHBOARD_PASSWORD`, sessão em cookie `HttpOnly`/`SameSite=Strict`, logout e bloqueio após 5 falhas.
- **Hardening local**: CSP, validação de `Host`/`Origin`, `Content-Type: application/json` em mutações, `/file` com HTML como texto puro e path validado.

Stack, endpoints, sync e troubleshooting: [docs/dashboard/dashboard.md](docs/dashboard/dashboard.md).

## Fluxo de trabalho

```text
.env (TARGET)
  └─ ./start.sh
       ├─ workers/<host>/         template + evidências (fora do Git)
       ├─ zap                     proxy/API em 127.0.0.1:8080
       ├─ dashboard               http://127.0.0.1:8787
       └─ tools                   shell Kali com EVIDENCE_DIR=/work/workers/<host>
```

Achados podem vir de `findings.json` (schema em `docs/findings.schema.json`) ou do fallback `RELATORIO.md`.

## Estrutura do projeto

```text
.
├── dashboard/          backend Go, frontend React/Vite, Dockerfile e testes
├── docs/               guia, dashboard, operação, legal e desenvolvimento
├── scripts/            changelog.sh usado pelo workflow de release
├── templates/projeto/  template inicial de relatório, correções e findings.json
├── workers/            evidências por alvo (gitignored)
├── .github/workflows/  CI (testes/lint) e release por tag
├── .opencode/commands/ comando de IA /release (OpenCode)
├── .claude/commands/   comando de IA /release (Claude Code)
├── .env.example        modelo de variáveis de ambiente
├── Dockerfile          imagem Kali com ferramentas de pentest
├── docker-compose.yml  serviços tools, zap e dashboard
├── start.sh            entrada principal (aviso legal + confirmação Yes/No)
├── SECURITY.md         como reportar vulnerabilidades do projeto
└── LICENSE             licença MIT (AS-IS)
```

## Testes

```bash
cd dashboard && go test ./... && go vet ./...
cd dashboard/web && npm ci && npm run build
shellcheck start.sh scripts/*.sh
```

O CI (`.github/workflows/ci.yml`) executa esses passos em push/PR para `main` e `develop`.

## Releases

Versionamento semântico `vMAJOR.MINOR.PATCH`. Use `/release` no OpenCode (`.opencode/commands/release.md`) ou no Claude Code (`.claude/commands/release.md`) — ou crie a tag anotada em `main` manualmente. O push da tag `v*.*.*` atualiza o `CHANGELOG.md` na `main` e publica a GitHub Release (não altera `develop`).

Detalhes em [docs/desenvolvimento/RELEASES.md](docs/desenvolvimento/RELEASES.md) e histórico em [CHANGELOG.md](CHANGELOG.md).

## Documentação

Documentação online (MkDocs + GitHub Pages): <https://dysait.github.io/NexSecCyber/>

Preview local: `pip install -r requirements-docs.txt && mkdocs serve`. O site é publicado pelo workflow `.github/workflows/pages.yml` a cada push em `main`; para adicionar uma página, crie o `.md` em `docs/` e registre no `nav` de `mkdocs.yml`.

Para agentes de IA: [llms.txt](https://dysait.github.io/NexSecCyber/llms.txt) (índice por seção com URLs e resumos) e [llms-full.txt](https://dysait.github.io/NexSecCyber/llms-full.txt) (documentação completa consolidada em texto, com aviso legal no topo). Ambos são gerados no build pelo hook `hooks/llms.py`.

- [Uso](docs/laboratorio/uso.md) — comandos do dia a dia e ZAP
- [Serviços](docs/laboratorio/servicos.md) — serviços e ferramentas
- [Segurança e hardening](docs/laboratorio/seguranca.md) — variáveis, login, ZAP, pinning, CI e avaliações
- [Ferramentas](docs/laboratorio/ferramentas.md) — SAST, secrets, dependências, API/OAST
- [Obscura Browser](docs/laboratorio/obscura.md) — navegador headless: screenshots, scraping, CDP e MCP
- [Dashboard](docs/dashboard/dashboard.md) — UI, API, sync, hardening e troubleshooting
- [Evidências](docs/dashboard/evidencias.md) — padrão de pastas e arquivos
- [Documentação do site](docs/desenvolvimento/DOCUMENTACAO.md) — estrutura, tema, layout e build
- [Releases](docs/desenvolvimento/RELEASES.md) — semver e automação
- [Aviso legal](docs/legal/aviso-legal.md) · [EN](docs/legal/legal-notice.en.md)
- [Security policy](SECURITY.md)
- [Avaliações externas](docs/desenvolvimento/avaliacoes/README.md)

## Licença e aviso legal

Licença **MIT** — [`LICENSE`](LICENSE), software **"NO ESTADO EM QUE SE ENCONTRA" (AS-IS)**.

> **Use apenas em aplicações próprias ou com autorização expressa e documentada.** Ferramentas como `nuclei`, `sqlmap` e `nikto` geram tráfego ruidoso e podem causar impacto. O uso contra sistemas sem autorização prévia por escrito é proibido; a responsabilidade recai integralmente sobre o operador.

Texto completo: [`DISCLAIMER.md`](DISCLAIMER.md) · [`DISCLAIMER.en.md`](DISCLAIMER.en.md).
