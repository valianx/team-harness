# Opencode Migration Guide

> **Current status:** agents, skills, commands, and context are projected to OpenCode. Team Harness hooks remain on the Claude Code runtime only; OpenCode uses its native permissions and approval flow instead of a duplicate Team Harness plugin layer.

---

## Per-asset-type migration process

### Skills

**No content migration required.** The Go installer projects each `SKILL.md`
directory into `.opencode/skills/`; the adapter preserves the canonical skill
body and native argument contract.

### Rules / context (`AGENTS.md`)

**No migration step required.** The OpenCode adapter passes `runtime: opencode`
to `init-project`, which writes `AGENTS.md` as the native project instruction
file. `CLAUDE.md` is created only when the operator explicitly requests a
Claude compatibility file. Codex uses the same `AGENTS.md` target through its
own adapter.

### Agents and commands

**Emit-time frontmatter delta.** `opencodeRuntimeTransform` in `cmd/install/transform.go` projects canonical agent and command frontmatter during installation. The transform covers:

- **Tool permissions:** omitted from general installed agents and commands so the host's native policy remains authoritative. `reviewer`, `pr-review-qa`, `pr-review-security`, and `reviewer-consolidator` instead receive `"*": deny` plus read/glob/grep allows.
- **Mode:** add explicit `mode` field if absent.
- **Argument placeholder:** `$ARGUMENTS` is the canonical placeholder on both harnesses (verified against live Claude Code and opencode docs). The transform is **identity** — no rewrite is needed. (A prior draft of this guide listed `{input}` → `$ARGUMENTS`, but `{input}` is not a token in either live harness.)
- **Relocation:** agent files → `.opencode/agents/`; command files → `.opencode/commands/`.

This transform is deterministic and idempotent. General permission and model fields are omitted so OpenCode inherits host policy and model selection; the closed PR-agent exception projects a deny-by-default read-only map. The canonical body remains in `agents/` unchanged; the projected copy lands in the target harness directory. Host overrides remain outside the guarantee of the emitted artifact.

### Hooks

**Not projected.** The OpenCode installer does not emit files under `.opencode/plugins/`. Existing TypeScript bodies remain available to Claude Code and for historical regression coverage, but are not an OpenCode runtime dependency.

OpenCode intentionally uses its native permission and approval system instead of a translated Team Harness hook layer. Claude Code remains the only runtime that installs the TypeScript guard hooks.

---

## Installation / distribution on opencode

### An installer is mandatory

An installer script is **mandatory** for the target second harness. There is no plugin marketplace equivalent to Claude Code's `/plugin marketplace add` → `/plugin install th` flow. The canonical CC distribution path does not reach the target harness at all. Converted assets must be physically placed into the target harness's config locations and its config file must be merged — which is exactly what an installer does.

### Asset-placement map

The following table shows where each converted asset type lands after migration:

| Asset type | Target location |
|---|---|
| Agents | `.opencode/agents/` (or registered as entries in `opencode.json`) |
| Agent reference documents (`agents/ref-*.md`, `agents/_shared/`, `agents/testing-refs/`, `agents/review-lenses/`, `agents/gcp-infra-refs/`) | `.opencode/th-references/agents/` — deliberately OUTSIDE `.opencode/agents/`, which auto-registers every `.md` as a dispatchable agent by filename |
| Commands | `.opencode/commands/` |
| Skills | `.opencode/skills/` |
| Rules | `AGENTS.md` (native OpenCode instruction file); `CLAUDE.md` only for explicit Claude compatibility |
| Hooks | Not installed; OpenCode uses native permissions and approvals |
| Config | Merged into `opencode.json` |

### Installer mechanism

The Go installer uses a two-layer manifest and ownership ledger with separate
`plan`, `apply`, `update` and `uninstall` operations. See the
[installer reference](./opencode-distribution-roadmap.md) for its ownership and
data-home contracts.

### Uninstall

A clean uninstall is scoped by the **Item 2 ownership ledger** — the uninstall command removes only harness-owned keys and files (those recorded in `{config_root}`-templated paths and `opencode.json` keys the manifest recorded at install time), never operator config. The full ledger contract is specified in `docs/opencode-distribution-roadmap.md` § Item 2; it is not re-specified here.

### Contrast with Claude Code

In Claude Code, the canonical distribution path is the plugin marketplace: `/plugin marketplace add valianx/team-harness` → `/plugin install th`. No installer script is needed by the operator. In the target harness, there is no equivalent marketplace. The installer/script is the mandatory and only distribution path. This asymmetry is not an oversight — it reflects the difference in the two harnesses' distribution models.

### Scope of this section

This section documents the shipped OpenCode installer and distribution path.
