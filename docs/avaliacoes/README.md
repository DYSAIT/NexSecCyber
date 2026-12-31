---
layout: default
---

# Avaliações externas

Registro das avaliações externas recebidas sobre o NexSecCyber. São opiniões independentes e não substituem a documentação oficial nem o [`SECURITY.md`](../https://github.com/DYSAIT/NexSecCyber/blob/main/SECURITY.md); itens técnicos relevantes devem ser acompanhados como issues ou registrados no changelog quando corrigidos.

| Avaliação | Fonte | Data | Nota / parecer | Destaques |
|---|---|---|---|---|
| [Claude](avaliacao-claude.md) | Claude | 30/12/2026 | 7/10 | Revisão rápida do código + testes locais; aponta XSS armazenado em `/file`, validação de `Host`/`Origin`, ZAP sem API key e escrita do repositório no container `tools` |
| [ChatGPT](avaliacao-chatgpt.md) | ChatGPT | 30/12/2026 | Aprovado como laboratório local | Avaliação estática; destaca arquitetura e documentação, recomenda segurança do dashboard, API key no ZAP, pinning de imagens/actions e mais testes automatizados |
| [Gemini](avaliacao-gemini.md) | Gemini | 30/12/2026 | Sem nota numérica | Revisão da página principal do repositório; recomenda API key no ZAP, perfis/imagem menor do Kali, README em inglês e CI contínuo com testes/lint |
| [Grok](avaliacao-grok.md) | Grok | 30/12/2026 | 8,0/10 | Destaca documentação, conformidade legal e dashboard local; recomenda mais testes, evoluir dashboard, imagens pré-built no GHCR e templates de contribuição |
| [DeepSeek](avaliacao-deepseek.md) | DeepSeek | 30/12/2026 | Projeto promissor | Elogia documentação, ética e arquitetura; aponta maturidade precoce, testes limitados, ZAP sem API key, hardening do container e recomendação de IA específica |

> **Atualização:** os itens técnicos apontados abaixo já foram endereçados no código atual (dashboard Go + React com login/sessão, validação de `Host`/`Origin`/`Content-Type`, `/file` seguro, ZAP com API key, `tools` montando só `workers/`, imagens/actions fixadas e CI com testes/lint). Mapa item a item em [`../seguranca.md`](../seguranca.md#itens-das-avaliações-externas). Os textos das avaliações permanecem como registro histórico.

## Temas recorrentes

- **Segurança do próprio laboratório:** API do ZAP com autenticação e controles adicionais no dashboard (renderização segura, proteção CSRF, validação de origem).
- **Reprodutibilidade:** fixar versões/imagens e Actions por SHA.
- **Qualidade:** ampliar testes automatizados e adicionar CI de testes/lint.
- **Adoção:** documentação em inglês, imagens pré-built e templates de contribuição.
