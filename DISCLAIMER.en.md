# Legal Notice and Authorized Use

Português: [DISCLAIMER.md](DISCLAIMER.md)

**NexSecCyber** is a study lab developed exclusively for educational purposes, defensive research, authorized auditing, and security testing on environments owned by the operator or under express, verifiable authorization from the legal owner.

## Prohibited targets

It is **expressly forbidden** to use this project, its scripts, configurations, or methodologies against:

- Systems, IPs, domains, APIs, networks, or applications without prior written authorization and within the defined scope;
- Third-party infrastructure, shared cloud environments, or public services outside formal bug bounty programs with explicit rules;
- Any operation that violates applicable laws, terms of service, contracts, or privacy rights;
- Personal/sensitive data beyond the minimum necessary to demonstrate a finding, or not covered by the authorization.

Before any test, record scope, execution window, emergency contacts, and limits (e.g., excluding production, real data, third parties, and destructive attacks). Use the template in [`docs/authorization-template.en.md`](docs/authorization-template.en.md). When in doubt, **do not run it**.

## Disclaimer of liability

To the maximum extent permitted by applicable law, **the creator/maintainer and the responsible company (DYSAIT)** provide this software **"AS IS"**, without warranties of any kind, express or implied, including fitness for a particular purpose and non-infringement.

The creator/maintainer and DYSAIT **are not liable** for:

- Direct, indirect, incidental, special damages, lost profits, downtime, data loss, or security breaches;
- Misuse, negligent, malicious, or unlawful use by third parties;
- Civil, administrative, labor, or criminal consequences arising from tests performed without authorization;
- Failures, inaccuracies, or incomplete results produced by integrated third-party tools.

Legal, technical, and financial responsibility for using the tool rests **entirely** on the operator executing the commands.

## Responsible use

- Stop testing and notify the owner upon identifying a relevant impact risk.
- Treat evidence as confidential: store it in `workers/<target>/` (outside Git) with restricted access.
- Do not exfiltrate data beyond the minimum proof required; redact secrets in reports and notes.
- Report findings privately to the owner until remediation or disclosure is agreed.
- Follow the bug bounty program rules or contract; the more restrictive term always prevails.

## Short text for reports/CLI

> **NOTICE:** using NexSecCyber against targets without express authorization is prohibited. The author and DYSAIT assume no liability for misuse, damage, or legal violations committed by third parties. Use only within an authorized and documented scope.

This notice helps demonstrate the maintainer's good faith and lack of intent, but it does not replace legal advice. For commercial or corporate use, have the text reviewed by a lawyer.
