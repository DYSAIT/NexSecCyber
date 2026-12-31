# Target Workers — alvo ativo global

O **Target Worker** é o alvo autorizado em uso no laboratório. O alvo ativo fica em um único JSON compartilhado entre o dashboard e os containers `tools`, permitindo trocar de alvo sem editar `.env` e sem rodar `start.sh`.

## Armazenamento

`targets/targets.json` na raiz do projeto (ignorado no Git):

```json
{
  "active": "https://alvo-autorizado.example/cursos/",
  "targets": [
    "https://alvo-autorizado.example/cursos/",
    "https://outro-alvo.example/"
  ]
}
```

- `targets`: lista de URLs cadastradas (sem duplicatas).
- `active`: URL ativa; `""` significa **Nenhum**.
- Montagens:
  - dashboard: `./targets:/config` (leitura/escrita; `DASHBOARD_TARGETS_DIR=/config`).
  - tools: `./targets:/work/targets:ro` (somente leitura).
- O `start.sh` cria `targets/` e aplica `chmod 0770`, exportando `TARGETS_GID` (padrão: `id -g` do usuário); o serviço `dashboard` entra no mesmo grupo via `group_add: ["${TARGETS_GID:-1000}"]`, permitindo escrita pelo processo non-root do container sem abrir a permissão para outros usuários.
- Escrita no dashboard é atômica (arquivo temporário com permissão `0644` + rename); o `start.sh` grava o JSON via `python3`.
- Escrita no dashboard é atômica (arquivo temporário + rename).

## Dashboard

- Entrada **Target Workers** no menu lateral (rail) abre o modal de gerenciamento.
- Modal:
  - campo para cadastrar URL (`http://` ou `https://`);
  - **Adicionar** cadastra e ativa;
  - lista com **Ativar** e **Remover**;
  - opção **Nenhum** limpa o alvo ativo;
  - alerta visual quando não há alvo ativo: “Cadastre um novo alvo ou selecione um já cadastrado e clique em Ativar para permitir execuções.”
- Trocar o alvo **não altera** o seletor de workers nem o filtro **Todos os workers**.
- O frontend atualiza o estado a cada 5 s (`GET /api/targets`), refletindo também mudanças feitas via `start.sh`/API.
- Exclusão do alvo ativo limpa `active`; exclusão de outro alvo mantém o ativo.

## Container `tools`

A imagem `tools` aplica o alvo ativo automaticamente:

- **Entrypoint** (`/usr/local/bin/nexsec-entrypoint`): em cada novo shell/container lê `/work/targets/targets.json` e exporta:
  - `TARGET`: URL ativa;
  - `EVIDENCE_DIR`: `/work/workers/<host>` (host extraído da URL, caracteres inválidos viram `_`).
- **Shell Bash interativo** (`/etc/profile.d/nexsec-target.sh` + `PROMPT_COMMAND`): relê o JSON a cada prompt; trocar no dashboard atualiza `TARGET`/`EVIDENCE_DIR` no shell já aberto, sem reiniciar.
- Sem alvo ativo (`active` vazio): o entrypoint recusa executar qualquer comando (`exit 1`) com `[ERRO] Nenhum Target Worker ativo. Cadastre ou selecione um alvo já cadastrado e clique em Ativar no dashboard (Target Workers).`
- Em shell Bash aberto que perde o alvo ativo: mostra o mesmo aviso uma vez, limpa `TARGET`/`EVIDENCE_DIR` (`unset`) e volta a exportar quando um alvo for ativado.
- `TARGET` no `.env` não é mais usado para definir o alvo; o alvo ativo vem exclusivamente de `targets.json`.

## `start.sh`

Precedência para definir `TARGET`:

1. argumento posicional: `./start.sh https://alvo` (registra e ativa no JSON);
2. `active` em `targets/targets.json` (dashboard/último `start.sh`);
3. sem alvo ativo: aborta com `[ERRO] Nenhum Target Worker ativo...` e instrução para cadastrar/selecionar e ativar no dashboard ou usar `./start.sh <URL>`.

O restante do fluxo usa o alvo resolvido para criar `workers/<host>/`, registrar o aceite e abrir `tools`.

## API

Endpoints autenticados (detalhes em [`api.md`](../dashboard/api.md)):

| Método | Rota | Corpo | Efeito |
|---|---|---|---|
| `GET` | `/api/targets` | — | retorna `{"active": "...", "targets": [...]}` |
| `POST` | `/api/targets` | `{"url": "https://...", "activate": true}` | cadastra e (por padrão) ativa |
| `POST` | `/api/targets/active` | `{"url": "https://..."}` ou `{"url": ""}` | define ativo ou **Nenhum** |
| `POST` | `/api/targets/remove` | `{"url": "https://..."}` | remove alvo cadastrado |

Validação: apenas `http`/`https` com host, sem credenciais, sem espaços/controles e até 2048 caracteres.

## Validação rápida

Sem alterar o alvo ativo:

```bash
# estado atual (JSON compartilhado)
cat targets/targets.json

# o próximo container/shell tools recebe o alvo ativo
docker compose run --rm --no-deps -T tools sh -c 'echo "$TARGET $EVIDENCE_DIR"'

# sem alvo ativo, tools e start.sh devem recusar execução (rc 1)
docker compose run --rm --no-deps -T tools true
./start.sh
```

No dashboard, abrir **Target Workers** deve mostrar o alvo atual marcado `ativo`, **Nenhum** disponível para limpar e, quando `active` está vazio, o alerta pedindo para cadastrar/selecionar e clicar em **Ativar**. Trocar o alvo no modal atualiza `targets.json` e reflete nos próximos containers `tools` e nos prompts de shells Bash já abertos.

## Segurança

- `/api/targets*` exige sessão, `Content-Type: application/json` e mesma origem.
- O JSON é local e fora do Git; `tools` monta `:ro` e não recebe `.env`.
- O dashboard continua sem socket Docker e sem escrita em `workers/`; só escreve em `/config` e no volume SQLite.
- O alvo ativo é apenas contexto operacional (`TARGET`/`EVIDENCE_DIR`); a confirmação de autorização continua obrigatória no `start.sh`.
