# Releases

Versionamento semântico: `vMAJOR.MINOR.PATCH`.

No OpenCode, use o comando de IA `/release` (`.opencode/commands/release.md`): ele recomenda a próxima versão com base nos commits desde a última tag, monta um título relacionado às implementações da release, mostra o preview e cria a tag anotada em `main`.

Criar manualmente:

```bash
git tag -a v0.2.0 main --cleanup=verbatim -m "Release v0.2.0 — <resumo das implementações>" -m "## Mudanças
- <assunto> (<hash>)"
git push origin main v0.2.0
```

O push da tag `v*.*.*` dispara `.github/workflows/release.yml`, que atualiza `CHANGELOG.md` na `main` (via `scripts/changelog.sh`), sincroniza `develop` com `main` (fast-forward quando possível; merge de `main` em `develop` se divergir) e cria a GitHub Release usando o título e a descrição da própria tag.

Regra do repositório: `develop` deve ficar sempre sincronizada com `main`. Antes de trabalhar em `develop`, atualize:

```bash
git checkout develop
git merge --ff-only main    # se divergir: git merge main
```
