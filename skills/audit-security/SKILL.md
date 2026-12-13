---
name: audit-security
description: Scan shipped Team Harness assets for agent registration, hook issues and secrets.
---

# Team Harness security scan

Run `scripts/security_scan.py` with Python from this skill's installation.
Use `tests/test_security_scan.py` as the repository wrapper when developing TH.
Use `--root <asset-root>` for a specific installation. For OpenCode, target
its configured root containing `skills` and `th-references/agents`. Scope the
scan to Team Harness assets and leave native user settings out of its findings.
OpenCode skills carry the `team-harness/config` metadata key. The scanner
skips other packages and host hooks there. Pi skills live in
`installer-assets/pi-skills/` under the package root.

Checks cover shipped agent registration files, unsafe shell patterns in hooks,
hook manifest command shapes and high-confidence secrets in distributed assets.
Use the scanner's `--help` for current options. Report its exit status, finding
severity and scope. Preserve secret redaction and any coverage limits. The scan
reports findings without making changes.
