# Ferramentas (SAST, secrets, dependências, API/OAST)

Ferramentas incluídas na imagem `tools` (Kali rolling). Todas rodam dentro do container; salve saídas em `workers/<alvo>/evidence/<ferramenta>/`.

| Ferramenta | Uso principal | Origem na imagem |
|---|---|---|
| `semgrep` | SAST (PHP, JS/TS, etc.) | venv `/opt/semgrep` (`1.190.0`) |
| `trivy` | Vulnerabilidades, secrets e misconfig | pacote Kali |
| `gitleaks` | Segredos no código e histórico Git | pacote Kali |
| `syft` | SBOM (CycloneDX/SPDX/Syft JSON) | pacote Kali |
| `grype` | Vulnerabilidades a partir de SBOM/imagem | pacote Kali |
| `schemathesis` | Testes de API via OpenAPI/Swagger | venv `/opt/schemathesis` (`4.36.5`) |
| `interactsh-client` | OAST (callbacks out-of-band) | Go builder |
| `gau` | URLs públicas (Wayback/Common Crawl) | Go builder |
| `arjun` | Descoberta de parâmetros HTTP | pacote Kali |
| `impacket-scripts` | Protocolos Windows/AD (`impacket-*`) | pacote Kali |

## Análise de código e dependências

Monte a fonte em `/scan:ro` e as evidências em `/evidence`:

```bash
cd /home/dyegoalves/projetos/NexSecCyber
EVID="$PWD/workers/<alvo>/evidence"
mkdir -p "$EVID"/{semgrep,gitleaks,trivy,syft,grype}

# Semgrep
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp -e SEMGREP_SEND_METRICS=off \
  -v /caminho/fonte:/scan:ro -v "$EVID:/evidence" pentest-tools:local \
  semgrep scan --config=p/php --config=p/security-audit \
  --json --output=/evidence/semgrep/semgrep.json --quiet \
  --exclude vendor --exclude node_modules --exclude .git /scan

# Gitleaks (histórico Git)
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v /caminho/fonte:/scan:ro -v "$EVID:/evidence" pentest-tools:local bash -c \
  'git config --global --add safe.directory /scan && gitleaks detect --source /scan \
   --report-format json --report-path /evidence/gitleaks/gitleaks.json --exit-code 0'

# Trivy
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v /caminho/fonte:/scan:ro -v "$EVID:/evidence" pentest-tools:local \
  trivy fs --scanners vuln,secret,misconfig \
  --skip-dirs node_modules,vendor,target,dist,.git \
  --format json --output /evidence/trivy/trivy.json /scan

# Syft (SBOM) + Grype
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v /caminho/fonte:/scan:ro -v "$EVID:/evidence" pentest-tools:local bash -c \
  'syft dir:/scan --exclude "**/node_modules/**" --exclude "**/vendor/**" \
     -o syft-json=/evidence/syft/sbom.json && \
   grype sbom:/evidence/syft/sbom.json -o json > /evidence/grype/grype.json'
```

Dicas:

- `semgrep` falha se algum caminho não existir; passe só diretórios existentes e ajuste a linguagem/regras.
- `gitleaks` em repo montado `:ro` exige `safe.directory` (comando acima).
- Certificados autoassinados de dev podem aparecer como secret; confirme antes de virar achado.
- `trivy`/`grype` baixam bases na primeira execução; reserve timeout maior.
- `grype` reporta só o que está no SBOM; exclua diretórios de build para reduzir ruído.

## API, OAST, URLs e parâmetros

```bash
# Interactsh (OAST)
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$EVID:/evidence" pentest-tools:local \
  timeout 8 interactsh-client -v > /evidence/interactsh/interactsh.out 2> /evidence/interactsh/interactsh.err

# Gau — URLs públicas
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$EVID:/evidence" pentest-tools:local \
  timeout 60 gau --threads 2 --timeout 15 --retries 1 "<dominio>" > /evidence/gau/gau.txt 2> /evidence/gau/gau.err

# Arjun — parâmetros GET/POST
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$EVID:/evidence" pentest-tools:local \
  timeout 120 arjun -u "http://<alvo>/" -m GET -t 4 --stable -oJ /evidence/arjun/arjun.json

# Schemathesis — requer OpenAPI/Swagger
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  pentest-tools:local schemathesis run http://<alvo>/openapi.json --checks all

# Impacket (AD/Windows)
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  pentest-tools:local impacket-psexec -h
```

Dicas:

- Alvo no host: adicione `--add-host <host>:host-gateway` (ou use `host.docker.internal`).
- `schemathesis` só roda com schema OpenAPI/Swagger (`/openapi.json`, `/swagger.json`, `/api-docs`); 404 = não executado.
- `gau`/`arjun` podem estourar timeout atrás de WAF; registre o `rc` e trate como inconclusivo.
- `interactsh-client -v` imprime um payload OAST por sessão; sem interações, valida apenas conectividade.

## Registro no worker

- Evidências: `workers/<alvo>/evidence/<ferramenta>/` (ver [`evidencias.md`](../dashboard/evidencias.md)).
- Relatório parcial: `workers/<alvo>/reports/novas-ferramentas-<data>.md`.
- Achados confirmados: `workers/<alvo>/findings.json`; o dashboard sincroniza `workers/` automaticamente.

## Navegador headless

O [Obscura Browser](obscura.md) fica disponível na imagem `tools` (`obscura`/`obscura-worker`) para renderização, screenshots, scraping, CDP e MCP.
