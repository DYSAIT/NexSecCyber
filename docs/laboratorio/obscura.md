# Obscura Browser

Navegador headless em CLI para renderização de páginas, scraping, captura de screenshots, automação via CDP e servidor MCP. Incluído na imagem `tools` (versão 0.3.0, build **stealth** com TLS impersonation) em `/usr/local/bin/obscura`; também pode ser instalado no host em `~/.local/bin/obscura`. Não sobe como serviço separado do `docker-compose`.

> **Acesso à rede local:** por padrão o Obscura bloqueia `localhost`, faixas RFC1918 e link-local (proteção SSRF). Para acessar o laboratório local (`127.0.0.1`, `host.docker.internal`, `dashboard:8787`, `zap:8080`, rede privada), use `--allow-private-network` ou `OBSCURA_ALLOW_PRIVATE_NETWORK=1`. Use apenas em alvos autorizados.

## Comandos

| Comando | Função |
|---|---|
| `obscura fetch <url>` | renderiza uma página e exporta HTML, texto, Markdown, links, cookies, screenshot ou resultado de JS |
| `obscura scrape <urls...>` | renderiza várias URLs em paralelo e devolve JSON consolidado |
| `obscura serve` | expõe endpoint CDP em `127.0.0.1:9222` para Playwright/Puppeteer |
| `obscura mcp` | servidor MCP (stdio por padrão; `--http` para HTTP) para agentes |
| `obscura identity` | gerencia identidades nomeadas (proxy, User-Agent, timezone, geolocalização, perfil e cookies) |

Ajuda de qualquer comando: `obscura <comando> --help`; versão: `obscura --version`. No shell do container `tools`, `obscura` já está no `PATH`; do host, use `docker compose run --rm tools obscura ...`.

## `fetch`

Renderiza uma URL e exporta o resultado. Exemplos:

```bash
# Texto renderizado (útil para páginas com JS)
obscura fetch https://alvo.test/ --dump text --wait 2

# Markdown salvo em arquivo
obscura fetch https://alvo.test/ --dump markdown -o pagina.md

# HTML, links ou resposta bruta
obscura fetch https://alvo.test/ --dump html -o pagina.html
obscura fetch https://alvo.test/ --dump links
obscura fetch https://alvo.test/ --dump original -o resposta.bin

# Screenshot PNG da página estabilizada
obscura fetch https://alvo.test/ --screenshot evidencia.png --wait 2

# Executar JavaScript e extrair um elemento específico
obscura fetch https://alvo.test/ --selector "#login" --dump html
obscura fetch https://alvo.test/ -e "document.title"

# Dashboard dentro da rede do compose (do host: http://127.0.0.1:8787/)
obscura fetch http://dashboard:8787/ --allow-private-network --screenshot dashboard.png --wait 1

# Tráfego via OWASP ZAP do compose (do host: http://127.0.0.1:8080)
obscura fetch http://<alvo>/ --proxy http://zap:8080 --allow-private-network --dump text
```

Flags principais:

| Flag | Efeito |
|---|---|
| `--dump html\|text\|links\|markdown\|original\|assets\|cookies` | formato de saída (`original` ignora o browser e baixa o corpo bruto) |
| `--selector <css>` | limita o dump a um seletor CSS |
| `-e, --eval <js>` | executa JavaScript na página |
| `-s, --screenshot <arquivo>` | salva screenshot PNG |
| `-o, --output <arquivo>` | grava a saída em arquivo |
| `--wait <s>` | tempo máximo de espera pós-load (padrão adaptativo com teto de 5 s) |
| `--timeout <s>` | timeout da navegação (padrão 30 s) |
| `--wait-until <evento>` | evento de carga (padrão `load`) |
| `--file <arq>` + `--concurrency <n>` | modo lote a partir de lista de URLs; força `--dump original` |
| `--proxy <url>` | proxy HTTP(S), ex.: ZAP em `http://127.0.0.1:8080` |
| `--user-agent <ua>` | sobrescreve User-Agent |
| `--stealth` + `--platform <windows\|macos\|linux\|android\|host>` | modo stealth e fingerprint consistente |
| `--obey-robots` | respeita `robots.txt` antes de navegar |
| `--storage-dir <dir>` / `--identity <nome>` | diretório de cookies/storage ou identidade salva |
| `--allow-private-network` | libera loopback/RFC1918/link-local |
| `-q, --quiet` | suprime logs |

Lote de URLs:

```bash
obscura fetch --file urls.txt --dump original --concurrency 4 -o -
# urls.txt: uma URL por linha; linhas vazias e iniciadas por # são ignoradas
```

## `scrape`

Renderiza várias URLs em paralelo e retorna JSON (formato padrão `json`):

```bash
obscura scrape https://a.alvo.test/ https://b.alvo.test/ \
  --concurrency 4 --timeout 60

obscura scrape http://dashboard:8787/ --allow-private-network \
  -e "document.title" --quiet
```

Opções: `-e/--eval`, `--concurrency` (padrão 10), `--format` (padrão `json`), `--timeout` (padrão 60), `--proxy`, `--user-agent`, `--stealth`, `--obey-robots`, `--allow-private-network`, `--identity`, `-q/--quiet`.

## `serve` (CDP)

Sobe um endpoint Chrome DevTools Protocol para conectar Playwright, Puppeteer ou cliente CDP:

```bash
# Endpoint em http://127.0.0.1:9222
obscura serve --port 9222 --quiet

# Mais workers e reciclagem por memória/tempo
obscura serve --workers 2 --worker-max-rss 512 --worker-max-age 600
```

Opções úteis: `--host` (padrão `127.0.0.1`), `--port` (`9222`), `--workers` (`1`), `--max-connections` (`128` por worker), `--worker-max-connections`, `--worker-max-rss <MB>`, `--worker-max-age <s>`, `--ready-file <caminho>`, `--proxy`, `--user-agent`, `--stealth`, `--allow-private-network`, `--identity`, `--font-dir`, `--allow-file-access`.

Exemplo com Playwright:

```js
const browser = await chromium.connectOverCDP('http://127.0.0.1:9222');
const page = await browser.newPage();
await page.goto('http://127.0.0.1:8787/');
await page.screenshot({ path: 'dashboard.png' });
await browser.close();
```

`--allow-file-access` vem desligado por padrão (evita leitura arbitrária de arquivos locais via CDP); habilite só em teste local confiável.

## `mcp`

Expõe o navegador como ferramentas MCP para agentes:

```bash
# stdio (registre o comando no cliente MCP)
obscura mcp --slim

# HTTP local
obscura mcp --http --host 127.0.0.1 --port 3000 --allow-private-network
```

`--slim` anuncia um conjunto compacto de ferramentas para tarefas básicas de agente. Aceita também `--proxy`, `--user-agent`, `--stealth`, `--platform`, `--obey-robots`, `--allow-private-network`, `--identity` e `--font-dir`. Mantenha o bind em `127.0.0.1` e libere a rede privada apenas quando o agente precisar acessar alvos locais do laboratório.

Exemplo de configuração stdio em cliente MCP:

```json
{
  "mcpServers": {
    "obscura": {
      "command": "obscura",
      "args": ["mcp", "--slim"]
    }
  }
}
```

## Identidades

Identidades agrupam proxy, perfil de browser, User-Agent, timezone, geolocalização, seed de fingerprint e armazenamento de cookies/`localStorage`:

```bash
# Perfis de browser disponíveis (índice, OS e User-Agent)
obscura identity profiles

# Criar identidade
obscura identity add lab \
  --profile 0 \
  --proxy http://127.0.0.1:8080 \
  --user-agent "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36" \
  --timezone America/Sao_Paulo \
  --geolocation "-23.55,-46.63" \
  --stealth --platform linux

# Gerenciar e usar
obscura identity list
obscura identity show lab
obscura fetch http://<alvo>/ --identity lab --allow-private-network --dump text
obscura identity remove lab
```

- `--force` substitui uma identidade existente mantendo o storage.
- Senha de proxy pode ser passada como `${VAR}` para ser lida do ambiente em tempo de execução.
- Por padrão os dados ficam em `~/.config/obscura/identities/<nome>/storage`; não commite cookies ou storage de sessão.
- `--identity` é global e funciona em `fetch`, `scrape`, `serve` e `mcp`; flags explícitas sobrescrevem os valores da identidade.

## Combinação com outras ferramentas

- **ZAP como proxy:** `obscura fetch "$TARGET" --proxy http://zap:8080 --allow-private-network` dentro de `tools`. O ZAP faz MITM de HTTPS; para evitar `CERTIFICATE_VERIFY_FAILED`, exporte o certificado raiz do ZAP e aponte `SSL_CERT_FILE`:

  ```bash
  # No host: baixe o certificado raiz do ZAP para a pasta de evidências
  KEY=$(grep '^ZAP_API_KEY=' .env | cut -d= -f2-)
  OUT=workers/<alvo>/evidence/obscura
  mkdir -p "$OUT"
  curl -fsS "http://127.0.0.1:8080/OTHER/core/other/rootcert/?apikey=$KEY" -o "$OUT/zap-ca.pem"

  # No container tools
  SSL_CERT_FILE=/work/$OUT/zap-ca.pem obscura fetch "$TARGET" \
    --proxy http://zap:8080 --allow-private-network --screenshot "$OUT/evidencia.png"
  ```

  Valide o tráfego pelo histórico do ZAP (`/JSON/core/view/urls/`, `/JSON/core/view/messages/`).

- **httpx/ffuf/nuclei:** descubra URLs com `--dump links`/`--dump assets` e alimente os scanners:

  ```bash
  obscura fetch "$TARGET" --dump links | cut -f1 | sort -u > urls.txt
  httpx-toolkit -silent -status-code -title < urls.txt
  ```

- **Playwright/Puppeteer:** `obscura serve --port 9222` e conecte via CDP para fluxos autenticados, cliques e capturas.
- **Agentes de IA:** `obscura mcp --slim` (stdio) ou `--http` em loopback; combine com `llms.txt`/`llms-full.txt` para documentação.
- **Análise de JS/segredos:** baixe bundles com `--dump assets`/`--dump original` e rode `semgrep`/`gitleaks`/`trivy` nos arquivos.
- **Dashboard:** salve saídas em `workers/<alvo>/evidence/obscura/`; o dashboard indexa automaticamente.

Limite: challenge interativo de Cloudflare/WAF (ex.: Turnstile) não é contornado pelo Obscura — a combinação serve para descoberta, tráfego assistido e evidência; conteúdo real exige acesso/sessão autorizada.

## Boas práticas no laboratório

- Use somente em aplicações próprias ou com autorização expressa; registre evidências em `workers/<alvo>/evidence/obscura/` quando fizer parte do teste.
- Prefira `--dump text`/`--dump markdown` para leitura e `--screenshot` para evidência visual; use `--dump original` apenas para baixar recurso bruto.
- Evite expor `serve`/`mcp` em interfaces públicas; o padrão já escuta em `127.0.0.1`.
- Cookies e `localStorage` de identidades podem conter sessões válidas: mantenha fora do Git e descarte ao terminar o engajamento.
- `--obey-robots` é opcional em pentest autorizado; em alvos de terceiros, respeite as regras aplicáveis.
- Ferramentas e comandos do laboratório em container continuam em [Ferramentas](ferramentas.md).
