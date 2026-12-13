---
name: bootstrap
description: Initialize runtime-native project instructions and conventions for a repository.
---

# Bootstrap

Use the [project bootstrap guide](../../references/init-project.md) in this chat.
Inspect the repository first. Create or update the active client’s project
instruction file with verified commands and conventions, preserving existing
user guidance. Use `CLAUDE.md` for Claude Code and `AGENTS.md` for Codex, OpenCode
and Pi. Create a changelog when absent and keep local workspace notes out of Git.

Honor `--scaffold-rereview-workflow` for the GitHub Actions re-review reminder
and `--scaffold-review-policy` for `.team-harness/review-policy.md`. Use the
matching template from this skill's `assets/` directory. Preserve
existing workflow and policy files. Report changed files and any command that
could not be verified.
