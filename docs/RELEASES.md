# Releases

Versionamento semântico: `vMAJOR.MINOR.PATCH`.

No OpenCode, use o comando de IA `/release` (`.opencode/commands/release.md`): ele recomenda a próxima versão com base nos commits desde a última tag, gera as notas no padrão [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) (`Added`/`Changed`/`Fixed`/`Removed`/`Security`), mostra o preview e cria a tag anotada em `main` com título `vX.Y.Z`.

Criar manualmente:

```bash
git tag -a v0.3.1 main --cleanup=verbatim -m "v0.3.1" -m "## [v0.3.1] - 2026-12-30

### Fixed
- Persistência de estado da UI no dashboard (cb1ed4d)

### Changed
- Workflow de release deixa de sincronizar develop automaticamente (7e8c2b1)"
git push origin main v0.3.1
```

O push da tag `v*.*.*` dispara `.github/workflows/release.yml`, que atualiza `CHANGELOG.md` na `main` (via `scripts/changelog.sh`) e cria a GitHub Release usando o título e a descrição da própria tag. O workflow não altera `develop`, evitando divergência com commits locais.

Sincronize `develop` com `main` quando for trabalhar nela (ou antes de abrir nova release):

```bash
git checkout develop
git pull --rebase origin develop
git merge main    # traz o commit do CHANGELOG e mantém develop atualizada
```
