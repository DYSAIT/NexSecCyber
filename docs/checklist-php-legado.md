---
layout: default
---

# Checklist de Pentest — Aplicação PHP Legada

Alvo de exemplo: aplicação própria/autorizada atrás de Cloudflare WAF. Use junto com [`https://github.com/DYSAIT/NexSecCyber/blob/main/DISCLAIMER.md`](https://github.com/DYSAIT/NexSecCyber/blob/main/DISCLAIMER.md) e [`autorizacao-modelo.md`](autorizacao-modelo.md).

## 0. Antes de testar

- [ ] Autorização formal escrita (escopo, janela, contatos) arquivada
- [ ] `TARGET` no `.env` dentro do escopo
- [ ] Confirmar que o baremetal só aceita tráfego HTTP(S) dos IPs da Cloudflare (impede bypass do WAF)
- [ ] Staging/homologação disponível? Priorizar testes destrutivos/autenticados lá
- [ ] Backup e plano de rollback; não executar ataques destrutivos/DoS em produção

## 1. Reconhecimento passivo

- [ ] DNS, subdomínios, certificados (Certificate Transparency), tecnologias expostas
- [ ] Headers de segurança: HSTS, CSP, `X-Content-Type-Options`, `X-Frame-Options`/`frame-ancestors`, `Referrer-Policy`, cookies (`Secure`, `HttpOnly`, `SameSite`)
- [ ] Páginas de erro, `phpinfo()`, `server-status`, diretórios de backup e arquivos sensíveis
- [ ] `robots.txt`, `sitemap.xml`, `composer.json`, `vendor/`, `.git/`, `.env`, `*.bak`, `*.old`, `*.sql`

Exemplos com baixo ruído (somente após escopo liberado pela Cloudflare):

```bash
curl -sSI "$TARGET"
httpx-toolkit -u "$TARGET" -tech-detect -status-code -title -web-server -cdn
whatweb -a 1 --no-errors "$TARGET"
testssl.sh "$TARGET"
```

> `curl`/scanners costumam receber `403 cf-mitigated: challenge` da Cloudflare. Isso não é falha da aplicação; use browser via ZAP ou libere seu IP em regra temporária.

## 2. Revisão de código/Git (PHP legado)

- [ ] Versão do PHP e extensões; `composer.json`/`composer.lock` e dependências sem patch
- [ ] Segredos no repositório ou histórico Git (senhas, tokens, chaves, `.env`); usar `gitleaks detect`
- [ ] SQL: consultas montadas por concatenação, uso de prepared statements/ORM
- [ ] XSS: saída sem escape contextual; templates antigos
- [ ] Inclusão de arquivos/`include` dinâmico, path traversal, LFI/RFI
- [ ] Upload: extensão/MIME permitidos, renomeação, armazenamento fora do webroot, execução bloqueada
- [ ] Autenticação/autorização: bypass, IDOR, reset de senha, força bruta/rate limit, sessão fixação e expiração
- [ ] CSRF, CORS, redirecionamentos abertos, SSRF
- [ ] Desserialização insegura, command injection, eval/exec
- [ ] Logs nunca com dados sensíveis; erros detalhados desligados em produção (`display_errors=Off`, `log_errors=On`)
- [ ] Endpoints administrativos/de teste/debug removidos ou protegidos

## 3. ZAP com browser (sessão autenticada)

1. Configure o browser da máquina host com proxy HTTP/HTTPS `127.0.0.1:8080` (ou `${ZAP_PORT}`).
2. Acesse o alvo, resolva a challenge da Cloudflare manualmente e aceite o certificado do ZAP.
3. Navegue pelos fluxos principais (login, cadastro, busca, upload, área admin) com conta de teste.
4. No ZAP, restrinja o contexto ao domínio autorizado e rode Spider/AJAX Spider e Active Scan com taxa baixa (`Options → Network → Connection → Rate limit`).
5. Exporte alertas/evidências e registre os achados em `workers/<alvo>/findings.json` ou `RELATORIO.md`.

## 4. Validação e relatório

- [ ] Cada achado com severidade, CWE/CVSS, evidência mínima e recomendação de correção
- [ ] Evidências redigidas (sem segredos/dados pessoais reais)
- [ ] Revisar achados com o responsável antes de qualquer divulgação
- [ ] Itens abertos no dashboard com status e histórico de anotações
