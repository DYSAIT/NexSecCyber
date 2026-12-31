---
layout: default
---

# Legal notice

Português: [aviso-legal.md](aviso-legal.md)

NexSecCyber is intended for study, defensive research, and **authorized** pentesting. The full authorized-use and liability text is in [`DISCLAIMER.en.md`](https://github.com/DYSAIT/NexSecCyber/blob/main/DISCLAIMER.en.md).

## Pre-flight checklist

- [ ] Written formal authorization (contract, Statement of Work, or bug bounty rules)
- [ ] Explicit scope: allowed hosts, URLs, APIs, ports, and test types
- [ ] Execution window and emergency contacts defined
- [ ] Agreed limits: no destructive attacks, no real data exfiltration, no impact to third parties
- [ ] `.env` `TARGET` within the approved scope
- [ ] Evidence will be treated as confidential

## Noisy tools

`nuclei`, `sqlmap`, `nikto`, `ffuf`, `feroxbuster`, `hydra`, `naabu`, and similar tools generate heavy traffic and may cause downtime. Prefer an authorized window, reduced rate, and a staging environment when available. If you notice impact, stop and notify the owner.

## Limitation of liability

The software is provided **"AS IS"**, without warranties. The creator/maintainer and DYSAIT are not liable for damages, data loss, downtime, or legal consequences arising from improper or unauthorized use. Responsibility rests entirely on the operator.

> **NOTICE:** using NexSecCyber against targets without express authorization is prohibited. The author and DYSAIT assume no liability for misuse, damage, or legal violations committed by third parties. Use only within an authorized and documented scope.
