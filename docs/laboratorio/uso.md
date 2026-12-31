# Uso

Guia rápido para preparar o ambiente, iniciar o laboratório e rodar os primeiros testes.

## Requisitos

| Item | Obrigatório | Observação |
|---|---|---|
| Docker Engine + Compose v2 | sim | containers rodam as ferramentas |
| Bash 4+, Git | sim | scripts e versionamento |
| Portas `8080`/`8787` livres | sim | ou defina `ZAP_PORT`/`DASHBOARD_PORT` |
| Espaço em disco | sim | imagem Kali + `seclists` |
| Go 1.27 + Node 24 | recomendado | dashboard local |
| OpenCode ou IA de preferência | recomendado | apoio na configuração, execução e análise |
| `curl`/`jq` | recomendado | testes de API/JSON |

```bash
docker --version && docker compose version
git --version && bash --version | head -1
go version && opencode --version
```

## Variáveis de ambiente (`.env`)

Modelo em [`.env.example`](https://github.com/DYSAIT/NexSecCyber/blob/main/.env.example); detalhes em [`seguranca.md`](seguranca.md#variaveis-de-ambiente).

```bash
cp .env.example .env
# edite DASHBOARD_USER, DASHBOARD_PASSWORD e ZAP_API_KEY
```

| Variável | Obrigatória | Padrão | Descrição |
|---|---|---|---|
| `TARGET` | não | — | Não usado; alvo ativo fica em `targets/targets.json` (dashboard **Target Workers**) |
| `DASHBOARD_PASSWORD` | sim | — | Senha do login do dashboard |
| `ZAP_API_KEY` | sim | — | API key do ZAP (`openssl rand -hex 16`) |
| `DASHBOARD_USER` | não | `admin` | Usuário do login do dashboard |
| `ZAP_PORT` | não | `8080` | Porta local do ZAP |
| `DASHBOARD_PORT` | não | `8787` | Porta local do dashboard |
| `DASHBOARD_ALLOWED_HOSTS` | não | — | Hosts extras aceitos no header `Host` (vírgula) |

O `.env` é lido linha a linha (`KEY=valor`); comandos não são executados e aspas externas são removidas (igual ao Compose).

## Início pelo `start.sh`

```bash
./start.sh https://alvo-autorizado.example
```

1. Exibe o aviso legal e lê `.env` (credenciais).
2. Resolve o alvo: argumento posicional (`./start.sh <URL>`, cadastra/ativa) ou alvo ativo em `targets/targets.json` (trocado no dashboard). Sem alvo ativo, aborta com aviso para cadastrar/selecionar e ativar um alvo.
3. Exige resposta `Yes` para confirmar autorização formal e valida `DASHBOARD_PASSWORD` e `ZAP_API_KEY`.
4. Cria `workers/<host-do-alvo>/`, copia `templates/projeto/` e registra o aceite em `.aceite-autorizacao.log`.
5. Rebuilda `tools` e `dashboard` (`docker compose --progress=auto build tools dashboard`).
6. Sobe `zap` e `dashboard` e abre o shell em `tools` com `TARGET` e `EVIDENCE_DIR=/work/workers/<host>`.

Trocar de alvo é direto no dashboard (**Target Workers** no menu lateral): ativar/adicionar já atualiza `targets/targets.json` sem alterar o filtro **Todos os workers**; o alvo ativo é global — o entrypoint da imagem `tools` lê `targets.json` a cada novo shell/container e exporta `TARGET` e `EVIDENCE_DIR` automaticamente (sem rodar `start.sh`); em shells Bash já abertos, `PROMPT_COMMAND` relê o JSON a cada prompt, então trocar o alvo no dashboard reflete no terminal aberto sem reiniciar. O `.env` não muda. A opção **Nenhum** limpa o alvo ativo; nesse caso o dashboard avisa, o `start.sh` e o entrypoint de `tools` recusam executar até cadastrar/selecionar e ativar um alvo, e shells abertos mostram `[ERRO] Nenhum Target Worker ativo...` e limpam `TARGET`/`EVIDENCE_DIR`.

Portas ocupadas? Sobrescreva no comando:

```bash
ZAP_PORT=8081 DASHBOARD_PORT=8788 ./start.sh
```

## Outros comandos

```bash
docker compose run --rm tools                  # shell avulso
docker compose up -d --build zap dashboard     # subir serviços
docker compose down                            # derrubar serviços
docker compose build tools                     # rebuild da imagem tools
docker compose build dashboard                 # rebuild do dashboard
```

## Exemplos de uso

```bash
# alvo na máquina host: use host.docker.internal
ffuf -w /usr/share/seclists/Discovery/Web-Content/common.txt -u http://host.docker.internal:3000/FUZZ -fc 404
nikto -h http://host.docker.internal:3000
nuclei -u http://host.docker.internal:3000 -severity low,medium,high,critical
sqlmap -u "http://host.docker.internal:3000/item?id=1" --batch --dbs

# ZAP como proxy (de dentro do container tools)
curl -x http://zap:8080 http://host.docker.internal:3000
```

Browser no host: proxy HTTP `127.0.0.1:8080` (ou `${ZAP_PORT}`). A API do ZAP exige key:

```bash
curl "http://127.0.0.1:8080/JSON/core/view/version/?apikey=$ZAP_API_KEY"
curl -H "X-ZAP-API-Key: $ZAP_API_KEY" http://127.0.0.1:8080/JSON/core/view/version/
```

O proxy não usa API key. Para o ZAP alcançar alvos no host, use `http://host.docker.internal:<porta>`.

## Build da imagem `tools`

O `Dockerfile` usa layers e cache BuildKit para rebuilds rápidos:

- `seclists` (~559 MB) em layer própria — mudanças nas ferramentas não a reinstalam.
- Ferramentas em layer separada, com cache de `apt` em `/var/cache/apt` e `/var/lib/apt/lists`.
- `commix` via clone do GitHub em `/opt/commix` (pacote do apt Kali quebrado), com symlink em `/usr/local/bin/commix`.
- Templates do `nuclei` atualizados em layer própria.

## Solução de problemas

| Sintoma | Ação |
|---|---|
| `Bind for 127.0.0.1:8080 failed` | pare o stack antigo ou use `ZAP_PORT=8081 DASHBOARD_PORT=8788 ./start.sh` |
| Aviso de network `pentest` antiga | a network é por projeto (`nexseccyber_pentest`); pare o stack antigo ou remova a órfã |
| `.env não encontrado` | crie `.env` a partir de `.env.example` |
| `Nenhum Target Worker ativo` | cadastre/selecione e ative um alvo no dashboard (**Target Workers**) ou rode `./start.sh <URL>` |
| `DASHBOARD_PASSWORD`/`ZAP_API_KEY não definido` | preencha as variáveis obrigatórias |
| `Linha inválida no .env` | use somente linhas `KEY=valor`; comentários `#` e linhas vazias são aceitos |
| Login do dashboard `401` | confira usuário/senha e recrie o container: `docker compose up -d --force-recreate dashboard` |
| ZAP API `404`/key inválida | envie `?apikey=...` ou header `X-ZAP-API-Key`; recrie o container após mudar a key |
| `tools` não vê o repositório | esperado: apenas `workers/` é montado em `/work/workers` |
