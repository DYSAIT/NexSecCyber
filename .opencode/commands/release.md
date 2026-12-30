---
description: Recomenda a próxima versão semver e cria tag de release em main
---

Prepare uma release do NexSecCyber.

1. Liste as mudanças desde a última tag até `main`:
   `git tag --sort=-v:refname | head -1` e `git log --no-merges <ultima-tag>..main --oneline`.
2. Recomende a próxima versão semver `vMAJOR.MINOR.PATCH` com justificativa curta:
   breaking change => MAJOR; nova funcionalidade => MINOR; correção/docs/CI => PATCH.
   Se `$ARGUMENTS` informar uma versão, use-a; caso contrário, use a recomendada.
3. Monte o título da release relacionado às implementações dela
   (ex.: `Release v0.2.0 — Dashboard SQLite e release automatizada`).
4. Mostre o preview antes de criar a tag:
   - versão recomendada e motivo;
   - título proposto;
   - descrição estruturada: primeira linha igual ao título, depois `## Mudanças` com uma linha `- <assunto> (<hash>)` por commit;
   - comando exato que será executado.
   Peça confirmação explícita.
5. Após confirmação, crie a tag anotada apontando para `main`:
   `git tag -a vX.Y.Z main --cleanup=verbatim -m "Release vX.Y.Z — <resumo>" -m "## Mudanças\n- ..."`
6. Não execute `git push`. Informe o comando manual `git push origin main vX.Y.Z`.
