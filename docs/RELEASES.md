# Releases

Versionamento semântico: `vMAJOR.MINOR.PATCH`.

No OpenCode, use o comando de IA `/release` (`.opencode/commands/release.md`): ele recomenda a próxima versão com base nos commits desde a última tag, monta um título relacionado às implementações da release, mostra o preview e cria a tag anotada em `main`.

Criar manualmente:

```bash
git tag -a v0.2.0 main --cleanup=verbatim -m "Release v0.2.0 — <resumo das implementações>" -m "## Mudanças
- <assunto> (<hash>)"
git push origin main v0.2.0
```

O push da tag `v*.*.*` dispara `.github/workflows/release.yml`, que atualiza `CHANGELOG.md` na `main` (via `scripts/changelog.sh`) e cria a GitHub Release usando o título e a descrição da própria tag. O workflow não altera `develop`, evitando divergência com commits locais.

Sincronize `develop` com `main` quando for trabalhar nela (ou antes de abrir nova release):

```bash
git checkout develop
git pull --rebase origin develop
git merge main    # traz o commit do CHANGELOG e mantém develop atualizada
```
