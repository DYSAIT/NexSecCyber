# Dashboard — API e sincronização

Backend HTTP em Go (`dashboard/main.go`, `dashboard/store.go`, `dashboard/auth.go`) com SQLite local via `modernc.org/sqlite` (sem CGO). Serve o frontend embutido, expõe a API JSON, abre evidências e mantém o banco sincronizado com `workers/`.

## Convenções

- Base local: `http://127.0.0.1:8787`.
- Respostas JSON usam `Content-Type: application/json; charset=utf-8` e `Cache-Control: no-store`.
- Mutações (`POST`/`DELETE`) exigem `Content-Type: application/json` (`415` caso contrário) e corpo limitado a 1 MB.
- Endpoints `/api/*` e `/file` exigem sessão válida (`401` sem cookie); exceções: `/api/login`, `/api/logout`, `/api/session`.
- Requisições não-GET com `Origin` de outro host retornam `403`.
- `Host` aceito: `localhost`, `127.0.0.1`, `::1` ou `DASHBOARD_ALLOWED_HOSTS`.
- Erros retornam `{"error":"mensagem"}`.

## Endpoints

<div class="api-endpoints" markdown="1">

| Método | Rota | Corpo / parâmetros | Resposta |
|---|---|---|---|
| `GET` | `/` | — | `index.html` do frontend embutido |
| `GET` | `/logo-light.png`, `/logo-dark.png` | — | logos do sidebar |
| `POST` | `/api/login` | `{"username": "...", "password": "..."}` | `{"ok": true}` + cookie de sessão |
| `POST` | `/api/logout` | `{}` | `{"ok": true}`; invalida sessão |
| `GET` | `/api/session` | — | `{"authenticated": bool}` |
| `GET` | `/api/data` | — | `projects`, `findings`, `files`, `history`, `statuses` |
| `GET` | `/api/findings/<number>` | — | retorna o achado pelo `number` global sequencial (`404` se não existir) |
| `POST` | `/api/sync` | `{}` | `{"projects": n, "findings": n, "files": n}` |
| `GET` | `/api/targets` | — | `{"active": "<url>", "targets": ["<url>"]}` (`targets.json` em `DASHBOARD_TARGETS_DIR`) |
| `POST` | `/api/targets` | `{"url": "https://...", "activate": true}` | adiciona/atualiza alvo e ativa; retorna estado |
| `POST` | `/api/targets/active` | `{"url": "https://..."}` ou `{"url": ""}` | define alvo ativo ou **Nenhum** (`404` se não cadastrado) |
| `POST` | `/api/targets/remove` | `{"url": "https://..."}` | remove alvo; limpa ativo se era o removido |
| `POST` | `/api/findings/<id>/status` | `{"status": "closed", "note": "...", "note_only": false}` | `{"ok": true, "status": "closed"}` |
| `POST` | `/api/history/<id>` | `{"note": "..."}` | `{"ok": true}` |
| `DELETE` | `/api/history/<id>` | — | `{"ok": true}` |
| `GET` | `/file` | query `project=<p>`, `path=<relpath>` | conteúdo do arquivo com validação de path e headers de segurança |

</div>

Armazenamento do alvo ativo: `targets.json` em `DASHBOARD_TARGETS_DIR` (`/config` no compose, host `./targets`), escrito de forma atômica e compartilhado com `tools`. Fluxo completo em [`targets.md`](../laboratorio/targets.md).

Status aceitos: `open`, `closed`, `re-opened`, `risk-accepted`; aliases `close`, `reopen`/`reopened`, `re-open`, `risk-accept` e `risk-acepto` são normalizados.

## Modelo de `/api/data`

```json
{
  "projects": [{"id": 1, "name": "exemplo.test", "target": "exemplo.test", "findings": 2, "files": 8}],
  "findings": [{
    "id": 1, "number": 1, "project_id": 1, "project": "exemplo.test", "title": "...",
    "severity": "medium", "status": "open", "status_note": null,
    "description": "...", "resolution": "...", "cwe": "CWE-79", "cvss": 6.1,
    "source_file": "findings.json", "evidence_count": 2
  }],
  "files": [{
    "id": 1, "project_id": 1, "project": "exemplo.test", "relpath": "evidence/manual/a.hdr",
    "kind": "txt", "size": 123, "mtime": 1767139200, "finding_id": null,
    "sha256": "...", "tool": "manual"
  }],
  "history": [{
    "id": 1, "finding_id": 1, "from_status": "open", "to_status": "closed",
    "note": null, "changed_at": "2026-12-30T12:00:00Z"
  }],
  "statuses": ["open", "closed", "re-opened", "risk-accepted"]
}
```

## Sincronização

`syncWorkers()` (`dashboard/store.go`) varre cada diretório não oculto em `workers/` dentro de uma transação SQLite:

- **Projetos:** um registro por pasta de `workers/`.
- **Findings:** ordem de leitura `findings.json` com achados → `RELATORIO.md` (`## Achados`, também quando o JSON está vazio) → JSON vazio. JSON inválido é logado e o projeto é ignorado sem afetar os demais.
- **Identidade:** usa `id` estável do JSON como chave; sem `id`, deriva do título (`slug`). Editar o título mantém ID/status/histórico enquanto o `id` não mudar.
- **Numeração:** `id` é a PK interna do SQLite (usada pela API); `number` é a numeração global sequencial `1..N` dos achados ativos, calculada por ordem de `id` e exibida como `#N` no dashboard (sem buracos entre workers).
- **Arquivamento:** achados ausentes na fonte viram `archived=1`, não são apagados, e reaparecem com o mesmo ID/status/histórico.
- **Campos:** severidade normalizada (`critical`, `high`, `medium`, `low`, `info`); severidades PT (`Alta`, `Média`, `Baixa`, `Crítica`) e CVSS do Markdown são reconhecidos, ignorando prefixo de versão.
- **Arquivos:** percorre a árvore ignorando symlinks; registra `relpath`, `kind`, tamanho, `mtime` e `sha256` (recalculado só quando tamanho/mtime mudam). Vincula ao finding por campo `evidence` ou heurística de nome citado na descrição.
- **Histórico:** mudanças de status e anotações em `finding_history`; exclusão do arquivo remove do banco.

Gatilhos: sync inicial no boot, `POST /api/sync` e goroutine `watchWorkers` a cada 2 s quando o snapshot de `workers/` muda. O frontend consulta `/api/data` a cada 3 s.

## Banco e operação

- Tabelas: `projects`, `findings`, `files`, `finding_history`.
- Arquivo padrão: `dashboard/workers.db` (local) ou `/data/workers.db` no container (volume `dashboard_data`).
- `findings.json` segue `docs/findings.schema.json`.
- Testes: `cd dashboard && go test ./...` e `go vet ./...`.

## Segurança

Autenticação (PBKDF2-SHA256, cookie `HttpOnly`/`SameSite=Strict`, TTL 12 h, lockout de 5 min após 5 falhas por IP), headers CSP, validação de `Host`/`Origin` e regras do `/file` estão detalhados em [Segurança e hardening](../laboratorio/seguranca.md#dashboard).
