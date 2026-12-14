---
name: setup
description: "Configure or reconfigure the complete Team Harness Codex installation: workspace preferences and integration verification. Use when the operator invokes Team Harness setup or asks to configure any Codex integration."
---

# Team Harness setup for Codex

Read [the shared setup guide](optional.md) first. With no requested change,
give one example of a preference the operator can set later and stop.
Run only the matching section below. Diagnostics require an explicit status request.

Team Harness settings are native and runtime-isolated at
`${CODEX_HOME:-$HOME/.codex}/.team-harness.json`. Never read Claude Code or
opencode settings during ordinary operation; explicit `status --all` permits read-only inventory. Never modify their files. MCP
registrations and credentials are owned by the native runtime and are left
untouched unless the operator explicitly selects an integration.

## Read-only status and setup choices

Handle `status` and `status --all` before provider routing, marketplace refresh or writes; report and return.
Bind the actual Codex configuration root, selected plugin snapshot and project/global scope from native discovery.
Verify Python 3.8+ using bounded literal argv: `python3`, then `python`; Windows uses `py` with `-3`, `python`, `python3`.
Invoke its verified executable/prefix with this skill's absolute `scripts/setup_status.py` path and
`--runtime codex --root ABS_CONFIG_ROOT --package-root ABS_PACKAGE_ROOT --scope SCOPE`.
Retain that literal argv prefix for every Python helper below; `<verified-python-argv>` is notation for it, including launcher arguments such as `py -3`, never a replacement `python3` lookup.
Only explicit `--all` inventories other hosts; never borrow their settings or configure a detected host.
Use `scripts/setup_requirements.json` for capability prerequisites.
Keep CLI, package, configuration and activation separate; manifests or convergence receipts leave activation unknown.
If the helper interpreter is unavailable, inspect native evidence and report a partial diagnostic with recovery,
not failed plugin installation. Do not download the Go installer or expose raw settings/command output.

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
when the operator names Superpowers, TEA, or a quality capability. For an explicit provider
request, use the official Superpowers plugin lifecycle, the BMAD TEA module
and upstream entries, or the selected quality provider's owner route. Preserve
provider files and configuration, and distinguish installed, discoverable and usable capability
from active session; only propose reload/restart for a documented host limitation or observed
stale activation.

### Quality capability route

`quality`/`quality-tools` lists Semgrep CE, dependency-cruiser, Knip and Sentry `find-bugs` and
asks for a concrete objective/stack; it never installs all quality providers. For an explicit
quality target, read the shared upstream-tool reference, reuse a healthy project/tool-cache
executable or native skill, and prepare only the selected active-host capability when authorized:

- Semgrep CE: official Brew/Python/uv/pipx route; verify `semgrep`, Python `>=3.10`, explicit
  rules/config and local JSON/SARIF output.
- dependency-cruiser: official npm project/tool-cache route; verify Node `^22 || ^24 || >=26`,
  `depcruise` and project entry-point/resolution configuration. Audit JS/TS only.
- Knip: official npm project/tool-cache route with TypeScript peer dependencies when needed;
  verify Node `^20.19.0 || >=22.12.0`, `knip` and entry-point/framework configuration. Audit
  JS/TS only.
- Sentry `find-bugs`: official `npx --yes skills@1.7.0 add getsentry/skills --skill find-bugs
  --agent codex --global --yes`; resolve the duplicate basename by owner/source and objective,
  and do not overwrite TH's project/module skill.

Report `installed`, `discoverable` and `usable` separately, pass the selected context
locator and separate operational storage for file output, and report a concrete recovery for pending activation. Do not
modify project manifests without separate product scope or install inactive-host capabilities.

Resolve all helpers relative to this skill and use them for every managed
write:

- `scripts/manage_config.py` validates, backs up, and atomically writes native
  settings with mode `0o600`.
- `scripts/retire_agents.py` removes unchanged role files shipped by earlier versions.
- `scripts/manage_github_identities.py` validates and atomically manages the
  runtime-neutral GitHub workspace/account routes without reading token bytes.

## Targeted settings

For workspace, language, English learning, ClickUp, Obsidian Tasks or an explicit
import, use this installation's `scripts/manage_config.py` with Python 3.11+
(`python3`, `python` or Windows `py -3`). Use the verified literal argument prefix.
Read only the selected profile with `show`, without exposing raw output. Stop on
malformed JSON. Use the installed plugin manifest's version for `--version`
when available. Otherwise omit the option to preserve existing metadata.
Never refresh the marketplace or run an update to change a preference.

### Explicit import only

For an explicit import from Claude Code or OpenCode, inspect just that source
with `scripts/manage_config.py inspect-import --from SOURCE` before writing.
Use only the selected source (`claude` or `opencode`) with
`scripts/manage_config.py import --from SOURCE`. Add `--version` only with a version
verified against the installed manifest. Ignore inherited version variables.
The helper deep-fills missing keys, copies opaque values without printing
them, preserves existing native values, and records provenance. Workspace
selectors and their mode-specific destination form one preference group:
any native selection/destination wins across alias names. Imported remote
data is unverified until the native procedure below succeeds. Never merge
sources silently or add another import authorization ceremony.

### Preference changes

Use one `scripts/manage_config.py set --set KEY=JSON` call with the requested
assignments only. Validate any requested workspace destination before writing.

- Resolve workspace selection through [workspace](../workspace/SKILL.md).
  Reuse the current effort's binding before defaults; a default change never
  migrates it. A present `workspace-mode` wins even when invalid. Only its
  absence permits valid legacy `logs-mode: local | obsidian`; absence of both
  defaults to local. Report conflicts once without repair. Blank input keeps
  the existing representation; pass a selector to `set` only for an explicit
  workspace choice. Explicit local/Obsidian selection writes both selectors
  equal; remote selection removes the stale alias.
- For `obsidian`, require an existing
  absolute vault path plus a safe relative subfolder. Reject filesystem
  roots, the user home, traversal, globs, and symlink escapes. Preserve the
  configured destination as a Team Harness preference; writing there remains
  subject to the host's native permission boundary. Verify actual access before
  reporting the destination ready. Report an observed native refusal and its
  exact target.
- For `gpt-space`, require TH 3.48.0 and actual native Pages tools, then follow
  [native Space setup](../workspace/references/native-space.md) and the current
  provider skill. Main verifies the Space's real root Page, complete child
  discovery and exact container ID/title `workspace`/parent/Space association.
  Use the metadata guards before any create; incomplete or ambiguous discovery
  cannot prove absence. Reuse a verified stored ID and retain observed IDs
  after uncertain writes. Never use a Space ID as a Page parent.
  Read back the actual destination before persisting both opaque settings,
  `workspace-space-id` and `workspace-container-page-id`, with canonical mode
  `gpt-space`. The helper validates their data, not native access. It removes
  `logs-mode` and rejects an incomplete/invalid destination without a write.
  Feed actual remote outcomes, command result and selected settings readback
  to `classifySpaceSetup`. Failed/unknown config persistence is partial
  readiness: retain the observed IDs and repair persistence without creating
  another Page. Report configured, accessible, readable and writable outcomes
  separately; a local filesystem probe provides no remote readiness evidence.
  A host without native Pages capability preserves existing remote identity
  and reports unavailable, with no local fallback. Do not provision endpoints,
  tokens or connectors, claim older-reader support, or claim Claude/OpenCode
  remote execution. File tools use separate declared operational storage;
  plans, investigation and handoffs stay in the same effort Page.
- Preserve the native `sandbox_mode`, `approval_policy`,
  `approvals_reviewer`, `network_access`, and `writable_roots` values. Native
  permission settings and server-side GitHub branch protection remain
  authoritative; TH no longer supplies an additional force-push interceptor.
- Language is a two-letter lowercase code or absent for automatic detection.
- English learning and Obsidian Tasks are booleans.
- Legacy `lane-autoselect` values (`announce-and-proceed-on-trivial` or
  `always-stop`) are migration-only and non-authoritative; never set or use
  them to route.
- ClickUp stores only a workspace ID, never a token.

### GitHub identity routes

For the explicit `github-accounts` target, configure the
runtime-neutral `github.account_routes` array with
`scripts/manage_github_identities.py`. First run:

```bash
<verified-python-argv> scripts/manage_github_identities.py --runtime codex show
```

Each entry contains an absolute `workspace` prefix, `host` (default
`github.com`), `account`, and optional isolated `config_dir`. Ask for values;
never ship or infer developer-specific accounts or paths. Longest matching
workspace prefix wins. An isolated `config_dir` is preferred and must contain
a regular mode-`0600` `hosts.yml` outside every git worktree. Without it,
delivery uses a just-in-time `gh auth switch` compatibility strategy and
must serialize GitHub writes for that host. Persist the complete array with:

```bash
<verified-python-argv> scripts/manage_github_identities.py --runtime codex configure \
  --routes-json '<validated JSON array>'
```

The isolated-directory checks require POSIX permission bits. On native Windows,
use a route without `config_dir` and native process-scoped credentials; do not
retry `chmod` or add a TH ACL manager. Preserve the existing account outside
the publication operation.

The helper rejects token-shaped input and stores only paths, hosts, and login
names. It preserves every unrelated native setting. Provisioning an isolated
directory with `GH_CONFIG_DIR=<dir> gh auth login` remains an operator action;
never read, print, copy, or store token bytes.

### Legacy cleanup

On explicit cleanup, remove unchanged legacy Team Harness roles with
`<verified-python-argv> scripts/retire_agents.py --scope global` if the
update in this invocation did not already do so. The helper leaves
customized roles and native configuration in place. On a separate request
to clean a previously configured project, use `--scope project` from
that project after checking the files are free to remove.
Use [reload](../reload/SKILL.md) for observed stale activation.

### Context7

Only for a Context7 request, preserve existing registrations and credentials.
For a new registration,
require `CONTEXT7_API_KEY` in the launch environment without printing it,
then run
`codex mcp add context7 --env DEFAULT_MINIMUM_TOKENS=10000 -- npx -y @upstash/context7-mcp@3.2.5`.
Team Harness setup never registers Memory or Context Harness servers.

Report only the requested change and any concrete activation or access failure.
