# AGENTS.md — NexSecCyber

## Branches e implementação

- Antes de implementar, verifique o branch atual (`git branch --show-current`) e sincronize `develop` com `origin/develop`:
  ```bash
  git fetch origin
  git checkout develop
  git pull --rebase origin develop
  ```
- Sempre inicie implementações na branch `develop`; não implemente direto em `main`.
- `main` recebe merge de `develop` apenas em release; tags de release apontam para `main`.
- Nunca execute `git push` (push é manual, feito pelo usuário).
- Commit somente com autorização explícita, após mostrar preview (arquivos, diff staged e mensagem proposta).
