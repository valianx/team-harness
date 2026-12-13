# Troubleshooting

## Codex plugin or skills do not appear

Run Team Harness `reload` in the existing thread after install or upgrade. It
refreshes supported plugin components and distinguishes unavailable activation
evidence from a demonstrated need to reconnect. Confirm the marketplace and
plugin with `codex plugin marketplace list` and `codex plugin list`. Team Harness 4.2 uses the active chat for all workflows.

## Codex permissions or skills do not behave as expected

Codex action boundaries are owned by its native sandbox, permissions and
approval reviewer. Team Harness does not install a Codex policy-hook layer.
Run `reload` to refresh skills and commands, then inspect the native
runtime status. Missing evidence alone does not establish a restart
requirement; reconnect only when the host reports a stale component that
cannot be activated in place.

## Plugin install fails: "source type not supported"

**Error:** `Failed to install: This plugin uses a source type your Claude Code version does not support.`

**Cause:** Claude Code version is too old for the marketplace source format.

**Fix:** Update Claude Code to the latest version and retry.

---

## Plugin install fails: "Permission denied (publickey)"

**Error:**
```
Failed to clone repository: git@github.com: Permission denied (publickey).
fatal: Could not read from remote repository.
```

**Cause:** Claude Code clones plugins via git. If git is configured to use SSH for GitHub but no SSH key is set up, the clone fails.

**Fix:** Force git to use HTTPS for GitHub:

```bash
git config --global url."https://github.com/".insteadOf "git@github.com:"
```

Then retry `/plugin install th`.

---

## Plugin install fails: "No ED25519 host key is known"

**Error:**
```
No ED25519 host key is known for github.com and you have requested strict checking.
Host key verification failed.
```

**Cause:** The `~/.ssh/known_hosts` file doesn't have GitHub's host key (common on machines that only use `gh` CLI without SSH).

**Fix:**

```bash
mkdir -p ~/.ssh
ssh-keyscan -t ed25519 github.com >> ~/.ssh/known_hosts 2>/dev/null
```

Then retry `/plugin install th`.

---

## 0 skills loaded after install

**Symptom:** `/reload-plugins` shows `0 skills`.

**Cause:** Skills require YAML frontmatter with a `description` field to be discovered by the plugin system. If the SKILL.md files don't have frontmatter, the plugin loader skips them.

**Status:** Under investigation. Skills are invoked via the orchestrator flow which routes internally — the 0-skill count does not block normal usage via `@th:orchestrator`.

---

## Duplicate agents/skills after migrating from binary installer

**Symptom:** Old agent names still appear or skills fire twice.

**Cause:** Files from the binary installer remain in `~/.claude/agents/`, `~/.claude/skills/`, and `~/.claude/commands/` after the upgrade.

**Fix:** Inspect the retired installer's ownership ledger and preview each
legacy path. Remove a file only when its recorded Team Harness ownership and
contents both match trusted installer stock, following the
[migration procedure](./plugin-migration.md). Preserve modified files and any
path whose ownership or stock contents cannot be verified. Never use wildcard
or recursive removal against the commands, agents or skills directories.

Do not remove arbitrary user hooks or settings entries. Preserve native
permission configuration and any context/observation integration that is not
owned by the retired installer path.

The files that must be preserved (they hold your configuration):
- `~/.claude.json` — MCP server config
- `~/.claude/.team-harness.json` — logs mode and vault path
- `~/.claude/CLAUDE.md` — dispatch rule

---

## MCP servers not connecting

**Symptom:** Memory or Context7 MCP server shows errors or is unavailable.

**Fix:** Inspect the native runtime's MCP registration first. Run
`/th:setup` only when you want to configure Context7 explicitly; it preserves
existing Memory and Context Harness entries and does not request or copy their
credentials. Repair a Memory or Context Harness entry through the runtime's
native MCP mechanism. Reconnect only when the host reports that activation
requires it.

---

## Plugin not updating

**Symptom:** After running `/plugin marketplace update`, changes don't seem to apply.

**Fix:** Run `/th:update` to refresh the catalog and download the selected
snapshot. For the equivalent Claude Code CLI sequence:

```
claude plugin marketplace update team-harness-marketplace
claude plugin update th@team-harness-marketplace
```

Then activate the downloaded snapshot in the current Claude Code conversation:

```
/reload-plugins
```

If changes still don't appear, reconnect only after confirming that reload
was unavailable or the host reports the running session is stale.
