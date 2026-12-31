---
layout: default
---

# Serviços

Ambiente Docker isolado com WSTG + ferramentas.

- `tools`: Kali rolling com `nmap`, `nikto`, `sqlmap`, `ffuf`, `nuclei` (templates em `/root/.local/nuclei-templates`), `whatweb`, `jq`, `seclists` (`/usr/share/seclists`), `gobuster`, `feroxbuster`, `httpx-toolkit`, `subfinder`, `dalfox`, `testssl.sh`, `hydra`, `wafw00f`, `commix`, `dnsx`, `naabu`, `katana`, `sslyze`. Apenas `workers/` é montado em `/work/workers` (sem acesso ao `.env`/código).
  - Análise de código/dependências/segredos: `semgrep`, `trivy`, `gitleaks`, `syft`, `grype`.
  - APIs/OAST/URLs/parâmetros/AD: `schemathesis`, `interactsh-client`, `gau`, `arjun`, `impacket-scripts` (`impacket-*`, `python3-impacket`).
  - Comandos e exemplos: [ferramentas-extras.md](ferramentas-extras.md).
- `zap`: OWASP ZAP em daemon. Proxy e API em `127.0.0.1:8080` (API exige `ZAP_API_KEY`; acesso restrito a faixas privadas Docker). Porta configurável por `ZAP_PORT`.
- `dashboard`: dashboard próprio (Go + React/SQLite) em `127.0.0.1:8787`. Porta configurável por `DASHBOARD_PORT`. Ver `dashboard.md`.

A network é criada por projeto (`<projeto>_pentest`, padrão `nexseccyber_pentest`), evitando conflito com outros stacks. Os containers usam `host-gateway` para acessar alvos no host via `host.docker.internal`.

Variáveis obrigatórias no `.env`: `TARGET`, `DASHBOARD_PASSWORD` e `ZAP_API_KEY`. Detalhes de autenticação, API key, isolamento de volumes e pinning: [`seguranca.md`](seguranca.md).
