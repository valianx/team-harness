# Codex runtime

Team Harness ships a Codex plugin at `plugins/team-harness/` and a repository
marketplace at `.agents/plugins/marketplace.json`. The tagged Git tree is the
artifact; there is no separate Codex archive.

## Install and lifecycle

Add the repository marketplace, install the plugin, and start a new thread:

```text
codex plugin marketplace add valianx/team-harness
codex plugin add team-harness@team-harness
```

Start using skills immediately. Optionally invoke `$team-harness:setup` to configure workspace and language
preferences and optional GitHub identity routes. Team Harness stores those
settings at `${CODEX_HOME:-$HOME/.codex}/.team-harness.json`. Codex owns the
selected model, reasoning effort, permissions, features, MCP registrations and
credentials. The plugin ships skills and references for the active conversation.
An explicit setup import can copy missing values from Claude Code or opencode
without printing opaque values; normal Codex modes never read another
runtime's configuration and existing Codex-native values always win.

Contributors testing an already trusted local checkout can replace the first
command with `codex plugin marketplace add .`.

For a smaller Git checkout, include both the catalog and its local plugin source:

```text
codex plugin marketplace add valianx/team-harness \
  --sparse .agents/plugins \
  --sparse plugins/team-harness
```

Use `$team-harness:update` for the normal update flow. It refreshes the
marketplace, compares versions, refreshes the installed plugin through an
idempotent native `codex plugin add` under native permissions, then runs one
versioned convergence helper for the optional snapshot alias, Team Harness
settings and legacy role cleanup. Updates and their automatic reload leave MCP
services untouched and do not query them. Equal-version updates can
repair an incomplete installation.

After a successful update, `$team-harness:reload` attempts session activation
separately. It refreshes requested skill instructions and uses only reload
controls exposed by the current backend. It verifies native components before
reporting them active; installation and tool discovery alone leave activation unverified.
Without suitable controls, affected components remain unverified. A reconnect
is warranted only for a demonstrated activation requirement, preserving the
same conversation. See [reload](../skills/reload/SKILL.md) for runtime procedures.

The update receipt describes three domains and leaves native execution policy
to Codex. Read the installed update skill for the current receipt schema.
A real active old snapshot is preserved so its already-known skill and resource
paths remain operational, while a missing or previously bridged path may follow
the new snapshot. The updater never overwrites a real cached directory or an
unrelated symlink and still repairs current-version installations. The native
snapshot sequence remains `codex plugin marketplace upgrade team-harness`,
followed by `codex plugin add team-harness@team-harness --json` only when the
semantic version comparison requires installation or an equal-version refresh
was forced.
Never remove the active plugin during an update: keep its versioned cache path
until replacement is verified, so the running conversation has a stable resource
root.
If post-install reconciliation stops partway through, rerun
`$team-harness:update`; the receipt identifies the failed domain, completed
idempotent work is skipped on the next pass, and the updater preserves both the
prior snapshot and safe writes rather than attempting a destructive rollback.
Run `codex plugin marketplace remove team-harness` only when no installed
plugin still depends on it.

During local plugin development, make a real file change before reinstalling so
the development cache key changes; then run
`codex plugin add team-harness@team-harness --json` again, then use Team Harness
`reload` in the same thread. If no source byte has changed, Codex may correctly reuse the same
cached snapshot.

Codex does not receive a Team Harness policy-hook layer. Setup and update
maintain TH workflow settings, skills and integration prerequisites;
they preserve native sandbox, approval, network and writable-root preferences.
Reload assesses activation through controls exposed by the active host.
A changed declaration or unavailable activation evidence does not by itself
establish a restart requirement; reconnect only when the host reports that a
specific component cannot activate in place. Claude-only context or
observation integrations are documented with their owning runtime and are not
projected into Codex.

`workspace-mode: local | obsidian | gpt-space` resolves through the shared
workspace skill. TH 3.48.0 supports remote context through current native Codex
Pages; this does not provision a connector for other hosts. Setup verifies the
Space root and its `workspace` container before saving their non-secret IDs.
Existing bindings and legacy file preferences remain readable. Main persists
remote narrative returns; file tools receive separate local operational storage.
A configured destination is not a permission grant.
When a real write fails, report the affected target and available native remedy.
Use native permission controls for an explicitly requested access change; do not
treat a different policy or unavailable activation evidence as update failure.

The plugin supplies the shared Team Harness skills. Codex-specific lifecycle
contracts remain hand-authored. Other skills use generated
runtime adapters that package the canonical workflow, references, scripts, and
assets while translating invocation, configuration paths, tools, delegation,
and permission boundaries. Consumers do not need the Go installer.
Run `$team-harness:modes` for the catalog, or use Codex's skill picker.

## Native models and optional review

Run `plan`, `implement`, and `review-pr` in the current conversation. The user can
explicitly choose `analyze` for a lightweight investigation. The agent does not
select it automatically. For an
independent local review with `verify`, use a separate native read-only
assignment when available. Pass the pinned commit, the relevant questions and
the [review guidance](../references/_shared/inline-review-contract.md). Respect the
client's model and access settings. Report any gap in independent coverage.

Updates and explicit cleanup requests remove known, unchanged Team Harness agent
definitions from the active Codex home. Files with user edits, older releases
that cannot be identified, and native `config.toml` stay in place. Review any
remaining native model or feature settings in Codex. For an explicitly selected
project, the installed setup skill documents how to retire the matching legacy
role files from that checkout.

`project_doc_fallback_filenames` is a native compatibility setting for
repositories with Claude instructions. Set it in Codex if needed. Project-level
instructions in this repository are managed separately from a consumer's global
configuration.

## Verify

```bash
node tools/codex-runtime/sync-skills.mjs --check
node tools/codex-runtime/validate-marketplace.mjs
python3 tests/test_codex_runtime.py
python3 tests/test_codex_update_convergence.py
python3 ~/.codex/skills/.system/plugin-creator/scripts/validate_plugin.py plugins/team-harness
```

The final command is an optional contributor check when the system
`plugin-creator` skill is installed; CI uses the repository structural validator.
