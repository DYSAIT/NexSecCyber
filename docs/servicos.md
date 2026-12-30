# Serviços

Ambiente Docker isolado com WSTG + ferramentas.

- `tools`: Kali rolling com `nmap`, `nikto`, `sqlmap`, `ffuf`, `nuclei` (templates em `/root/.local/nuclei-templates`), `whatweb`, `jq`, `seclists` (`/usr/share/seclists`), `gobuster`, `feroxbuster`, `httpx-toolkit`, `subfinder`, `dalfox`, `testssl.sh`, `hydra`, `wafw00f`, `commix`, `dnsx`, `naabu`, `katana`, `sslyze`. Workspace montado em `/work`.
- `zap`: OWASP ZAP em daemon. Proxy e API em `127.0.0.1:8080` (API sem key, só bind local). Porta configurável por `ZAP_PORT`.
- `dashboard`: dashboard próprio (SQLite) em `127.0.0.1:8787`. Porta configurável por `DASHBOARD_PORT`. Ver `dashboard.md`.

A network é criada por projeto (`<projeto>_pentest`, padrão `nexseccyber_pentest`), evitando conflito com outros stacks. Os containers usam `host-gateway` para acessar alvos no host via `host.docker.internal`.
