# Dashboard

Dashboard local de vulnerabilidades e evidências: backend Go + SQLite lendo `workers/<projeto>/` e frontend React (Vite) embutido no binário, sem DB externo e sem CDN.

## Tópicos do dashboard

- [Frontend (React/Vite)](frontend.md) — componentes, estado, interações, persistência e build.
- [Design system](design-system.md) — tokens, temas, layout, componentes e acessibilidade.
- [API e sincronização](api.md) — endpoints, modelo de dados, sync e banco SQLite.
- [Evidências](evidencias.md) — estrutura de pastas, `findings.json` e tags de acessibilidade.
- [Target Workers](../laboratorio/targets.md) — alvo ativo global em `targets/targets.json`, gerenciado pelo dashboard.
- Achados usam número global sequencial `#1..#N` exibido no dashboard; busca exata por `#N` e `GET /api/findings/<number>`.
- [Workers](workers.md) — organização por alvo e log de autorização.

## Rodar

Em container (recomendado):

```bash
docker compose up -d --build dashboard    # http://127.0.0.1:8787
```

O `dashboard/Dockerfile` é multi-stage: Node builda o React, Go embute `web/dist` em binário estático (`alpine`) e roda como usuário `app` (UID `10001`). O compose monta `./workers` como leitura (`:ro`), persiste o SQLite no volume `dashboard_data` (`/data/workers.db`) e publica a porta só em `127.0.0.1`.

Local (sem container):

```bash
cd dashboard/web && npm ci && npm run build
cd dashboard && DASHBOARD_PASSWORD=sua-senha-forte go run .   # http://127.0.0.1:8787
```

`DASHBOARD_PASSWORD` é obrigatória; `DASHBOARD_USER` é opcional (padrão `admin`). Flags: `--host` (padrão `127.0.0.1`), `--port` (`8787`), `--workers` (`workers`), `--db` (`dashboard/workers.db`).

## Verificação rápida

```bash
docker compose ps dashboard
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8787/
curl -s -c /tmp/nexsec.cookie -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"sua-senha-forte"}' http://127.0.0.1:8787/api/login
curl -s -b /tmp/nexsec.cookie http://127.0.0.1:8787/api/data | jq '{projects: (.projects|length), findings: (.findings|length), files: (.files|length)}'
```

Resposta esperada: container `Up`, HTTP `200` e contagens coerentes com `workers/`.

## Arquitetura

```text
workers/<projeto>/
  ├─ findings.json | RELATORIO.md ──► syncWorkers() (store.go)
  ├─ evidence/ reports/          ──► files (sha256, mtime, tool)
  └─ SQLite (workers.db)         ──► GET /api/data ──► React App
```

- `watchWorkers` (`main.go`) verifica `workers/` a cada 2 s; a UI consulta `/api/data` a cada 3 s.
- O frontend controla login/sessão, filtros, detalhe, evidências, histórico e anotações; detalhes em [Frontend](frontend.md).
- Autenticação, headers, validação de `Host`/`Origin`, `/file` seguro e volume restrito estão em [Segurança e hardening](../laboratorio/seguranca.md#dashboard).

## Testes e build

```bash
cd dashboard && go test ./... && go vet ./...
cd dashboard/web && npm ci && npm run build
```

## Solução de problemas

- **`attempt to write a readonly database`**: volume antigo com dono root. Recrie o volume (`docker compose down dashboard && docker volume rm nexseccyber_dashboard_data && docker compose up -d dashboard`) ou ajuste o dono: `docker run --rm -v nexseccyber_dashboard_data:/data alpine chown -R 10001:10001 /data`.
- **`dashboard/web/dist` ausente**: rode `npm ci && npm run build` em `dashboard/web` antes do `go run`/`go build`.
- **Login `401` / sessão expirada**: confira `.env`, recrie o container se mudou variáveis; sessões ficam em memória.
- **Erro ao carregar `/api/data`**: verifique no DevTools se retorna `200` ou `401`; a UI mostra botão **Tentar novamente**.
- **Alterações em `web/`, Go ou `Dockerfile`**: rebuild com `docker compose up -d --build dashboard`.
