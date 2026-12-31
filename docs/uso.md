---
layout: default
---

# Uso

## Requisitos e checagem

```bash
docker --version
docker compose version
git --version
bash --version | head -1
go version               # recomendado (dashboard/testes locais)
opencode --version       # recomendado (IA para configuracao, execucao, resultados e /release)
```

Requisitos obrigatórios: Docker Engine + Compose v2, Bash 4+, Git, portas `8080`/`8787` livres (ou `ZAP_PORT`/`DASHBOARD_PORT`) e espaço em disco para a imagem Kali + `seclists`. Recomendados: Go 1.27 + Node 24 (dashboard local), **OpenCode como IA recomendada (ou sua IA preferida/usual)** com modelo pago ou gratuito (*free*) — auxilia na configuração, execução e análise dos resultados das ferramentas —, `curl`/`jq`. Ferramentas de pentest rodam nos containers.

## Variáveis de ambiente (`.env`)

Modelo em [`.env.example`](https://github.com/DYSAIT/NexSecCyber/blob/main/.env.example); explicação completa em [`seguranca.md`](seguranca.md#variáveis-de-ambiente).

```bash
cp .env.example .env
# edite TARGET, DASHBOARD_USER, DASHBOARD_PASSWORD e ZAP_API_KEY
```

| Variável | Obrigatória | Padrão | Descrição |
|---|---|---|---|
| `TARGET` | sim | — | URL do alvo autorizado |
| `DASHBOARD_PASSWORD` | sim | — | Senha do login do dashboard |
| `ZAP_API_KEY` | sim | — | API key do ZAP (`openssl rand -hex 16`) |
| `DASHBOARD_USER` | não | `admin` | Usuário do login do dashboard |
| `ZAP_PORT` | não | `8080` | Porta local do ZAP |
| `DASHBOARD_PORT` | não | `8787` | Porta local do dashboard |
| `DASHBOARD_ALLOWED_HOSTS` | não | — | Hosts extras aceitos no header `Host` (vírgula) |

O `.env` é lido linha a linha (`KEY=valor`); comandos dentro do arquivo não são executados e aspas externas são removidas (igual ao Compose).

## Início pelo `start.sh`

```bash
./start.sh
```

O fluxo do script:

1. Exibe o aviso legal de uso autorizado e pergunta `Você possui autorização formal para testar o alvo? [Yes/No]:`. Só `Yes` (maiúsculas/minúsculas indiferentes) prossegue; qualquer outra resposta cancela com código 1.
2. Lê `.env` sem executar comandos (apenas linhas `KEY=valor`) e exige `TARGET`, `DASHBOARD_PASSWORD` e `ZAP_API_KEY` definidos.
3. Cria `workers/<host-do-alvo>/`, copia o template de `templates/projeto/` (arquivos existentes não são sobrescritos) e registra data/hora UTC, alvo, operador e `confirmacao=Yes` em `workers/<alvo>/.aceite-autorizacao.log`.
4. Mostra `[build]` e executa `docker compose --progress=auto build tools dashboard` (rebuilda as imagens garantindo Kali/ferramentas, Go e React atuais, exibindo o progresso do BuildKit).
5. Mostra `[start]`, sobe `zap` e `dashboard` com `docker compose up -d zap dashboard` e abre o shell interativo no container `tools` (`[tools]`), com `EVIDENCE_DIR=/work/workers/<host>`.

Portas do host ocupadas? Sobrescreva via variáveis de ambiente (o compose também as usa):

```bash
ZAP_PORT=8081 DASHBOARD_PORT=8788 ./start.sh
```

## Outros comandos

```bash
# shell interativo avulso
docker compose run --rm tools

# subir/derrubar só os serviços (--build garante dashboard atualizado)
docker compose up -d --build zap dashboard
docker compose down

# rebuild da imagem tools
docker compose build tools
docker compose build dashboard
```

## Exemplos de uso (alvos locais/autorizados)

```bash
# alvo rodando na sua máquina: use host.docker.internal
ffuf -w /usr/share/seclists/Discovery/Web-Content/common.txt -u http://host.docker.internal:3000/FUZZ -fc 404
nikto -h http://host.docker.internal:3000
nuclei -u http://host.docker.internal:3000 -severity low,medium,high,critical
sqlmap -u "http://host.docker.internal:3000/item?id=1" --batch --dbs

# usando ZAP como proxy (de dentro do container tools)
curl -x http://zap:8080 http://host.docker.internal:3000
```

Browser na máquina host: proxy HTTP `127.0.0.1:8080` (ou `${ZAP_PORT}`). API exige `ZAP_API_KEY`:

```bash
curl "http://127.0.0.1:8080/JSON/core/view/version/?apikey=$ZAP_API_KEY"
curl -H "X-ZAP-API-Key: $ZAP_API_KEY" http://127.0.0.1:8080/JSON/core/view/version/
```

Sem key a API é recusada. O proxy não usa API key. Para o ZAP alcançar alvo no host, acesse `http://host.docker.internal:<porta>` no browser (o serviço `zap` já tem `host-gateway`).

## Build da imagem `tools`

```bash
docker compose build tools
```

O `Dockerfile` separa camadas para builds rápidos:

- **`seclists`** (~559 MB) primeiro, em layer própria — mudar ferramentas depois não reinstala `seclists`.
- **Ferramentas** (`nmap`, `ffuf`, `gobuster`, `wafw00f`, etc.) em layer seguinte.
- **Cache mounts** BuildKit em `/var/cache/apt` e `/var/lib/apt/lists` — pacotes `.deb` reutilizados entre builds.
- **`commix`** via clone do GitHub em `/opt/commix` (pacote do apt Kali quebrado, `ImportError entry_point`), symlink `/usr/local/bin/commix` com shebang `python3`.
- `nuclei -update-templates` em layer própria.

Resultado: rebuild sem mudanças ~1,5 s; adicionar/remover ferramenta ~6 s quando só a layer final muda (não rebaixa `seclists`).

## Solução de problemas

- **`Bind for 127.0.0.1:8080 failed: port is already allocated`**: outra instância/stack está usando a porta. Pare o stack antigo (`docker ps` + `docker stop <container>`) ou use `ZAP_PORT=8081 DASHBOARD_PORT=8788 ./start.sh`.
- **Aviso de network `pentest` de outro projeto**: a network agora é criada por projeto (`nexseccyber_pentest`); se houver stack antigo rodando, pare-o ou remova a network órfã com `docker network rm pentest` após confirmar que ninguém a usa.
- **`.env não encontrado` / `TARGET não definido`**: crie `.env` a partir de `.env.example` com `TARGET=<url autorizada>`.
- **`DASHBOARD_PASSWORD não definido` / `ZAP_API_KEY não definido`**: preencha as variáveis obrigatórias no `.env` (veja tabela acima).
- **`Linha inválida no .env`**: o `start.sh` só aceita linhas `KEY=valor` (comentários `#` e linhas vazias são ignorados).
- **Login do dashboard retorna `401`**: confira `DASHBOARD_USER`/`DASHBOARD_PASSWORD` e se o container foi recriado após mudar o `.env` (`docker compose up -d --force-recreate dashboard`). Sessões ficam em memória: reiniciar o container exige novo login.
- **ZAP API `404`/erro de API key**: envie `?apikey=$ZAP_API_KEY` ou header `X-ZAP-API-Key`; confira se o container `zap` foi recriado após definir `ZAP_API_KEY`.
- **`tools` não vê o repositório**: esperado — só `workers/` é montado em `/work/workers`; use `/work/workers/<alvo>` para evidências.
