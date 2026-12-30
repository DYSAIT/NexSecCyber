# Security Policy

## Authorized use

NexSecCyber is intended for authorized security testing only. See [`DISCLAIMER.md`](DISCLAIMER.md) and [`docs/aviso-legal.md`](docs/aviso-legal.md).

## Reporting a vulnerability

Found a vulnerability **in this project** (dashboard, scripts, Docker setup, release workflow)?

- Use GitHub private vulnerability reporting: **Security → Report a vulnerability** in this repository.
- Do not open a public issue with exploit details, credentials, or personal data.
- Include: affected version/commit, reproduction steps on a local/controlled environment, impact, and suggested fix.
- Do not test against third-party systems or data; use `localhost`/`example.test` and redact secrets.

We will acknowledge the report, investigate, and coordinate a fix and disclosure timeline with you.

## Out-of-scope reports

Vulnerabilities found in the **targets** you are authorized to test belong to the target owner's disclosure process — not this repository. Follow the contract, bug bounty rules, or responsible disclosure policy of that target and store evidence privately under `workers/<target>/`.
