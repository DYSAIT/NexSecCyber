# Aviso Legal e Uso Autorizado

English: [DISCLAIMER.en.md](DISCLAIMER.en.md)

O **NexSecCyber** é um laboratório de estudos desenvolvido exclusivamente para fins educacionais, pesquisa defensiva, auditoria autorizada e testes de segurança em ambientes de propriedade do próprio operador ou sob autorização expressa e verificável do responsável legal.

## Alvos não permitidos

É **expressamente proibido** utilizar este projeto, seus scripts, configurações ou metodologias contra:

- Sistemas, IPs, domínios, APIs, redes ou aplicações sem autorização prévia, por escrito e dentro do escopo definido;
- Infraestruturas de terceiros, ambientes em nuvem compartilhados ou serviços públicos fora de programas formais de *bug bounty* com regras explícitas;
- Qualquer operação que viole leis aplicáveis, termos de serviço, contratos ou direitos de privacidade;
- Dados pessoais/sensíveis além do mínimo necessário para demonstrar o achado, ou que não estejam cobertos pela autorização.

Antes de qualquer teste, registre escopo, janela de execução, contatos de emergência e limites (ex.: exclusão de produção, dados reais, terceiros e ataques destrutivos). Use o modelo em [`docs/autorizacao-modelo.md`](docs/autorizacao-modelo.md). Na dúvida, **não execute**.

## Isenção de responsabilidade

Na máxima extensão permitida pela legislação aplicável, **o criador/mantenedor e a empresa responsável (DYSAIT)** fornecem este software **"NO ESTADO EM QUE SE ENCONTRA" (AS-IS)**, sem garantias de qualquer tipo, expressas ou implícitas, incluindo adequação a um propósito específico e não violação.

O criador/mantenedor e a DYSAIT **não se responsabilizam** por:

- Danos diretos, indiretos, incidentais, especiais, lucros cessantes, indisponibilidade, perda de dados ou violações de segurança;
- Uso indevido, negligente, malicioso ou em desacordo com a lei por terceiros;
- Consequências civis, administrativas, trabalhistas ou criminais decorrentes de testes executados sem autorização;
- Falhas, imprecisões ou resultados incompletos produzidos pelas ferramentas integradas de terceiros.

A responsabilidade legal, técnica e financeira pelo uso da ferramenta recai **integralmente** sobre o operador que executa os comandos.

## Uso responsável

- Interrompa o teste e comunique o responsável ao identificar risco de impacto relevante.
- Trate evidências como confidenciais: armazene em `workers/<alvo>/` (fora do Git), com acesso restrito.
- Não exfiltre dados além da prova mínima necessária; redija segredos em relatórios e anotações.
- Reporte achados de forma privada ao responsável até que a correção ou divulgação seja acordada.
- Siga as regras do programa de *bug bounty* ou do contrato, prevalecendo sempre a mais restritiva.

## Texto curto para relatórios/CLI

> **AVISO:** o uso do NexSecCyber em alvos sem autorização expressa é proibido. O autor e a DYSAIT não assumem qualquer responsabilidade por usos indevidos, danos ou infrações legais cometidas por terceiros. Utilize apenas em escopo autorizado e documentado.

Este aviso ajuda a demonstrar boa-fé e ausência de dolo do mantenedor, mas não substitui orientação jurídica. Para uso comercial ou corporativo, revise o texto com um advogado.
