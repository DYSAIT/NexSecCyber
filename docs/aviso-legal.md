---
layout: default
---

# Aviso legal

English: [legal-notice.en.md](legal-notice.en.md)

O NexSecCyber é destinado a estudo, pesquisa defensiva e pentest **autorizado**. O texto completo de uso autorizado e limitação de responsabilidade está em [`DISCLAIMER.md`](https://github.com/DYSAIT/NexSecCyber/blob/main/DISCLAIMER.md).

## Checklist antes de rodar

- [ ] Autorização formal por escrito (contrato, *Statement of Work*, regra de *bug bounty* ou modelo em [`autorizacao-modelo.md`](autorizacao-modelo.md))
- [ ] Escopo explícito: hosts, URLs, APIs, portas e tipos de teste permitidos
- [ ] Janela de execução e contatos de emergência definidos
- [ ] Limites acordados: sem ataques destrutivos, sem exfiltração de dados reais, sem afetar terceiros
- [ ] `TARGET` do `.env` dentro do escopo aprovado
- [ ] Evidências serão tratadas como confidenciais

## Ferramentas ruidosas

`nuclei`, `sqlmap`, `nikto`, `ffuf`, `feroxbuster`, `hydra`, `naabu` e similares geram tráfego intenso e podem causar indisponibilidade. Prefira janela autorizada, taxa reduzida e ambiente de homologação quando disponível. Ao perceber impacto, interrompa e avise o responsável.

## Limitação de responsabilidade

O software é fornecido **"NO ESTADO EM QUE SE ENCONTRA" (AS-IS)**, sem garantias. O criador/mantenedor e a DYSAIT não respondem por danos, perda de dados, indisponibilidade ou consequências legais decorrentes de uso indevido ou sem autorização. A responsabilidade recai integralmente sobre o operador.

> **AVISO:** o uso do NexSecCyber em alvos sem autorização expressa é proibido. O autor e a DYSAIT não assumem qualquer responsabilidade por usos indevidos, danos ou infrações legais cometidas por terceiros. Utilize apenas em escopo autorizado e documentado.
