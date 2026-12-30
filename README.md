<div align="center">

<img src="dashboard/logo.png" alt="NexSecCyber" width="140">

# NexSecCyber

**Laboratório Docker de pentest web com WSTG, ferramentas ofensivas, OWASP ZAP e dashboard local de vulnerabilidades e evidências.**

[![Release workflow](https://github.com/DYSAIT/NexSecCyber/actions/workflows/release.yml/badge.svg)](https://github.com/DYSAIT/NexSecCyber/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/DYSAIT/NexSecCyber?sort=semver)](https://github.com/DYSAIT/NexSecCyber/releases/latest)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![Vite](https://img.shields.io/badge/Vite-7-646CFF?logo=vite&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-local-003B57?logo=sqlite&logoColor=white)
![Docker Compose](https://img.shields.io/badge/Docker%20Compose-lab-2496ED?logo=docker&logoColor=white)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

</div>

## Sumário

- [Sobre](#sobre)
- [Requisitos](#requisitos)
- [Início rápido](#início-rápido)
- [Serviços](#serviços)
- [Fluxo de trabalho](#fluxo-de-trabalho)
- [Dashboard](#dashboard)
- [Estrutura do projeto](#estrutura-do-projeto)
- [Testes](#testes)
- [Releases](#releases)
- [Documentação](#documentação)
- [Licença](#licença)
- [Aviso legal](#aviso-legal)

## Sobre

O NexSecCyber reúne em um único laboratório Docker:

- **Ferramentas ofensivas** em um container Kali rolling (`nmap`, `nikto`, `sqlmap`, `ffuf`, `nuclei`, `whatweb`, `gobuster`, `feroxbuster`, `httpx-toolkit`, `subfinder`, `dalfox`, `testssl.sh`, `hydra`, `wafw00f`, `commix`, `dnsx`, `naabu`, `katana`, `sslyze` e `seclists`).
- **OWASP ZAP** em daemon como proxy e API local.
- **Dashboard próprio** com backend Go + SQLite (`modernc.org/sqlite`, sem CGO), frontend React/Vite e sincronização automática das evidências e histórico de achados.

## Requisitos

### Obrigatórios

| Requisito | Versão / observação | Verificar |
|---|---|---|
| Docker Engine | Com permissão do usuário (`docker ps`) | `docker --version` |
| Docker Compose | Plugin v2 (`docker compose`) | `docker compose version` |
| Bash | 4+ (executa o `start.sh`) | `bash --version` |
| Git | Para clonar e versionar | `git --version` |
| Portas livres | `8080` (ZAP) e `8787` (dashboard) — ou use `ZAP_PORT`/`DASHBOARD_PORT` | `ss -ltn \| grep -E ':8080\|:8787'` |
| Espaço em disco | Imagem Kali + `seclists` (alguns GB livres) | `df -h` |

Exemplo de checagem rápida:

```bash
docker run --rm hello-world && docker compose version && git --version && bash --version | head -1
```

### Recomendados

| Requisito | Para quê | Exemplo |
|---|---|---|
| Node 24 + Go 1.27 | Rodar/buildar o dashboard (React/Vite + Go) fora do container | `cd dashboard/web && npm ci && npm run build && cd .. && go run .` |
| [OpenCode](https://opencode.ai) (IA recomendada) | Auxilia na configuração, execução e análise dos resultados das ferramentas, além do comando `/release` | `/release` no OpenCode |
| Modelo de IA pago ou gratuito (*free*) | Funciona com modelos pagos ou gratuitos, conforme provedor disponível no OpenCode | Configurar provedor/modelo no OpenCode (`opencode auth login` ou modelo free) |
| `curl`/`jq` no host | Testes manuais de API fora do container | `curl -s http://127.0.0.1:8787/api/data \| jq` |

**IA recomendada: [OpenCode](https://opencode.ai)** — ou use a sua IA preferida/usual. O OpenCode suporta modelos **pagos e gratuitos (*free*)**, então funciona também em setup sem custo. Use a IA para auxiliar na configuração do ambiente, na execução dos testes, na análise dos resultados das ferramentas e na preparação de releases (`/release`).

> As ferramentas de pentest (`nmap`, `nikto`, `sqlmap`, `nuclei`, ZAP etc.) ficam **dentro dos containers** e não precisam ser instaladas no host.

Exemplo de uso da IA para preparar release (ver [`docs/RELEASES.md`](docs/RELEASES.md)):

```text
/release
```

A IA analisa commits desde a última tag, recomenda `vX.Y.Z`, monta título/descrição estruturada, mostra preview e pede confirmação antes de criar a tag. O push continua manual.

## Início rápido

```bash
# 1. Configure o alvo autorizado
printf 'TARGET=https://seu-alvo.example\n' > .env

# 2. Suba o laboratório e abra o shell no container de ferramentas
./start.sh
```

O `start.sh` exibe o aviso legal e pergunta `Yes/No` se você possui autorização formal para testar o alvo; apenas `Yes` prossegue. Depois valida o `TARGET`, cria `workers/<host-do-alvo>/` com o template de `templates/projeto/`, sobe `zap` e `dashboard` com `--build` (rebuilda o dashboard Go/React) e abre o shell interativo em `tools`.

Acesse o dashboard em <http://127.0.0.1:8787>.

## Serviços

| Serviço | Descrição | Endpoint |
|---|---|---|
| `tools` | Kali rolling com as ferramentas de pentest e `seclists` | shell em `/work` |
| `zap` | OWASP ZAP em daemon (proxy + API sem key, bind local) | `127.0.0.1:8080` |
| `dashboard` | Dashboard Go + React/SQLite que lê `workers/` | `127.0.0.1:8787` |

Comandos úteis:

```bash
docker compose up -d --build dashboard   # sobe só o dashboard (rebuilda)
docker compose run --rm tools    # shell avulso
docker compose build tools       # rebuild da imagem
docker compose down              # derruba os serviços
ZAP_PORT=8081 DASHBOARD_PORT=8788 ./start.sh  # portas alternativas
```

## Fluxo de trabalho

```text
.env (TARGET)
  └─ ./start.sh
       ├─ workers/<host>/         template + evidências
       ├─ zap                     proxy/API em 127.0.0.1:8080
       ├─ dashboard               http://127.0.0.1:8787
       └─ tools                   shell Kali com EVIDENCE_DIR=/work/workers/<host>
```

- Ferramentas rodam dentro do container `tools` (instaladas pelo `Dockerfile`), não no host.
- Evidências e relatórios ficam em `workers/<host-do-alvo>/`, fora do Git.
- Achados podem vir de `findings.json` (schema em `docs/findings.schema.json`) ou do fallback `RELATORIO.md`.

## Dashboard

- Backend Go com SQLite local via `modernc.org/sqlite` (sem CGO): sincroniza `workers/` automaticamente (`dashboard/workers.db` ou volume `dashboard_data`).
- Frontend React 19 + Vite (build em `dashboard/web/`, assets embutidos no binário com `go:embed`), sem CDN.
- Editor WYSIWYG Quill 2 instalado via npm e empacotado pelo Vite.
- Achados com severidade, CWE/CVSS, resolução e status (`open`, `closed`, `re-opened`, `risk-accepted`), histórico e anotações.
- Visualização interna de evidências: Markdown, JSON, código com highlighting, imagens e PDFs.
- Hardening local: CSP, validação de `Host`/`Origin`, `Content-Type: application/json` em mutações, `/file` com HTML servido como texto puro e path validado.
- Container multi-stage non-root (`dashboard/Dockerfile`: Node builda React → Go embute `web/dist` → Alpine com UID `10001`).
- Interface local em `127.0.0.1:8787`, sem dependência de serviços externos.

Suba com `docker compose up -d --build dashboard` (ou `./start.sh`) e valide em `http://127.0.0.1:8787` (`curl http://127.0.0.1:8787/api/data`). Endpoints, sync, hardening e troubleshooting em [docs/dashboard.md](docs/dashboard.md).

## Estrutura do projeto

```text
.
├── dashboard/          backend Go (main.go, store.go, main_test.go), frontend React/Vite (web/), Dockerfile e .dockerignore
├── docs/               documentação de uso, serviços, dashboard, evidências e releases
├── scripts/            changelog.sh usado pelo workflow de release
├── templates/projeto/  template inicial de relatório, correções e findings.json
├── workers/            evidências por alvo (gitignored)
├── .github/workflows/  automação de release por tag
├── .opencode/commands/ comando de IA /release
├── Dockerfile          imagem Kali com ferramentas de pentest
├── docker-compose.yml  serviços tools, zap e dashboard
├── start.sh            entrada principal (aviso legal + confirmação Yes/No)
├── LICENSE             licença MIT (AS-IS)
├── DISCLAIMER.md/.en   aviso legal completo PT/EN
└── SECURITY.md         como reportar vulnerabilidades do projeto
```

## Testes

Testes do dashboard (Go, sem framework):

```bash
cd dashboard && go test ./...
```

Build do frontend (React/Vite):

```bash
cd dashboard/web && npm ci && npm run build
```

## Releases

Versionamento semântico `vMAJOR.MINOR.PATCH`. O comando de IA `/release` recomenda a próxima versão, monta título e descrição da tag e cria a tag anotada em `main`. O push da tag `v*.*.*` atualiza o [CHANGELOG.md](CHANGELOG.md) e publica a GitHub Release.

Detalhes em [docs/RELEASES.md](docs/RELEASES.md).

## Documentação

| Documento | Conteúdo |
|---|---|
| [Uso](docs/uso.md) | Comandos do dia a dia e exemplo de uso do ZAP |
| [Serviços](docs/servicos.md) | Serviços e ferramentas disponíveis |
| [Dashboard](docs/dashboard.md) | Interface, API, sync e modelo de dados |
| [Workers e evidências](docs/workers.md) | Organização de `workers/<projeto>/` |
| [Evidências](docs/evidencias.md) | Padrão de pastas e arquivos |
| [Design system](docs/design-system.md) | Padrões visuais da interface |
| [Schema de findings](docs/findings.schema.json) | Contrato do `findings.json` |
| [Releases](docs/RELEASES.md) | Convenção semver e automação |
| [Changelog](CHANGELOG.md) | Histórico de versões |
| [Aviso legal](docs/aviso-legal.md) | Checklist e limites de uso |
| [Legal notice (EN)](docs/legal-notice.en.md) | English version of the legal notice |
| [Modelo de autorização](docs/autorizacao-modelo.md) | Termo de escopo, janela e aceite |
| [Authorization template (EN)](docs/authorization-template.en.md) | English authorization template |
| [Security policy](SECURITY.md) | Como reportar vulnerabilidades com segurança |
| [Checklist PHP legado](docs/checklist-php-legado.md) | WSTG, code review, Cloudflare e ZAP autenticado |
| [Avaliações externas](docs/avaliacoes/README.md) | Registro e resumo de avaliações de terceiros sobre o projeto |
| [Disclaimer](DISCLAIMER.md) | Termos completos de uso autorizado e responsabilidade |
| [Disclaimer (EN)](DISCLAIMER.en.md) | Full authorized-use and liability terms in English |
| [Licença](LICENSE) | Licença MIT (AS-IS) |

## Licença

Distribuído sob licença **MIT** — veja [`LICENSE`](LICENSE). A licença cobre o uso do software **"NO ESTADO EM QUE SE ENCONTRA" (AS-IS)**; o uso em alvos sem autorização continua proibido, conforme o aviso legal abaixo.

## Aviso legal

> **Use apenas em aplicações próprias ou com autorização expressa e documentada.**
> Ferramentas como `nuclei`, `sqlmap` e `nikto` geram tráfego ruidoso e podem causar impacto.

O NexSecCyber é destinado a fins educacionais, pesquisa defensiva e pentest autorizado. É **proibido** usá-lo contra sistemas, IPs, domínios, APIs ou redes sem autorização prévia por escrito e dentro do escopo aprovado, inclusive ambientes de terceiros e serviços públicos fora de programas formais de *bug bounty*.

O software é fornecido **"NO ESTADO EM QUE SE ENCONTRA" (AS-IS)**, sem garantias. O criador/mantenedor e a **DYSAIT** não se responsabilizam por danos, perda de dados, indisponibilidade, lucros cessantes ou consequências civis/criminais decorrentes de uso indevido ou sem autorização. A responsabilidade recai integralmente sobre o operador.

Texto completo, checklist de autorização e regras de uso responsável: [`DISCLAIMER.md`](DISCLAIMER.md) e [`docs/aviso-legal.md`](docs/aviso-legal.md).

English version: [`DISCLAIMER.en.md`](DISCLAIMER.en.md) and [`docs/legal-notice.en.md`](docs/legal-notice.en.md).
