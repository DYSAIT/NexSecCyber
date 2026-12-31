---
description: Recomenda a próxima versão semver e cria tag de release em main
---

Prepare uma release do NexSecCyber no padrão Keep a Changelog + SemVer.

1. Liste as mudanças desde a última tag até `main`:
   `git tag --sort=-v:refname | head -1` e `git log --no-merges <ultima-tag>..main --oneline`.
   Se `main` estiver atrás de `origin/main` ou não contiver `develop`, avise em uma linha e inclua no comando final `git checkout main && git pull --ff-only origin main && git merge --ff-only develop &&`.
2. Recomende a próxima versão semver `vMAJOR.MINOR.PATCH` com justificativa curta:
   breaking change (`!` ou `BREAKING CHANGE`) => MAJOR; `feat` => MINOR; `fix`/docs/CI/refactor => PATCH.
   Se `$ARGUMENTS` informar uma versão, use-a; caso contrário, use a recomendada.
3. Título da release = `vX.Y.Z` (convenção de GitHub Releases).
4. Monte as notas no padrão Keep a Changelog, agrupando por tipo e omitindo seções vazias. Não repita a versão no corpo (o título já é `vX.Y.Z`):

   ```markdown
   ### Added
   - <assunto sem prefixo de tipo> (<hash>)

   ### Changed
   - <assunto sem prefixo de tipo> (<hash>)

   ### Fixed
   - <assunto sem prefixo de tipo> (<hash>)

   ### Removed
   - <assunto sem prefixo de tipo> (<hash>)

   ### Security
   - <assunto sem prefixo de tipo> (<hash>)
   ```

   Mapeamento: `feat` → Added; `fix` → Fixed; `refactor`/`perf`/`docs`/`ci`/`chore` → Changed; breaking change → Changed (ou Removed) com destaque `BREAKING CHANGE`. Remova o prefixo de tipo (`feat:`, `fix:` etc.) do texto do bullet. Ignore commits automáticos `docs: atualiza CHANGELOG vX.Y.Z` (ruído do workflow, não são mudanças da release).
5. Mostre o preview antes de criar a tag e peça confirmação explícita:
   - **Versão:** `vX.Y.Z` — motivo em uma linha;
   - **Título:** `vX.Y.Z`;
   - **Notas:** bloco Keep a Changelog acima;
   - **Comando:** comando exato que será executado.
6. Após confirmação, execute em sequência:
   - Garanta `main` atualizada com `develop`:
     `git checkout main && git pull --ff-only origin main && git merge --no-edit develop`
   - Crie a tag anotada em `main`:
     `git tag -a vX.Y.Z main --cleanup=verbatim -m "vX.Y.Z" -m "<notas>"`
   - Gere o `CHANGELOG.md` localmente (o workflow de release vê a versão já presente e não commita nada na `main`):
     `bash scripts/changelog.sh vX.Y.Z && git add CHANGELOG.md && git commit -m "docs: atualiza CHANGELOG vX.Y.Z"`
   - Sincronize `develop` localmente:
     `git checkout develop && git merge --no-edit main`
7. Não execute `git push`. Informe o comando manual `git push origin main develop vX.Y.Z` (um único push, para o workflow validar a `main` já com o CHANGELOG).
