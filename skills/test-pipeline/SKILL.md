---
name: test-pipeline
description: Run a proportionate test workflow for a service or feature.
---

# Test workflow

Resolve the supplied service path or use the current directory. Identify the
language, existing test commands and coverage configuration. Honor the
requested scope and options.

- `--modules auth,payments` limits testing to the selected modules.
- `--coverage-only` checks coverage configuration and runs the applicable
  coverage command without generating tests.
- `--skip-security` omits an optional security scan from this test request.

Run the applicable tests and coverage commands. Where the request includes test
changes, add tests for the named scenarios and verify them. For a frontend,
use the repository's browser coverage and [test-cross-browser](../test-cross-browser/SKILL.md)
when browser behavior is in scope. Delegate bounded test work only when useful.

Use project-declared coverage targets. Report actual metrics, untested scope
and missing infrastructure. Retain useful results in the effort's
[workspace](../workspace/SKILL.md) and store captures in a real operational
directory.
