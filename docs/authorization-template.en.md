---
layout: default
---

# Security Testing Authorization Template

Português: [autorizacao-modelo.md](autorizacao-modelo.md)

> Reference template, not legal advice. Adapt to the contract, applicable law, and organization policy; for commercial/corporate use, have a lawyer review it.

Complete and sign (or formally accept by email/platform) **before** running any tool.

## 1. Parties

- **Client / target owner:** name/company, document, role, email, phone
- **Operator / tester:** name/company, technical contact, email
- **Authorization date:** `<YYYY-MM-DD>`
- **Validity:** `<start>` to `<end>` (authorized window)

## 2. Authorized scope

| Item | Description |
|---|---|
| Domains / URLs / IPs | `<e.g. https://app.example.test>` |
| APIs / endpoints | `<list or "all under the domain above">` |
| Ports / protocols | `<list>` |
| Environments | `<production / staging / qa>` |
| Test types | `<recon, OWASP WSTG, authn, authz, injection...>` |
| Test accounts | `<credentials/scopes or "none">` |
| Allowed data | `<e.g. minimum proof only, no exfiltration>` |

## 3. Out of scope (prohibited)

- Systems, domains, IPs, subnets, or third parties not listed above.
- Destructive attacks, denial of service, unauthorized social engineering, physical access.
- Data modification, persistence, lateral movement, or exfiltration beyond minimum proof.
- Real production data beyond the strict minimum necessary; redact secrets/personal data.

## 4. Execution rules

- Window: `<days/hours>`; max rate: `<requests/s or "conservative default">`.
- Emergency contact: `<name, phone/email>`.
- Stop immediately and notify the contact upon downtime, impact, or data exposure.
- Evidence stored in `workers/<target>/` (outside Git), restricted access, retained until `<date>` and destroyed after `<period>`.
- Disclosure: only to the contact below, until remediation or written publication approval.

## 5. Statement

The target's legal owner declares authority to authorize the tests described and authorizes execution within the scope and rules above. The operator agrees to limit testing to this document and applicable law.

| Role | Name | Signature / acceptance | Date |
|---|---|---|---|
| Target owner | | | |
| Operator | | | |

## 6. Acceptance record in the project

`start.sh` asks `Yes/No` and records UTC date/time, target, operator, and the confirmation in `workers/<target>/.aceite-autorizacao.log`. Keep this document (or equivalent contract/SoW) with the project evidence.
