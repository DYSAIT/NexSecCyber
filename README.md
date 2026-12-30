# NexSecCyber

Laboratório Docker de pentest web com WSTG, ferramentas ofensivas, OWASP ZAP e dashboard local de vulnerabilidades e evidências.

## Requisitos

- Docker + Docker Compose (BuildKit)
- Bash

## Início rápido

1. Configure o alvo no `.env`:

```bash
TARGET=https://seu-alvo.example
```

2. Suba ZAP e dashboard e abra o shell no container de ferramentas:

```bash
./start.sh
```

3. Acesse o dashboard: http://127.0.0.1:8787

```bash
docker compose up -d dashboard   # só o dashboard
docker compose run --rm tools    # shell avulso
```

## Serviços

| Serviço | Descrição | Porta |
|---| ---| ---|
| `tools` | Kali rolling com `nmap`, `nikto`, `sqlmap`, `ffuf`, `nuclei`, `whatweb`, `gobuster`, `feroxbuster`, `httpx-toolkit`, `subfinder`, `dalfox`, `testssl.sh`, `hydra`, `wafw00f`, `commix`, `dnsx`, `naabu`, `katana`, `sslyze` e `seclists` | — |
| `zap` | OWASP ZAP em daemon (proxy + API) | `127.0.0.1:8080` |
| `dashboard` | Dashboard próprio em SQLite que lê `workers/` | `127.0.0.1:8787` |

Evidências ficam em `workers/<host-do-alvo>/`, com template copiado de `templates/projeto/`.

## Documentação

- [Uso](docs/uso.md)
- [Serviços](docs/servicos.md)
- [Dashboard](docs/dashboard.md)
- [Workers e evidências](docs/workers.md)
- [Evidências](docs/evidencias.md)
- [Design system](docs/design-system.md)
- [Schema de findings](docs/findings.schema.json)
- [Releases](docs/RELEASES.md)
- [Changelog](CHANGELOG.md)

## Aviso legal

Ferramentas como `nuclei`, `sqlmap` e `nikto` geram tráfego ruidoso. Use apenas em aplicações próprias ou com autorização explícita. Ver [aviso legal](docs/aviso-legal.md).
