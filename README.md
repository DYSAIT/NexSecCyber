<div align="center">

<img src="dashboard/logo.png" alt="NexSecCyber" width="140">

# NexSecCyber

**Laboratório Docker de pentest web com WSTG, ferramentas ofensivas, OWASP ZAP e dashboard local de vulnerabilidades e evidências.**

[![Release workflow](https://github.com/DYSAIT/NexSecCyber/actions/workflows/release.yml/badge.svg)](https://github.com/DYSAIT/NexSecCyber/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/DYSAIT/NexSecCyber?sort=semver)](https://github.com/DYSAIT/NexSecCyber/releases/latest)
![Python](https://img.shields.io/badge/Python-3.12-3776AB?logo=python&logoColor=white)
![Docker Compose](https://img.shields.io/badge/Docker%20Compose-lab-2496ED?logo=docker&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-local-003B57?logo=sqlite&logoColor=white)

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
- [Aviso legal](#aviso-legal)

## Sobre

O NexSecCyber reúne em um único laboratório Docker:

- **Ferramentas ofensivas** em um container Kali rolling (`nmap`, `nikto`, `sqlmap`, `ffuf`, `nuclei`, `whatweb`, `gobuster`, `feroxbuster`, `httpx-toolkit`, `subfinder`, `dalfox`, `testssl.sh`, `hydra`, `wafw00f`, `commix`, `dnsx`, `naabu`, `katana`, `sslyze` e `seclists`).
- **OWASP ZAP** em daemon como proxy e API local.
- **Dashboard próprio** em SQLite, sem banco externo, com sincronização automática das evidências e histórico de achados.

## Requisitos

| Requisito | Versão / observação |
|---|---|
| Docker | Com Compose e BuildKit |
| Bash | Para o `start.sh` |
| Python | 3.12 (usado pelo container do dashboard) |

## Início rápido

```bash
# 1. Configure o alvo autorizado
printf 'TARGET=https://seu-alvo.example\n' > .env

# 2. Suba o laboratório e abra o shell no container de ferramentas
./start.sh
```

O `start.sh` valida o `TARGET`, cria `workers/<host-do-alvo>/` com o template de `templates/projeto/`, sobe `zap` e `dashboard` e abre o shell interativo em `tools`.

Acesse o dashboard em <http://127.0.0.1:8787>.

## Serviços

| Serviço | Descrição | Endpoint |
|---|---|---|
| `tools` | Kali rolling com as ferramentas de pentest e `seclists` | shell em `/work` |
| `zap` | OWASP ZAP em daemon (proxy + API sem key, bind local) | `127.0.0.1:8080` |
| `dashboard` | Dashboard local em SQLite que lê `workers/` | `127.0.0.1:8787` |

Comandos úteis:

```bash
docker compose up -d dashboard   # sobe só o dashboard
docker compose run --rm tools    # shell avulso
docker compose build tools       # rebuild da imagem
docker compose down              # derruba os serviços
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

- Sincronização automática de `workers/` com SQLite local (`dashboard/workers.db` ou volume `dashboard_data`).
- Achados com severidade, CWE/CVSS, resolução e status (`open`, `closed`, `re-opened`, `risk-accepted`).
- Histórico de mudanças com anotações em editor WYSIWYG (Quill 2 self-hosted).
- Visualização interna de evidências: Markdown, JSON, código com highlighting, imagens e PDFs.
- Interface local em `127.0.0.1:8787`, sem CDN e sem dependência de serviços externos.

Detalhes em [docs/dashboard.md](docs/dashboard.md).

## Estrutura do projeto

```text
.
├── dashboard/          app.py, workers_db.py, index.html, assets e teste self-check
├── docs/               documentação de uso, serviços, dashboard, evidências e releases
├── scripts/            changelog.sh usado pelo workflow de release
├── templates/projeto/  template inicial de relatório, correções e findings.json
├── workers/            evidências por alvo (gitignored)
├── .github/workflows/  automação de release por tag
├── .opencode/commands/ comando de IA /release
├── Dockerfile          imagem Kali com ferramentas de pentest
├── docker-compose.yml  serviços tools, zap e dashboard
└── start.sh            entrada principal do laboratório
```

## Testes

Self-check do banco e sync do dashboard (sem framework):

```bash
cd dashboard && python3 test_workers_db.py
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
| [Aviso legal](docs/aviso-legal.md) | Limites de uso |

## Aviso legal

> **Use apenas em aplicações próprias ou com autorização explícita.**
> Ferramentas como `nuclei`, `sqlmap` e `nikto` geram tráfego ruidoso e podem causar impacto.
