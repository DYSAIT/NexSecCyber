# Faraday (dashboard)

Dashboard web de vulns/evidências por projeto.

- URL: `http://127.0.0.1:5985`
- Usuário: `faraday`
- Senha: `faraday123` (definida com `faraday-manage change-password`; troque se quiser)
- Dados persistem nos volumes `faraday_data` e `faraday_db`.

Serviços: `db` (Postgres), `redis`, `faraday-server`, `faraday-worker`, `faraday-beat`. Sobe junto com `./start.sh`.

## Workspaces (workers)

Faraday não lê pastas automaticamente. Cada worker vira um workspace (nome sem pontos):

| Worker | Workspace Faraday |
|---|---|
| `giftsdesing.dysait.dpdns.org` | `giftsdesing_dysait_dpdns_org` |

## Importar relatórios

```bash
python3 scripts/faraday_import.py giftsdesing.dysait.dpdns.org workers/giftsdesing.dysait.dpdns.org/nmap.xml
```

Cria o workspace se faltar e envia cada arquivo via `upload_report`.
Formatos reconhecidos pelo Faraday: Nmap XML, nuclei JSONL, Nikto XML, ZAP JSON, whatweb, wpscan, subfinder JSON, Hydra. FFUF/SQLmap/logs `.txt` não têm plugin — use upload manual em `http://127.0.0.1:5985` se necessário.

Obs.: os `nuclei.jsonl` atuais estão vazios e o `nikto.html.htm` não é reconhecido. Os achados dos `RELATORIO.md` foram convertidos para CSV (`faraday_csv`) e importados: 5 vulns em `giftsdesing_dysait_dpdns_org`. Cada vuln foi enriquecida via API com descrição técnica, bloco `data` (endpoint/payload/request/response/refs), CWE, CVSS3 e anexos das evidências originais. Scans extras (`08-scans-recon-tls-dom`): `HTML injection via localStorage em innerHTML (DOM XSS bloqueado por CSP)` (low, CWE-79, fechada como baixa/informativa — ver `09-revalidacao/PROVA-DOM-XSS-CSP.md`) e `Porta interna 8085 exposta em redirecionamento 301` (low, CWE-200, fechada após correção), com anexos `dalfox.txt`, `gobuster.txt`, `RESUMO.md`.
