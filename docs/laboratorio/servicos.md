# Serviços

Ambiente Docker isolado com WSTG e ferramentas de pentest.

| Serviço | Função | Porta local |
|---|---|---|
| `tools` | Kali rolling com ferramentas ofensivas; monta apenas `workers/` em `/work/workers` | — |
| `zap` | OWASP ZAP em daemon (proxy + API) | `8080` (`ZAP_PORT`) |
| `dashboard` | Dashboard Go + React/SQLite | `8787` (`DASHBOARD_PORT`) |

## Ferramentas no `tools`

- **Web/scan:** `nmap`, `nikto`, `sqlmap`, `ffuf`, `gobuster`, `feroxbuster`, `whatweb`, `nuclei`, `dalfox`, `commix`, `wafw00f`, `testssl.sh`, `sslyze`.
- **Recon/URLs:** `httpx-toolkit`, `subfinder`, `dnsx`, `naabu`, `katana`, `gau`, `arjun`.
- **Auth/API/OAST:** `hydra`, `schemathesis`, `interactsh-client`.
- **Código/dependências/segredos:** `semgrep`, `trivy`, `gitleaks`, `syft`, `grype`.
- **Windows/AD:** `impacket-scripts` (`impacket-*`).
- **Wordlists:** `seclists` em `/usr/share/seclists`.

Comandos e exemplos em [ferramentas.md](ferramentas.md). Navegador headless na imagem `tools`: [Obscura Browser](obscura.md).

## Rede e segurança

- Network criada por projeto (`<projeto>_pentest`, padrão `nexseccyber_pentest`), sem conflito entre stacks.
- Containers usam `host-gateway` para acessar alvos no host via `host.docker.internal`.
- API do ZAP exige `ZAP_API_KEY` e aceita apenas faixas privadas Docker/localhost.
- `tools` não acessa `.env`, código ou `dashboard/`.
- Variáveis obrigatórias no `.env`: `DASHBOARD_PASSWORD` e `ZAP_API_KEY`. O alvo ativo global fica em `targets/targets.json` (ver [`targets.md`](targets.md)) e é obrigatório para executar `start.sh`/`tools`; `tools` monta `./targets:/work/targets:ro` e lê o alvo no entrypoint/shell.

Detalhes em [`seguranca.md`](seguranca.md).
