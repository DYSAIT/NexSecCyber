# Segurança e hardening

Controles aplicados ao laboratório (dashboard, ZAP, containers, scripts e CI). Para reportar vulnerabilidade no projeto, ver [`SECURITY.md`](https://github.com/DYSAIT/NexSecCyber/blob/main/SECURITY.md).

## Variáveis de ambiente

Arquivo `.env` na raiz (modelo em [`.env.example`](https://github.com/DYSAIT/NexSecCyber/blob/main/.env.example), fora do Git). O `start.sh` aceita apenas linhas `KEY=valor` e não executa comandos do arquivo.

| Variável | Obrigatória | Padrão | Descrição |
|---|---|---|---|
| `TARGET` | não | — | Não usado; alvo ativo fica em `targets/targets.json` (dashboard **Target Workers**) |
| `DASHBOARD_USER` | não | `admin` | Usuário do login do dashboard |
| `DASHBOARD_PASSWORD` | sim | — | Senha do dashboard |
| `ZAP_API_KEY` | sim | — | API key do ZAP (`openssl rand -hex 16`) |
| `ZAP_PORT` | não | `8080` | Porta local do proxy/API ZAP (`127.0.0.1`) |
| `DASHBOARD_PORT` | não | `8787` | Porta local do dashboard (`127.0.0.1`) |
| `DASHBOARD_ALLOWED_HOSTS` | não | — | Hosts extras aceitos no header `Host` (vírgula) |
| `EVIDENCE_DIR` | não | `/work/workers/<host>` | Definida pelo `start.sh` no container `tools` |

```bash
cp .env.example .env
# edite DASHBOARD_USER, DASHBOARD_PASSWORD e ZAP_API_KEY
openssl rand -hex 16   # gera API key forte para o ZAP
```

## Dashboard

### Autenticação

- Login via `POST /api/login` com `DASHBOARD_USER`/`DASHBOARD_PASSWORD`; senha vira hash PBKDF2-SHA256 (210.000 iterações, salt aleatório) apenas em memória.
- Sessão: token aleatório de 32 bytes no cookie `nexsec_session` (`HttpOnly`, `SameSite=Strict`, `Path=/`, `Max-Age` 12 h, `Secure` atrás de HTTPS), invalidada no logout.
- Força bruta: bloqueio de 5 min após 5 falhas por IP (`429` + `Retry-After`); comparação em tempo constante.
- Sessões em memória: reiniciar o container exige novo login; expiradas são limpas a cada login.
- O bloqueio por IP atende ao uso local; atrás de NAT/rede Docker, clientes compartilham o IP do gateway.
- `/api/*` e `/file` retornam `401` sem sessão válida (exceto `/api/login`, `/api/logout`, `/api/session`).

### Dados e sincronização

- `findings.json` com achados tem prioridade; vazio (`[]`) ou ausente usa `RELATORIO.md` (`## Achados`).
- Campo `id` estável preserva status, notas e histórico ao editar o título; sem `id`, a chave deriva do título.
- Achados que somem da fonte são arquivados (`archived=1`), não excluídos, e reaparecem com o mesmo ID/status/histórico.
- Severidades em português (`Alta`/`Média`/`Baixa`/`Crítica`) são reconhecidas; o CVSS do Markdown ignora o prefixo de versão (`CVSS:3.1/...`) e extrai o score.
- JSON inválido é logado e ignorado, sem afetar outros projetos nem o boot.
- Symlinks em `workers/` são ignorados no sync; `/file` valida o caminho resolvido.
- SHA-256 de arquivo só é recalculado quando tamanho ou mtime mudam.

### Hardening HTTP

- `Host` aceito apenas para `localhost`, `127.0.0.1`, `::1` ou `DASHBOARD_ALLOWED_HOSTS`.
- Requisições não-GET com `Origin` de outro host são rejeitadas (`403`); ausência de `Origin` é permitida para clientes locais/CLI.
- Mutações exigem `Content-Type: application/json` (`415`) e corpo limitado a 1 MB.
- Headers: CSP restritiva (`default-src 'self'`, `script-src 'self'`, `object-src 'none'`, `base-uri 'none'`, `frame-ancestors 'self'`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, `Referrer-Policy: no-referrer`, `Cross-Origin-Resource-Policy: same-origin`.
- `/file`: path validado dentro de `workers/<projeto>` (symlinks resolvidos); HTML/texto servido como `text/plain; charset=utf-8`; `CSP sandbox` + `nosniff` também em SVG/imagens.
- Porta publicada apenas em `127.0.0.1`; container roda como usuário não-root (`app`, UID 10001).

### Fluxo de login (UI)

1. Tela de login com **Usuário** (pré-preenchido `admin`) e **Senha**.
2. Sucesso carrega `/api/data` e mantém auto-sync de 3 s.
3. **Sair** no topo executa logout e volta ao login.
4. Sessão expirada/reiniciada faz o próximo poll receber `401` e voltar ao login.

## ZAP

- `ZAP_API_KEY` obrigatória, passada via `-config api.key=...`.
- API restrita por regex a faixas privadas Docker (`10.*`, `172.16-31.*`, `192.168.*`), `127.*`, `localhost` e `zap`.
- Porta publicada apenas em `127.0.0.1:${ZAP_PORT:-8080}`; proxy HTTP/HTTPS não exige API key.

```bash
curl "http://127.0.0.1:8080/JSON/core/view/version/?apikey=$ZAP_API_KEY"
curl -H "X-ZAP-API-Key: $ZAP_API_KEY" http://127.0.0.1:8080/JSON/core/view/version/
```

Sem key, a API recusa (`API key incorrect or not supplied`).

## Containers e supply chain

- `tools` monta `./workers:/work/workers` e `./targets:/work/targets:ro` (entrypoint lê `targets.json` e exporta `TARGET`/`EVIDENCE_DIR`); `dashboard` monta `./workers` como `:ro`, `./targets:/config` para o cadastro/alvo ativo e persiste SQLite no volume `dashboard_data`. `targets/` é ignorado no Git; o `start.sh` cria o diretório com `0770` e o serviço `dashboard` acessa pelo grupo via `group_add` (`TARGETS_GID`, padrão `1000`).
- Imagens fixadas por digest: `kalilinux/kali-rolling`, `ghcr.io/zaproxy/zaproxy:stable`, `node:24-alpine`, `golang:1.27-alpine`, `alpine:3.22`.
- `commix` fixado no commit `e2530c4385fac2a4ca89abea7859a89a58789053`; templates `nuclei` na tag `v10.5.5`.
- Frontend: `quill` fixado em `2.0.2`; `npm ci` usa o lockfile.
- Actions do GitHub fixadas por SHA (`actions/checkout`, `actions/setup-go`, `actions/setup-node`).

## Scripts e CI

- `start.sh` não usa `source .env`: aceita só `KEY=valor`, ignora vazias/comentários, remove aspas externas e rejeita linhas inválidas; valida `DASHBOARD_PASSWORD` e `ZAP_API_KEY`, e resolve `TARGET` por argumento posicional ou `targets/targets.json` (dashboard); sem alvo ativo, aborta com aviso.
- `.github/workflows/ci.yml` (push/PR em `main`/`develop`): build do frontend, `go test ./...`, `go vet ./...` e `shellcheck start.sh scripts/*.sh`. Scripts *sourced* (como `scripts/tools-shell.sh`, carregado em `/etc/profile.d/`) declaram `# shellcheck shell=bash` no topo em vez de shebang.
- `.github/workflows/release.yml`: tags `v*.*.*` atualizam `CHANGELOG.md` na `main` e criam a GitHub Release.

## Avaliações externas

O histórico completo está em [`docs/desenvolvimento/avaliacoes/`](https://github.com/DYSAIT/NexSecCyber/tree/main/docs/desenvolvimento/avaliacoes). Itens técnicos apontados já endereçados: autenticação/sessão/lockout, CSRF/`Origin`/`Content-Type`, allowlist de `Host`, `/file` seguro, ZAP com API key, `tools` restrito a `workers/`, imagens/actions fixadas, CI com testes/lint, parser seguro do `.env`, fallback `RELATORIO.md`, `id` estável/arquivamento, severidade PT/CVSS, isolamento de JSON inválido, symlinks/hash e versões fixas de Quill/nuclei.
