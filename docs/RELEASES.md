# Releases

Versionamento semântico: `vMAJOR.MINOR.PATCH`.

Publicar:

```bash
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

O push da tag `v*.*.*` dispara `.github/workflows/release.yml`, que cria a GitHub Release com notas geradas automaticamente.
