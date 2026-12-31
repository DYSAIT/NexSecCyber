---
layout: default
---

### Relatório de Avaliação — DYSAIT/NexSecCyber

#### 1. Visão Geral e Propósito

O **NexSecCyber** é um laboratório containerizado de **pentest web (baseado em WSTG)** que integra ferramentas ofensivas, **OWASP ZAP** e um **dashboard local em Python 3.12 + SQLite** para centralizar vulnerabilidades, evidências e histórico de achados sem depender de banco de dados externo[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)]. O projeto conta com 23 commits na branch main, licença **MIT** e workflow de release automatizado (.github/workflows/release.yml)[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].

#### 2. Arquitetura e Organização

A arquitetura é dividida em 3 serviços principais via Docker Compose[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)]:

- tools: imagem **Kali rolling** com arsenal completo (nmap, nuclei, sqlmap, ffuf, nikto, feroxbuster, dalfox, testssl.sh, seclists, entre outros)[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].
- zap: OWASP ZAP em modo daemon (proxy e API local em 127.0.0.1:8080)[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].
- dashboard: aplicação local em Python/SQLite (127.0.0.1:8787) que lê e sincroniza os diretórios de trabalho em workers/[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].

A raiz do repositório é bem organizada, separando infraestrutura (Dockerfile, docker-compose.yml, start.sh), templates (templates/projeto/), scripts (scripts/), documentação (docs/, CHANGELOG.md, SECURITY.md, DISCLAIMER.md / DISCLAIMER.en.md) e automação de IA (.opencode/commands)[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].

#### 3. Pontos Fortes

- **Governança e Uso Responsável**: inclusão explícita de SECURITY.md, disclaimers em PT/EN (DISCLAIMER.md e DISCLAIMER.en.md) e trava interativa no start.sh exigindo confirmação (Yes/No) de autorização formal antes de prosseguir contra o alvo[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].
- **Onboarding Rápido**: fluxo direto (TARGET=... > .env + ./start.sh) que cria automaticamente o workspace isolado por alvo (workers/<host-do-alvo>/) a partir de templates/projeto/[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].
- **Baixo Acoplamento Local**: uso de SQLite e bind restrito a 127.0.0.1 no ZAP e no dashboard, reduzindo exposição acidental na rede local e eliminando dependência de serviços externos[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].
- **Boas Práticas de Engenharia**: presença de CHANGELOG.md, versionamento semântico com workflow no GitHub Actions, teste automatizado citado para o banco (dashboard/test_workers_db.py) e documentação clara em português[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].

#### 4. Pontos de Atenção e Melhorias Recomendadas

- **Superfície do ZAP sem API Key**: o serviço zap é documentado como *"API sem key, bind local"*[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)]. Mesmo em 127.0.0.1, qualquer processo local ou requisição SSRF/DNS rebinding no navegador do host pode interagir com a API do ZAP — vale considerar habilitar uma API key gerada automaticamente no .env ou documentar o risco.
- **Tamanho da Imagem Kali + seclists**: como o próprio README alerta, a imagem consome alguns GB de disco[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)]. Avaliar builds multi-stage ou perfis opcionais no docker-compose.yml (ex.: lite vs full) pode acelerar o setup para quem só quer rodar o dashboard + ZAP.
- **Visibilidade Internacional / Adoção**: o README.md está apenas em português (ao contrário do DISCLAIMER.en.md)[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)]. Adicionar um README.en.md e tópicos/descrição curta no cabeçalho do GitHub (que aparece apenas como "NexSecCyber") ajuda o repositório a ser encontrado e indexado por buscas externas[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].
- **CI de Testes e Lint**: há workflow de release.yml, mas pela árvore inicial não fica evidente se existe um workflow de CI contínuo rodando test_workers_db.py, shellcheck (para start.sh e scripts/) e lint Python a cada push/PR[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)].

**Observação de escopo:** Pela ferramenta de navegação, consegui inspecionar a página principal do repositório (árvore de arquivos e README.md)[[1](https://www.google.com/url?sa=E&q=https%3A%2F%2Fgithub.com%2FDYSAIT%2FNexSecCyber)], mas não foi possível abrir os arquivos internos individualmente (dashboard/app.py, Dockerfile, docker-compose.yml, start.sh). Se quiser uma **revisão técnica linha a linha de segurança e qualidade de código** desses arquivos, basta colá-los aqui que eu complemento o relatório.
