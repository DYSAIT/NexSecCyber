---
layout: default
---

Não travou, estou na parte final: confirmar as falhas de segurança do dashboard antes de relatar.

## Relatório: DYSAIT/NexSecCyber

Laboratório Docker de pentest web (Kali, OWASP ZAP e dashboard em Python/SQLite). **É um bom projeto, mas eu corrigiria os itens 1 a 3 antes de usá-lo contra alvos reais.**

**Pontos fortes**

- O README é claro, e há licença MIT, política de segurança e aviso legal.
- O dashboard é enxuto, e as portas são publicadas só em `127.0.0.1`.
- O `start.sh` exige confirmação de autorização e registra o aceite.
- As evidências e o `.env` ficam fora do Git, e o teste incluído passou.

**Problemas, por prioridade**

#	Gravidade	Problema	Correção
1	Alta	XSS armazenado: `/file` entrega evidências `.html` como `text/html`, sem proteção (confirmei localmente). Um HTML vindo do alvo, se aberto, pode executar scripts e ler ou alterar os dados do dashboard.	Servir como `text/plain`, ou usar `Content-Security-Policy: sandbox` e `nosniff` (cobrindo também SVG).
2	Média	A API aceita `Host` e `Origin` forjados (confirmado), o que abre caminho para CSRF e DNS rebinding.	Permitir apenas `localhost` e `127.0.0.1`, validar `Origin` e exigir `application/json`.
3	Média	O ZAP roda sem chave de API e aceita qualquer endereço.	Ativar a chave e restringir `api.addrs`.
4	Média	O container `tools` monta o repositório inteiro com escrita, incluindo `.env` e o código do dashboard.	Montar apenas `workers/`.
5	Baixa	Builds pouco reproduzíveis: `kali-rolling`, `zap:stable` e clone do `commix` sem versão fixa.	Fixar digests e commit.
6	Baixa	O CI só publica releases, sem rodar testes.	Adicionar testes e ShellCheck em push e PR.

**Menor:** o `start.sh` carrega o `.env` com `source`, então qualquer comando dentro dele é executado no host.

**Nota (opinião minha):** 7/10. Documentação e simplicidade são o destaque; o ponto fraco é a segurança do próprio dashboard. Corrigindo os itens 1 a 4, eu daria cerca de 8,5.

**Limites da análise:** foi uma revisão rápida do código, com testes locais do dashboard. Não construí as imagens Docker nem auditei todo o `workers_db.py`, o frontend ou o Quill incluído.
