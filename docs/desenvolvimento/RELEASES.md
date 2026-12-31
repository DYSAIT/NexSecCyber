# Releases

Versionamento semântico: `vMAJOR.MINOR.PATCH`.

Use o comando de IA `/release` — disponível no OpenCode (`.opencode/commands/release.md`) e no Claude Code (`.claude/commands/release.md`, mesmo conteúdo): ele recomenda a próxima versão com base nos commits desde a última tag, gera as notas no padrão [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) (`Added`/`Changed`/`Fixed`/`Removed`/`Security`), mostra o preview e cria a tag anotada em `main` com título `vX.Y.Z`. O corpo da release não repete a versão.

Criar manualmente:

```bash
git tag -a v0.3.3 main --cleanup=verbatim -m "v0.3.3" -m "### Changed
- Remove duplicidade do título nas notas da release (c26e2d9)
- Atualiza CHANGELOG v0.3.2 (afb3cf0)"
git push origin main v0.3.3
```

O push da tag `v*.*.*` dispara `.github/workflows/release.yml`, que atualiza `CHANGELOG.md` na `main` (via `scripts/changelog.sh`) e cria a GitHub Release usando o título e a descrição da própria tag. O workflow não altera `develop`, evitando divergência com commits locais.

O comando `/release` gera o `CHANGELOG.md` localmente antes do push e sincroniza `develop` com `main`; no push manual use `git push origin main develop vX.Y.Z`. Assim o workflow encontra a versão já no CHANGELOG, não commita na `main` e as branches não divergem.

Se a release for feita manualmente (sem `/release`), siga o mesmo fluxo local ou sincronize `develop` com `main` quando for trabalhar nela (ou antes de abrir nova release):

```bash
git checkout develop
git pull --rebase origin develop
git merge main    # traz o commit do CHANGELOG e mantém develop atualizada
```
