# Installation guide

## Codex beta (POSIX only)

Install from the repository marketplace:

```text
codex plugin marketplace add valianx/team-harness
codex plugin add team-harness@team-harness
```

Optionally use `$team-harness:setup` for preferences and `reload` to check activation. See the [Codex runtime guide](./codex-runtime.md) for upgrades and removal.

Detailed installation reference. For the **canonical install**, see the [README](../README.md#install).

---

## Plugin install (canonical)

The Claude Code plugin is the canonical install path. Run the following two commands inside Claude Code:

```
/plugin marketplace add valianx/team-harness
/plugin install th
```

## Configuration on demand

Use any discovered skill immediately. If needed, tell the agent what to change
in your own words. The [shared guide](../skills/setup/optional.md) applies to
Claude Code (`/th:setup`), Codex (`$team-harness:setup`), OpenCode (its native
setup skill) and Pi (`/skill:th-setup`). A bare setup request explains defaults
without probing tools or writing settings. Use `setup status` for diagnostics.

For example, ask “Use Spanish for replies” or “Save new work in my Obsidian
vault”. The agent asks only for missing details of the selected preference.

---

## Native-runtime installer (contributors / offline / CI)

The Go binary installs OpenCode skills and references. Use the native plugin for Codex. The legacy Codex installer path is for cleaning up earlier installations.

Examples:

```text
install apply --runtime opencode --scope global
install update --runtime opencode --scope global --non-interactive
```

See [`bin/README.md`](../bin/README.md) for bootstrap details. Native host
activation determines whether a reload or reconnect is needed.

---

### Native-runtime configuration

OpenCode installs the guide and skills without a form or dependency probes.
Existing preferences and registrations survive reinstallation. Starting in 4.3,
exporting `MEMORY_MCP_URL` or `CONTEXT7_API_KEY` alone no longer registers a
server. To opt in, ask the agent to configure the integration or run the
verified binary in the same installation scope with the selected flag:

```sh
install apply --runtime opencode --context7
install apply --runtime opencode --memory-url "$MEMORY_MCP_URL"
```

Use a credential-free endpoint. OpenCode resolves `CONTEXT7_API_KEY` and
`MEMORY_MCP_BEARER` from the runtime environment. Existing entries are preserved.

---

### Native model selection

Choose the chat model and reasoning effort with the active runtime's native controls.
Team Harness leaves provider settings and model preferences under client control. See [Codex model selection](./codex-runtime.md#native-models-and-optional-review).

### Non-interactive install (CI / scripts)

Pass the native subcommand and runtime explicitly. The binary keeps native
configuration separate and does not require Memory or Context Harness values.

```bash
install apply --runtime opencode --scope global
```

`CONTEXT7_API_KEY` is read only when Context7 is explicitly configured by the
native runtime. Existing MCP registrations, credentials, and permission
settings are preserved.

---

## From source (contributors)

```bash
git clone https://github.com/valianx/team-harness.git
cd team-harness
go run ./cmd/install apply --runtime opencode --scope global
```

`go run ./cmd/install` builds from local source. With no subcommand it prints
the native Claude marketplace path; pass `apply`, `plan`, `update`, or
`uninstall` with `--runtime opencode|codex` for a native engine. The
`//go:embed` directive snapshots `references/`, `skills/`, and `hooks/` at compile
time, including shared resources from canonical skills, so a clean checkout builds
a self-contained binary. The bootstrap scripts
always download the released binary — they do not use the local clone.

---

## Optional scaffolds (post-install)

After installing, two optional scaffolds are available via `/th:bootstrap`:

- `/th:bootstrap --scaffold-rereview-workflow` — adds `.github/workflows/team-harness-rereview.yml` to the consumer repo. The workflow posts a PR comment when new commits arrive on a PR that already has a team-harness review, nudging the operator to re-run `/review-pr`. On private repos, each run consumes ~1 GitHub Actions minute.
- `/th:bootstrap --scaffold-review-policy` adds a starter `.team-harness/review-policy.md`.
  The current chat agent reads the policy from the PR base commit.
  A fenced YAML block may set `verification: blocking-only | all | off` (default `blocking-only`)
  and `max_suggestions: <n>` (default `5`). The same agent checks selected claims against the code.

## Implementing fixes and features

After install, the native general agent discovers TH skills and coordinates the workflow you select. Use `plan` to sequence agreed work or `implement` for a clear task. The user can explicitly choose `analyze` in chat to investigate scope and evidence. The agent does not select it automatically, and an analysis-only request ends with the findings.

```
/th:plan fix the pagination bug in the users list
/th:plan add an export-to-CSV feature to the invoices page
/th:implement refactor the auth middleware to use the new JWT library
```

**Slash-command shortcuts** select an explicit coordinator flow:

| Command | Equivalent to |
|---|---|
| `/issue #N` | Starts from the fetched GitHub issue body |
| `/design <feature>` | Routes to design direct mode |
| `/deliver` | Routes to delivery direct mode |
| `/recover <feature>` | Resumes work from a saved context |

The current chat reads the selected skill and any specialist guides it needs. Native delegation is optional.

---

## Updating

**Plugin (canonical):** run `/th:update` inside Claude Code. A `th` update is three steps — the skill does two, the operator does one:

1. **Refresh the catalog** — `claude plugin marketplace update team-harness-marketplace` (updates marketplace metadata; downloads nothing).
2. **Download the new version** — `claude plugin update th@team-harness-marketplace` (fetches the new version into the plugin cache).
3. **Activate** — `/reload-plugins` to load the downloaded version. Reconnect only when the host reports that reload cannot activate it.

`/th:update` performs steps 1 and 2 from Bash, then re-syncs the managed general-agent and voice blocks in `~/.claude/CLAUDE.md`. It no longer copies a replacement output style; existing selections follow [the bounded migration](./dev-mode.md#retire-an-existing-developer-mode-selection). Step 3 is operator-driven — the skill cannot reload the session. Running `/th:update` every release keeps both the cache and the fixed-path artifacts aligned; re-running `/th:setup` is **not** part of the update flow. For the full mental model — division of labour, the cache-vs-fixed-path propagation model, and the self-healing property — see [`setup-update-model.md`](./setup-update-model.md).

**Native-runtime binary:** run an explicit `update` for the selected engine. Existing native settings and MCP registrations remain operator-owned.

```bash
install update --runtime opencode --scope global --non-interactive
```

---

## Requirements and read-only status

Start with the selected native host and minimum TH package, reuse a healthy installation,
then configure only chosen optional capabilities. The shared
[requirements catalog](../skills/setup/scripts/setup_requirements.json) identifies prerequisites by operation.

- Claude Code uses its marketplace plugin; Node enables its context/observation hooks.
- Codex uses its native plugin and bundled setup helpers; the settings helper requires Python 3.11+, not the Go installer.
- OpenCode's published installer places assets without a Python or Go toolchain requirement.
- Pi uses its native package lifecycle and [documented Pi/Node minimum](./pi-runtime.md#install-and-maintain), without Python or Go for basic installation.

Request `setup status` through the active host's setup skill for CLI/version, TH package,
configuration health and separate activation evidence. `status --all` explicitly inventories
the other supported hosts without installing or configuring them. Installed files and prior receipts do not prove live activation.
The optional status helper needs Python 3.8+; setup verifies `python3`/`python` or Windows
`py -3`/`python`/`python3` using bounded literal argv. If none works, native inspection continues
with a partial helper diagnostic and recovery, preserving the installation.

GitHub CLI, Context7, Obsidian, native Space access and workflow providers are optional unless the selected capability needs them.
Keep existing preferences, models, permissions and Space bindings; unavailable Space access does not select another context home.
