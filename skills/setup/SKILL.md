---
name: setup
description: Customize Claude Code preferences or a selected Team Harness integration on request.
---

# Optional Claude Code preferences

Read [the shared setup guide](optional.md) first. With no requested change,
give one example of a preference the operator can set later and stop.
Run only the matching section below. Diagnostics require an explicit status request.

Interpret $ARGUMENTS or the current request. For preference changes, merge only
the selected keys into `~/.claude/.team-harness.json` atomically. Start with an
empty object if absent. Preserve existing data on invalid input. Reuse supplied
values instead of asking again.

## Read-only status and setup choices

Handle `status` and `status --all` before provider routing, version refresh or writes; report and return.
Resolve the actual native configuration root and selected TH plugin root from the host.
Verify Python 3.8+ with bounded literal argv probes: `python3`, then `python`;
on Windows, try `py` with `-3`, then `python`, then `python3`. Keep executable/prefix arguments separate.
Invoke the verified interpreter with this skill's absolute `scripts/setup_status.py` path and
`--runtime claude --root ABS_CONFIG_ROOT --package-root ABS_PACKAGE_ROOT`; pass the selected `--scope`.
Add `--all` only for an explicit inventory of other hosts; discovery authorizes no installation or configuration.
Use `scripts/setup_requirements.json` for operation-specific prerequisites and recovery.
Report CLI, package, configuration and activation separately; file presence leaves activation unknown.
Without a suitable interpreter, inspect native evidence directly and report helper inspection unavailable,
with recovery; this is a partial diagnostic, not a failed native installation. Never print raw settings or command output.

## Upstream provider route

For the explicit `cloudflare-security` target, follow
[Cloudflare security](../cloudflare-security/SKILL.md) with the `install` operation
and requested scope. Complete this provider route before TH configuration and
continue the TH flow only when TH setup was also requested.

Route the explicit targets `superpowers`, `tea`, `rea`, `semgrep`,
`dependency-cruiser`, `knip`, `sentry`, `quality` and `quality-tools`
(also `bmad tea`)
here before inspecting or reconciling TH configuration. For a provider-only
request, complete that route and return without creating TH settings. Continue
the TH-specific procedure only when TH setup was also requested.

Match provider names as complete words in the requested target, never as
substrings: `team` and `team-harness` do not select `tea`. TH-only options apply
only to a separately requested TH operation.

For an explicit `rea` target, follow [REA application research](../spec/references/upstream-tools.md#rea-application-research)
for the active client and return from this provider-only route. REA is separate
from quality selection and is never prepared by unrelated setup or update.

Before routing a bare `find-bugs` target, resolve the owner from the live task:
TH project/module diagnosis or Sentry's upstream captured-change method. If it
remains ambiguous, ask which owner is intended before installing or updating.
An explicit `sentry find-bugs` or `getsentry/skills` selects the provider route;
TH's OpenCode entry is `th-find-bugs`.

Read [the shared upstream-tool integration reference](../spec/references/upstream-tools.md)
when the operator names Superpowers, TEA, or a quality capability. When one is explicitly requested, use its official
mechanism under native permissions:

- Superpowers: official host-plugin install/update and native skill discovery.
- TEA: official BMAD module install/update, then its upstream test-design, test-review, or
  trace entry (or runner when available).
- Semgrep CE: the policy's host-appropriate PyPI/Brew/uv/pipx route; verify `semgrep` and
  keep local CE scans unlogged-in unless the operator explicitly selects an account-backed
  provider.
- dependency-cruiser and Knip: the project's existing npm executable first; otherwise the
  policy's official npm tool-cache route. They are applicable to JS/TS audit only and do not
  silently modify project manifests.
- Sentry `find-bugs`: the official Vercel Skills CLI route for `getsentry/skills`, targeted
  to the active native agent. Resolve by owner/source plus objective because TH also has a
  `find-bugs` skill; do not overwrite either installation.

The explicit quality route is a preparation request, not a universal install switch. A bare
`quality`/`quality-tools` target lists the four selectable capabilities and asks the operator
to choose the objective/stack; it does not install all providers. For a selected capability:

1. Read the quality capability guidance in the upstream-tool reference. Select a provider only when the requested objective,
   stack, active host and project configuration make it applicable.
2. Check the existing project/tool-cache executable or native skill, its resolved version,
   prerequisites, invocation and supported output destination. Report `installed`,
   `discoverable` and `usable` separately.
3. If missing or unusable and the operation is authorized, use the official owner route from the
   policy. Keep tool-only installs outside the repository; adding a project dependency or
   configuration is a separate product change and needs that scope.
4. Verify the selected command/skill on the active host and pass the selected
   context locator and separate operational storage when file output is required.
   Report a concrete recovery when activation remains pending. Do not install an
   inactive host or request a restart unless the host reports a specific activation limitation.

Keep provider-owned files and configuration intact. Report installed capability and active
session separately; propose a reload or restart only for a documented host limitation or
observed stale activation.

## Context7

Only on explicit request, reuse the existing registration or configure the native
Claude Code MCP entry for `npx -y @upstash/context7-mcp` with
`DEFAULT_MINIMUM_TOKENS=10000` and the operator's environment reference
for `CONTEXT7_API_KEY`. Preserve other entries. Verify only this integration.

## Workspace

Resolve workspace preferences with [workspace](../workspace/SKILL.md), reusing
an effort binding before defaults. A present `workspace-mode` is authoritative
even when invalid; only its absence permits valid legacy `logs-mode` selection.
When both keys are absent, default to local. Diagnose a conflict once without read-time repair.
For a requested workspace change, validate the complete destination before the
first configuration write; unavailable remote setup leaves existing bytes intact.

For Obsidian, verify the existing absolute vault and safe relative subfolder
(default `work-logs`) before saving `logs-path` and `logs-subfolder`.
Explicit local/Obsidian selection writes matching `workspace-mode` and `logs-mode`
values. Blank input preserves existing representation and destination. Existing
efforts keep their binding when the default changes.

Remote mode requires TH 3.48.0 and actual native Pages capability. This release
supports capable Codex hosts; Claude Code, OpenCode and hosts without those tools
retain remote configuration and report unavailable. Do not invent an endpoint,
request tokens or claim older readers support the selector.

On a capable host, Main follows
[native Space setup](../workspace/references/native-space.md): verify the actual
Space root, read/list all children, and resolve the exact `workspace` container
by ID, title, parent and Space membership. Create it only after complete authorized
discovery proves absence. Reuse observed IDs after uncertain writes; incomplete,
ambiguous or denied discovery permits no replacement create or local fallback.
Read back the verified destination before persisting `workspace-mode: gpt-space`,
`workspace-space-id` and `workspace-container-page-id`; remove stale `logs-mode`.
Use `classifySpaceSetup` with actual remote results, config-write outcome and
selected config readback. Failed/unknown local persistence retains observed IDs
and reports partial readiness with configuration repair, never another container.
Report configured, accessible, readable and writable outcomes separately. Remote
readiness uses native evidence; a filesystem preflight cannot prove it.

### Optional Obsidian permissions

Only when specifically requested for a configured Obsidian destination, follow these steps.

The obsidian vault sits outside the current project's working tree, so the native client may prompt for `Edit` or `Write` access based on its current permission settings. This sub-step offers to add local permission rules once, up front, so authorized future work can write to the vault. Full contract, including the `//` double-slash anchor rationale and the documented upstream residual: `docs/permission-provisioning.md`.

1. Compute `base = {logs-path}/{logs-subfolder}` normalized to POSIX (`C:\vault\Work` → `/c/vault/Work`) and anchor it with a leading `//` (a single leading slash anchors to the settings-source directory, not the filesystem root, and silently fails to match paths outside the cwd — upstream Claude Code issue #25137).
2. **Resolved-value validation floor (before any rule is constructed).** Reject and abort provisioning — no gate, no rule written — when the resolved `base` is empty, `/`, the user home (`~`, `$HOME`, or its expanded form), a filesystem top-level directory (fewer than 2 path segments below root), or contains a `..` path-traversal segment or a glob metacharacter (`*`, `?`, `[`, `]`). Report a one-line reason (e.g. "Obsidian workspace path resolves to the filesystem root — provisioning aborted.") and return without offering a gate. Full contract: `docs/permission-provisioning.md § Resolved-value validation floor`.
3. **Already-present check (before any gate is shown).** Read `~/.claude/settings.json` (if present) and check whether `permissions.allow` already contains BOTH `Edit(//{base}/**)` and `Write(//{base}/**)`, the read-only allowlist set below, `permissions.additionalDirectories` already contains `//{base}`, AND `permissions.deny` already contains BOTH `Edit(//{base}/.git/**)` and `Write(//{base}/.git/**)`.
   - **Already present → no gate, no write** (silent pass-through) — report the covering rule(s) and target file for audit visibility, then return:
     ```text
     Permission rules for the obsidian workspace are already present in ~/.claude/settings.json:
       Edit(//{base}/**)
       Write(//{base}/**)
       additionalDirectories: //{base}
       deny: Edit(//{base}/.git/**), Write(//{base}/.git/**)
       Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git show:*),
       Bash(git rev-parse:*), Bash(git branch --list:*), Bash(git worktree list:*),
       Bash(ls:*), Bash(cat:*), Bash(rg:*), Bash(grep:*),
       Bash(gh pr view:*), Bash(gh pr list:*), Bash(gh issue view:*), Bash(gh issue list:*),
        Bash(gh auth switch:*)
     ```
   - **Missing (any of the entries) → present the gated Y/n offer below.**
4. Present the exact rules for confirmation, including the `.git/` deny pair (never covers `.git/` — `docs/permission-provisioning.md § ".git/" exclusion invariant`), the read-only allowlist set (`docs/permission-provisioning.md § "Read-only allowlist — disjointness invariant"` — canonical definition; excludes every form of `gh api` and every effective git verb), and the cross-project blast-radius note. Write nothing until the operator answers:
   ```text
    Grant write access without prompting to the obsidian workspace, and add a
    read-only allowlist (inert Bash commands and gh read verbs)?
     Edit(//{base}/**)
     Write(//{base}/**)
     additionalDirectories: //{base}
     deny: Edit(//{base}/.git/**), Write(//{base}/.git/**)
     Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git show:*),
     Bash(git rev-parse:*), Bash(git branch --list:*), Bash(git worktree list:*),
     Bash(ls:*), Bash(cat:*), Bash(rg:*), Bash(grep:*),
     Bash(gh pr view:*), Bash(gh pr list:*), Bash(gh issue view:*), Bash(gh issue list:*),
      Bash(gh auth switch:*)

   This rule applies to every Claude Code session on any project,
   and persists until manually removed from ~/.claude/settings.json.

   Add these rules to ~/.claude/settings.json? [y/N]
   ```
5. **On `n`/Enter (operator decline):** write nothing. Report that provisioning was declined for this run and return. This is distinct from a native runtime refusal or failed write; neither is recorded as an operator decline or retried within the same run.
6. **On `y` (confirm):** merge-write-whole-document to `~/.claude/settings.json` — back up the existing file to `settings.json.bak` (`0o600`, single rolling backup, skipped if the file does not yet exist), read the full JSON (start from `{}` if the file does not exist), append the two `Edit`/`Write` rules plus the `.git/` deny pair and the read-only allowlist set to `permissions.allow`/`permissions.deny` and the base to `permissions.additionalDirectories`, deduplicating against any entry that already covers this exact base, preserve every other key untouched, then write the merged document to a temp file (`0o600`) and rename it atomically over the target. Re-read and parse the target after the rename and verify every requested entry before reporting success.
   - If the native runtime refuses or reports failure before verification, report provisioning as unconfirmed, name `~/.claude/settings.json` as the pending target, do not repeat the refused write or widen permissions, and return.
   - If verification is unavailable or fails after the write may have partially succeeded, report the known partial or unknown state and the entries that are present or unconfirmed. Do not claim that nothing changed or that all rules were provisioned, and do not retry. Return.
7. **Only after verification succeeds**, report the rules provisioned and verified and the target file:
   ```text
   Permission rules provisioned and verified in ~/.claude/settings.json:
     Edit(//{base}/**)
     Write(//{base}/**)
     additionalDirectories: //{base}
     deny: Edit(//{base}/.git/**), Write(//{base}/.git/**)
     Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git show:*),
     Bash(git rev-parse:*), Bash(git branch --list:*), Bash(git worktree list:*),
     Bash(ls:*), Bash(cat:*), Bash(rg:*), Bash(grep:*),
     Bash(gh pr view:*), Bash(gh pr list:*), Bash(gh issue view:*), Bash(gh issue list:*),
      Bash(gh auth switch:*)
   ```

This sub-step never adds a rule for an outward action (`git push`, `gh pr *`, any GitHub/ClickUp API write, any form of `gh api`). The read-only allowlist stays limited to inert inspection commands and the explicitly listed read-only integrations; the `Edit`/`Write`/`additionalDirectories` rules stay scoped strictly to the obsidian workspace base resolved above. Native host permissions and approvals remain the authority for outward actions.

### 3b. Configure GitHub identity routes (gated)

**Optional, gated. Skipped silently unless the operator opts in.** Configure
portable workspace-prefix routes using the packaged
`scripts/manage_github_identities.py` helper. The schema is runtime-neutral:

```json
{
  "github": {
    "account_routes": [
      {
        "workspace": "/absolute/workspace/prefix",
        "host": "github.com",
        "account": "github-login",
        "config_dir": "/optional/isolated/GH_CONFIG_DIR"
      }
    ]
  }
}
```

`config_dir` is optional. When present, it is the preferred isolated strategy:
every `git`/`gh` publication command receives that `GH_CONFIG_DIR`. When absent,
delivery may select the configured account just in time with `gh auth switch`.
The latter is a compatibility strategy for an existing multi-account
`hosts.yml`; never use it concurrently for two GitHub writes in the same host.
The isolated-directory checks require POSIX permission bits. On native Windows,
use a route without `config_dir` and the host's scoped credential facilities;
do not retry `chmod` to manufacture private-directory evidence or add a TH ACL
manager. Preserve the existing account outside the publication operation.

1. Run `python3 scripts/manage_github_identities.py --runtime claude show` and
   show only the current paths, hosts, and account names.
2. Use the requested routes. If none were supplied, ask for the missing mapping.
3. Collect zero or more entries: absolute workspace prefix, host (default
   `github.com`), account login, and optional absolute isolated
   `GH_CONFIG_DIR`. Do not infer values from this repository or ship example
   accounts/paths as defaults. Longest matching workspace prefix wins.
4. When `config_dir` is provided, require a regular `hosts.yml` at mode `0600`,
   a private directory, and a location outside every git worktree. Provisioning
   it with `GH_CONFIG_DIR=<dir> gh auth login` is an operator action; setup never
   reads, prints, copies, or stores token bytes.
5. Pass the complete JSON array to:

   ```bash
   python3 scripts/manage_github_identities.py --runtime claude configure \
     --routes-json '<validated JSON array>'
   ```

   The helper validates paths and account/host grammar, rejects token-shaped
   input, preserves unrelated settings, backs up an existing document, and
   writes atomically at mode `0600`.
6. Publication resolves the identity immediately before its first GitHub call:

   ```bash
   python3 scripts/manage_github_identities.py --runtime claude resolve \
     --repo-root '<absolute repo root>' --host '<remote host>'
   ```

   A matched isolated route pins `GH_CONFIG_DIR` for every subsequent `git` and
   `gh` call. A matched account-switch route verifies the active account,
   switches only when required, and verifies `gh api user -q .login` before the
   outward write. A failed verification blocks publication; it never recommends
   login while `gh auth status` reports valid credentials. No hook auto-switches
   accounts.

## Preferences

- Language: set `language` to the requested lowercase two-letter ISO code.
  For automatic detection remove just that key.
- English corrections: set `english_learning` to a boolean. Change language
  only if the operator requests immersion too.
- ClickUp: set only `clickup.workspace_id` to the requested ID.
- Obsidian Tasks: merge `enabled` into the `obsidian_tasks` object. Preserve
  the vault and task format. Use `/th:todo setup` for task-specific settings.

## Explicit guide synchronization

Only on request, sync the selected managed blocks in `~/.claude/CLAUDE.md`.
Read `managed-blocks/orchestrator-dispatch-rule.md` or
`managed-blocks/voice-rule.md` from this installation. Replace the matching
marked block in place or append it once. Preserve unrelated instructions.
Use `/th:update` for package updates and legacy migrations.

## Selected dependencies

Use `scripts/setup_requirements.json` for the requested operation only.
Check its interpreter or tool version before use. If missing, offer the
platform's supported installation route and verify the selected tool afterward.
