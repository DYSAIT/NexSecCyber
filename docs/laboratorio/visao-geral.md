# Laboratório — visão geral

NexSecCyber é um laboratório Docker para pentest web autorizado: ferramentas ofensivas em Kali rolling, OWASP ZAP como proxy/API local e dashboard próprio para consolidar achados e evidências por alvo.

## Componentes

| Componente | Papel | Onde |
|---|---|---|
| `tools` | executa recon, scanners, SAST, API/OAST e testes manuais | container Kali; monta só `workers/` |
| `zap` | proxy HTTP/HTTPS + API para spider/scan e interceptação | `127.0.0.1:8080` (`ZAP_PORT`) |
| `dashboard` | consolida `workers/`, achados, histórico e evidências | `127.0.0.1:8787` (`DASHBOARD_PORT`) |
| `start.sh` | valida autorização, prepara worker e sobe o ambiente | raiz do repositório |

## Arquitetura

```text
.env (TARGET, senhas, ZAP_API_KEY)
  └─ ./start.sh
       ├─ workers/<host>/          template + evidências (fora do Git)
       ├─ zap                      proxy/API local
       ├─ dashboard                Go + SQLite + frontend React embutido
       └─ tools                    shell Kali com EVIDENCE_DIR=/work/workers/<host>
```

- A network é criada por projeto (`nexseccyber_pentest`); containers acessam o host via `host.docker.internal`.
- `tools` não vê `.env`, código ou dashboard; apenas `workers/` é montado em `/work/workers`.
- `dashboard` lê `workers/` em somente leitura (`:ro`) e persiste o SQLite no volume `dashboard_data`.
- Ferramentas e imagens são fixadas por versão/digest; detalhes em [Segurança e hardening](seguranca.md).

## Estrutura do repositório

```text
.
├── Dockerfile            imagem Kali com ferramentas
├── docker-compose.yml    serviços tools, zap e dashboard
├── start.sh              entrada principal (autorização + subida)
├── templates/projeto/    findings.json, RELATORIO.md, CORRECOES.md
├── workers/              um diretório por alvo (gitignored)
├── dashboard/            backend Go + frontend React/Vite
├── scripts/              automação de changelog/release
├── docs/                 documentação MkDocs
└── .github/workflows/    CI e publicação de docs
```

## Fluxo de trabalho

1. Defina as credenciais no `.env` (modelo em `.env.example`); `TARGET` é opcional.
2. Rode `./start.sh https://alvo-autorizado.example` (cadastra/ativa o alvo) ou `./start.sh` usando o alvo ativo do dashboard (**Target Workers**) e confirme a autorização formal com `Yes`. Sem alvo ativo, a execução é bloqueada.
3. O script cria `workers/<host>/`, valida as variáveis, builda as imagens e abre o shell `tools`.
4. Execute recon/scans e salve as saídas em `workers/<alvo>/evidence/<ferramenta>/`.
5. Registre achados em `findings.json` ou `RELATORIO.md` (padrão em [Evidências](../dashboard/evidencias.md)).
6. Acompanhe e atualize os achados no [Dashboard](../dashboard/dashboard.md) em `http://127.0.0.1:8787`.

## Próximos tópicos

- [Uso](uso.md) — requisitos, `.env`, comandos e troubleshooting.
- [Serviços](servicos.md) — containers, ferramentas e rede.
- [Ferramentas](ferramentas.md) — SAST, secrets, SBOM, API/OAST.
- [Obscura Browser](obscura.md) — screenshots, scraping, CDP e MCP na imagem `tools`.
- [Segurança e hardening](seguranca.md) — controles, ZAP, supply chain e CI.
- [Checklist PHP legado](checklist-php-legado.md) — roteiro de teste autorizado.
- [Dashboard](../dashboard/dashboard.md) — visão geral, frontend, API e design system.
