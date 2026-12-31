---
layout: default
---

# Modelo de Autorização para Testes de Segurança

English: [authorization-template.en.md](authorization-template.en.md)

> Modelo de referência, não é aconselhamento jurídico. Ajuste conforme o contrato, a legislação aplicável e a política da organização; para uso comercial/corporativo, revise com advogado.

Preencha e assine (ou aceite formalmente por e-mail/plataforma) **antes** de executar qualquer ferramenta.

## 1. Partes

- **Contratante / responsável pelo alvo:** nome/razão social, documento, cargo, e-mail, telefone
- **Operador / executora:** nome/razão social, responsável técnico, e-mail
- **Data da autorização:** `<AAAA-MM-DD>`
- **Validade:** `<início>` a `<fim>` (janela autorizada)

## 2. Escopo autorizado

| Item | Descrição |
|---|---|
| Domínios / URLs / IPs | `<ex.: https://app.exemplo.test>` |
| APIs / endpoints | `<lista ou "todos do domínio acima"` |
| Portas / protocolos | `<lista>` |
| Ambientes | `<produção / homologação / staging>` |
| Tipos de teste | `<recon, OWASP WSTG, autenticação, autorização, injeção...>` |
| Contas de teste | `<credenciais/escopos ou "nenhuma">` |
| Dados permitidos | `<ex.: somente prova mínima, sem exfiltração>` |

## 3. Fora do escopo (proibido)

- Sistemas, domínios, IPs, sub-redes ou terceiros não listados acima.
- Ataques destrutivos, negação de serviço, engenharia social não autorizada, acesso físico.
- Alteração de dados, instalação de persistência, movimentação lateral ou exfiltração além da prova mínima.
- Uso de dados de produção reais além do mínimo necessário; redigir segredos/dados pessoais.

## 4. Regras de execução

- Janela: `<dias/horários>`; taxa máxima: `<requisições/s ou "padrão conservador">`.
- Contato de emergência: `<nome, telefone/e-mail>`.
- Interromper imediatamente e avisar o contato se houver indisponibilidade, impacto ou exposição de dados.
- Evidências armazenadas em `workers/<alvo>/` (fora do Git), acesso restrito, retenção até `<data>` e destruição após `<prazo>`.
- Divulgação de achados: apenas ao responsável abaixo, até correção ou autorização escrita de publicação.

## 5. Declaração

O responsável legal pelo alvo declara possuir poderes para autorizar os testes descritos e autoriza a execução dentro do escopo e das regras acima. O operador declara que limitará os testes a este documento e à legislação aplicável.

| Papel | Nome | Assinatura / aceite | Data |
|---|---|---|---|
| Responsável pelo alvo | | | |
| Operador | | | |

## 6. Registro de aceite no projeto

O `start.sh` pergunta `Yes/No` e registra data/hora UTC, alvo, operador e a confirmação em `workers/<alvo>/.aceite-autorizacao.log`. Guarde este documento (ou contrato/SoW equivalente) junto às evidências do projeto.
