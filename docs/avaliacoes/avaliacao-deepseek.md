---
layout: default
---

# Relatório de Avaliação: DYSAIT/NexSecCyber

## Visão Geral

O **NexSecCyber** é um laboratório Docker de pentest web que integra ferramentas ofensivas (Kali rolling), OWASP ZAP em daemon e um dashboard local em SQLite para gestão de vulnerabilidades e evidências. O repositório está em estágio inicial (v0.1.5), com commits todos datados de 30/12/2026, indicando projeto recém-criado.

## Pontos Fortes

**1. Documentação excepcional**
O README é notavelmente completo: cobre requisitos (obrigatórios e recomendados), início rápido, serviços, fluxo de trabalho, estrutura do projeto, testes, releases e uma tabela extensa de documentação auxiliar. Há documentação em PT e EN, incluindo avisos legais, templates de autorização e checklist de pentest PHP legado.

**2. Conformidade legal e ética**
Diferentemente da maioria dos repositórios de ferramentas ofensivas, o projeto trata o tema com seriedade: `start.sh` exige confirmação explícita `Yes/No` de autorização formal antes de prosseguir, há `DISCLAIMER.md`/`.en`, `SECURITY.md`, templates de autorização e o README reforça repetidamente o uso apenas autorizado. Isso é um diferencial positivo.

**3. Arquitetura coerente**
A separação em três serviços (`tools`, `zap`, `dashboard`) é limpa e bem justificada. O uso de SQLite local (sem Faraday ou banco externo) reduz dependências e simplifica o setup. O dashboard sem CDN e sem serviços externos é coerente com a proposta de laboratório local.

**4. Automação de release**
O comando `/release` via OpenCode com versionamento semver, CHANGELOG automático e GitHub Actions por tag é uma prática madura para um projeto inicial.

**5. Stack de ferramentas abrangente**
A imagem Kali inclui um conjunto sólido: `nmap`, `nikto`, `sqlmap`, `ffuf`, `nuclei`, `gobuster`, `feroxbuster`, `dalfox`, `hydra`, `wafw00f`, `commix`, `katana`, `sslyze`, entre outras — cobrindo reconhecimento, fuzzing, exploração e análise TLS.

## Pontos de Atenção

**1. Maturidade precoce**
Todos os commits são de uma única data (30/12/2026), versão v0.1.5. Não há histórico de uso real, issues, PRs ou contribuições externas. O projeto ainda não foi validado pela comunidade.

**2. Testes limitados**
Apenas um self-check (`test_workers_db.py`) sem framework. Não há testes para `start.sh`, Dockerfile, integração com ZAP ou validação do schema de `findings.json`. Para um projeto que manipula evidências de segurança, isso é uma lacuna relevante.

**3. Dependência de IA recomendada**
O README recomenda fortemente o OpenCode (inclusive para `/release`). Embora seja opcional, a menção repetida pode sugerir acoplamento desnecessário a uma ferramenta específica de IA.

**4. Segurança operacional do próprio laboratório**
O ZAP roda com **API sem key** (`127.0.0.1:8080`) e o dashboard em `127.0.0.1:8787`. O bind local mitiga, mas não há menção a autenticação no dashboard nem a hardening do container Kali (ex.: capabilities, usuário não-root). Para um lab de pentest, isso é aceitável, mas merece nota.

**5. Escopo do dashboard**
A sincronização automática de `workers/` com SQLite e o editor WYSIWYG (Quill) são funcionalidades ambiciosas para um projeto tão jovem; o risco de bugs de sincronização ou perda de evidências é real e não há testes cobrindo esses fluxos.

**6. Licença MIT + ferramentas ofensivas**
A licença MIT (AS-IS) é adequada, mas combinada com ferramentas como `sqlmap`/`nuclei` exige que o aviso legal seja efetivamente respeitado — o que depende inteiramente do operador.

## Recomendações

1. **Expandir testes**: cobrir `start.sh` (validação de `TARGET`, confirmação legal), sync do dashboard e schema de `findings.json`.
2. **Adicionar autenticação opcional** no dashboard e documentar hardening do container (usuário não-root, capabilities mínimas).
3. **Documentar versões pinadas** das ferramentas no Dockerfile para reprodutibilidade.
4. **Criar issues/exemplos públicos** de uso e um `CONTRIBUTING.md` para atrair validação da comunidade.
5. **Remover ou tornar mais discreta** a recomendação de IA específica, mantendo o `/release` como opção entre outras.

## Veredito

**Projeto promissor e bem documentado**, com postura ética e legal acima da média para o nicho, arquitetura limpa e automação de release madura. As principais fragilidades são a **imaturidade** (histórico de um dia, sem validação externa) e a **cobertura de testes insuficiente** para o volume de funcionalidades (sync, dashboard, Docker). Recomenda-se uso em ambiente controlado e acompanhamento das próximas versões antes de adoção em fluxos profissionais.
