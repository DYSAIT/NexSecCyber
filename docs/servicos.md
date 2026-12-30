# Serviços

Ambiente Docker isolado com WSTG + ferramentas.

- `tools`: Kali rolling com `nmap`, `nikto`, `sqlmap`, `ffuf`, `nuclei` (templates em `/root/.local/nuclei-templates`), `whatweb`, `jq`, `seclists` (`/usr/share/seclists`), `gobuster`, `feroxbuster`, `httpx-toolkit`, `subfinder`, `dalfox`, `testssl.sh`, `hydra`, `wafw00f`, `commix`, `dnsx`, `naabu`, `katana`, `sslyze`. Workspace montado em `/work`.
- `zap`: OWASP ZAP em daemon. Proxy e API em `127.0.0.1:8080` (API sem key, só bind local).
- `db` / `redis` / `faraday-server` / `faraday-worker` / `faraday-beat`: dashboard Faraday em `127.0.0.1:5985`. Ver `faraday.md`.
