---
name: security
description: Audit a project or named surface for concrete security issues using OWASP, CWE and ASVS guidance.
---

# Security audit

Investigate the named surface, or the current project if none is supplied.
Use the [defensive review guide](../../references/security.md) in this chat.
Reuse relevant [workspace](../workspace/SKILL.md) context. For an independent
check, use native read-only review with evidence pinned to the same revision.

Use the [shared review method](../../references/_shared/inline-review-contract.md)
to select and reuse evidence. For a change, distinguish introduced risks from
pre-existing ones. For a project audit, cover the requested surface even if it
has no recent changes. Report which controls and components were examined.
[Cloudflare security](../cloudflare-security/SKILL.md) is an optional upstream
method when it fits the security question or the operator selects it. Reuse a
usable installation and follow that entry's official preparation route only
within the authorized scope. Record unavailable selected capabilities and
continue independent analysis with the applicable OWASP, CWE and ASVS guidance.

When contributing to `full-audit`, pass the bounded security assignment and
requested endpoint to the selected provider. Follow its installed mode for
that assignment and retain its evidence and limits in the caller's consolidated
report, linking provider artifacts when its selected mode requires them.

Inspect code and relevant configuration without changing product behavior.
Use current authoritative references when their version matters. Report concrete
findings with evidence, reachable conditions, impact, suggested corrections and
coverage limits. Distinguish a demonstrated problem from an unverified concern.
Use the [shared finding/evidence method](../audit/references/project-audit.md#findings-and-evidence)
for causal IDs, attributable reproductions and status upgrades. Preserve the
caller's consolidated report when this is one lens of a full audit.

Main judges returns and retains them in the same Page, or normally
`reviews/04-security.md` in file modes. Use the operator's
language for the response. The audit creates no permission gate or automatic
implementation authority; requested fixes follow existing scope and native controls.
