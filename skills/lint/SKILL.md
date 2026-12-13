---
name: lint
description: Check Team Harness skill references, native integration settings and installed hooks.
---

# Lint

Inspect the repository or installed Team Harness package through the current
client. Keep checks tied to observable breakage.

- Check relevant skill entry points and internal links. Confirm that referenced
  resources ship with the selected installation and hooks resolve to runnable
  entry points. Inspect actual tool settings when diagnosing native integration.
- In a Team Harness source checkout, use the documented package and reference
  checks. Use installed `agnix --strict .` when its configuration checks are
  relevant. Report an unavailable checker as a coverage limit.
- For `--against "<name> | <description> | <keywords>"`, compare the proposed
  workflow with the existing skill catalog. Cite overlaps and suggest reuse
  or a distinct scope.
- For `--changed`, limit qualitative review to modified skills and their affected
  references. Treat length and historical wording as editing considerations.

For Claude Code projects using global command copies, compare project
`.claude/commands/*.md` with the same names in `~/.claude/commands/`.
Report missing and differing commands. With `--fix`, create the destination
directory if needed, copy missing commands and update differing managed copies
from the project. Leave unrelated files, links and ambiguous collisions untouched.
Recheck the copies and list what changed. Leave all other findings for review.

Without `--fix`, keep the entire check read-only. For plugin-managed skills,
use the client's install or update workflow to resolve drift. Keep a single
installation and preserve native settings.
