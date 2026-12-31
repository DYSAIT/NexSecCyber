---
layout: default
---

# Ferramentas extras (SAST, secrets, dependências, API/OAST)

Ferramentas adicionadas à imagem `tools` (Kali rolling). Todas rodam de dentro do container; salve saídas em `workers/<alvo>/evidence/<ferramenta>/`.

| Ferramenta | Uso principal | Origem na imagem |
|---|---|---|
| `semgrep` | SAST (PHP, JS/TS, etc.) | venv `/opt/semgrep` (`semgrep==1.190.0`) |
| `trivy` | Vulnerabilidades, secrets e misconfig em filesystem/imagem | pacote Kali |
| `gitleaks` | Segredos no código e histórico Git | pacote Kali |
| `syft` | SBOM (CycloneDX/SPDX/Syft JSON) | pacote Kali |
| `grype` | Vulnerabilidades a partir de SBOM/imagem | pacote Kali |
| `schemathesis` | Testes de API a partir de OpenAPI/Swagger | venv `/opt/schemathesis` (`schemathesis==4.36.5`) |
| `interactsh-client` | OAST (callbacks out-of-band) | Go builder |
| `gau` | URLs públicas (Wayback/Common Crawl/etc.) | Go builder |
| `arjun` | Descoberta de parâmetros HTTP | pacote Kali |
| `impacket-scripts` | Protocolos Windows/AD (`impacket-*`) | pacote Kali |

## Análise de código e dependências

Monte a fonte em `/scan:ro` e as evidências em `/evidence`:

```bash
cd /home/dyegoalves/projetos/NexSecCyber
EVID="$PWD/workers/<alvo>/evidence"
mkdir -p "$EVID"/{semgrep,gitleaks,trivy,syft,grype}

# Semgrep (ajuste linguagem e diretórios ao projeto)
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

# Trivy (vulns, secrets, misconfig)
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v /caminho/fonte:/scan:ro -v "$EVID:/evidence" pentest-tools:local \
  trivy fs --scanners vuln,secret,misconfig \
  --skip-dirs node_modules,vendor,target,dist,.git \
  --format json --output /evidence/trivy/trivy.json /scan

# Syft (SBOM) + Grype (vulns do SBOM)
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v /caminho/fonte:/scan:ro -v "$EVID:/evidence" pentest-tools:local bash -c \
  'syft dir:/scan --exclude "**/node_modules/**" --exclude "**/vendor/**" \
     -o syft-json=/evidence/syft/sbom.json && \
   grype sbom:/evidence/syft/sbom.json -o json > /evidence/grype/grype.json'
```

Dicas:
- `semgrep` com múltiplos caminhos falha se algum diretório não existir; passe apenas diretórios existentes.
- `gitleaks` em repositório montado `:ro` pode precisar de `safe.directory` (comando acima).
- Certificados autoassinados de exemplo (ex.: `tcpdf.crt`, certs de dev) aparecem como `private-key`/secret; confirmar antes de registrar como achado.
- `trivy`/`grype` baixam bases na primeira execução; reserve timeout maior.
- `grype` só reporta o que está no SBOM gerado pelo `syft`; exclua diretórios de build para reduzir ruído.

## API, OAST, URLs e parâmetros

```bash
# Interactsh (OAST) — deixe rodando durante o teste e verifique interações
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$EVID:/evidence" pentest-tools:local \
  timeout 8 interactsh-client -v > /evidence/interactsh/interactsh.out 2> /evidence/interactsh/interactsh.err

# Gau — URLs públicas do domínio
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$EVID:/evidence" pentest-tools:local \
  timeout 60 gau --threads 2 --timeout 15 --retries 1 "<dominio>" > /evidence/gau/gau.txt 2> /evidence/gau/gau.err

# Arjun — descoberta de parâmetros (GET/POST)
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$EVID:/evidence" pentest-tools:local \
  timeout 120 arjun -u "http://<alvo>/" -m GET -t 4 --stable -oJ /evidence/arjun/arjun.json

# Schemathesis — precisa de OpenAPI/Swagger acessível
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
  pentest-tools:local schemathesis run http://<alvo>/openapi.json --checks all

# Impacket (AD/Windows)
docker run --rm --user "$(id -u):$(id -g)" pentest-tools:local impacket-psexec -h
```

Dicas:
- Alvo no host: use `--add-host <host>:host-gateway` (ou `host.docker.internal`) no `docker run`.
- `schemathesis` só roda se houver schema OpenAPI/Swagger (`/openapi.json`, `/swagger.json`, `/api-docs`); se der 404, registre como não executado.
- `gau`/`arjun` podem estourar timeout em alvos lentos/atrás de WAF; registre o `rc` e trate como inconclusivo.
- `interactsh-client -v` imprime um payload OAST por sessão; sem interações, apenas valida conectividade.

## Registro no worker

- Evidências: `workers/<alvo>/evidence/<ferramenta>/` (ver `docs/evidencias.md`).
- Relatório parcial: `workers/<alvo>/reports/novas-ferramentas-<data>.md`.
- Achados confirmados: `workers/<alvo>/findings.json`; o dashboard sincroniza automaticamente `workers/`.
