# OpenCode Installer Reference

Contributor reference for shipped OpenCode projection, ownership and authoring contracts. See the [runtime lifecycle](./lifecycle.md) for installation and release behavior.

## Shipped mechanisms

| Item | Mechanism | Status | Notes |
|------|-----------|--------|-------|
| 1 | Agent projection | **BUILT** | Canonical agent bodies receive the OpenCode name/mode delta at install time. General per-agent permissions are omitted; the local inline reviewer receives a deny-by-default read/glob/grep map. |
| 2 | Two-layer install manifest + managed-ownership state | **BUILT** | `ComputePlan`/`ApplyPlan`/`appendLedger`/`readLedger` implement the plan/apply/ledger contract in `cmd/install/plan.go`, `apply.go`, `ledger.go`. All SEC-04/05/06 guards enforced. |
| 3 | Single data-home resolver | **BUILT** | `ResolveDataHome()` in `cmd/install/datahome.go` implements the five-branch resolution order with full SEC-01/02/03/08 enforcement. |
| 4 | Updater (`install update`) | **BUILT** | `cmd/install/update.go` + `bin/update-opencode.{sh,ps1}`. Three-state version-delta (update-available / already-current / installed-ahead). `ComputePlan` diff preview, interactive `[Y/n]` confirm (operator "n" → zero writes), `ApplyPlan` apply, managed-key-only config bump (`refreshManagedConfigKeys`), restart-to-activate honesty block. `dist/VERSION` release asset for cheap pre-check. |

## Security enforcement (current code)

All SEC-01..08 guards referenced in the original design are enforced in the production codebase:

| Guard | Enforcement point | File |
|-------|-------------------|------|
| SEC-01 / SEC-02 / SEC-03 / SEC-08 | Data-home resolver security pipeline | `cmd/install/datahome.go` `secureAndVerify()` |
| SEC-01 / SEC-DR-3 | Hardened write path (O_NOFOLLOW leaf, per-segment lstat reject) | `cmd/install/hardened_write.go` `hardenedWriteFile()` |
| SEC-04 | Secret-scan before every ledger write | `cmd/install/ledger.go` `appendLedger()` |
| SEC-05 | Structural gate on ledger ownership tags | `cmd/install/ledger.go` `validateOwnershipTags()` |
| SEC-06 | Fail-closed malformed-line parsing in ledger read | `cmd/install/ledger.go` `readLedger()` |
| SEC-OC-R4 | Managed-key-only overwrite (never trust forged `installed_version`) | `cmd/install/opencode_config.go` `writeOpencodeTeamHarnessConfig()`, `refreshManagedConfigKeys()` |
| SEC-DR-6 | Operator-disabled MCP servers never re-enabled | `cmd/install/opencode_json.go` `registerOpencodeMCP()` |
| SEC-DR-7 | Non-interactive flag closes "TTY present, no human" hang | `cmd/install/dispatch.go` `nonInteractiveFlag` |

## Agent and skill projection

`opencodeRuntimeTransform` in `cmd/install/transform.go` applies native agent
frontmatter. `tools/codex-runtime/sync-skills.mjs` generates skill adapters and
projects canonical resources for the installer. The manual setup adapter
uses the same resource index as generated skills. Each alias preserves the
installed path while reading the canonical file under `skills/`. The Go
installer embeds only OpenCode commands, skills and the index from
`installer-assets/`. Pi reads its own package directly.

## Item 2 — Two-layer install manifest + managed-ownership state

`plan` previews the install diff, `apply` writes selected assets, and `uninstall`
uses the ownership ledger. `update` reports the version delta, previews the diff
and refreshes managed metadata. The implementation lives in `cmd/install/`.

**Ownership invariants (enforced in code):**
- A key/file is harness-owned iff it appears in a well-formed component ledger entry (`readLedger` → `latestOwnership`). Everything else is operator-owned.
- `uninstall` removes exactly the union of `owns.files` and `owns.configKeys` for the targeted components, and nothing else.
- `update` bumps only `installed_version`/`updated_at`/`format_version` in `.team-harness.json`; all other operator keys survive byte-for-byte (SEC-OC-R4 via `refreshManagedConfigKeys`).

### Security contract the build MUST satisfy (enforced in production)

- **SEC-04** — Secret-scan before every `appendLedger` call.
- **SEC-05** — Ledger records key NAMES only; `{config_root}`-templated placeholders for paths; no secret values.
- **SEC-06** — Fail-closed on malformed ledger lines; `ToRemove` derives only from well-formed entries.

---

## Item 3 — Single data-home resolver

**Status: BUILT.** `ResolveDataHome()` in `cmd/install/datahome.go` implements the five-branch resolution order with full SEC-01/02/03/08 enforcement. The resolver is memoized, cross-platform (Windows/macOS/Linux), and unit-tested (`cmd/install/datahome_test.go`, `datahome_unix_test.go`, `datahome_windows_test.go`).

**Resolution order (first match wins):** `TEAM_HARNESS_DATA_HOME` env var → `TH_DATA_HOME` env var → runtime-native config root (opencode: `XDG_CONFIG_HOME/opencode` or `~/.config/opencode`) → OS default → `~/.team-harness` fallback.

### Security contract the build MUST satisfy (enforced in production)

- **SEC-01 / SEC-02 / SEC-03 / SEC-08** — `secureAndVerify()` in `datahome.go`: per-segment `lstat` walk rejects symlinks and reparse points before resolving each directory segment; final path containment check (`isDescendantOf`); single-expansion `os.ExpandEnv` (no double-expansion, SEC-08); result pinned before any I/O uses it.
- **SEC-DR-3** — Hardened write path for all files placed under the data-home root: `O_NOFOLLOW` on the leaf open (`hardenedWriteFile` in `hardened_write_unix.go`), per-segment `mkdir` (not recursive `MkdirAll`).

---

## Cross-Harness Compatibility Matrix

| Asset | Target harness native format | Reads CC files directly? | Transform cost |
|---|---|---|---|
| **Skills** (`SKILL.md`) | Native adapter plus canonical workflow and resources | Shared sources are projected at packaging/install time | Generated adapter |
| **Rules / context** (`CLAUDE.md`) | `AGENTS.md` (cross-tool standard) | **Yes** — falls back to `CLAUDE.md` when no `AGENTS.md` exists | **Near-zero** — optionally add `AGENTS.md` as an entry point |
| **Agents** (`.md` + frontmatter) | Same Markdown + frontmatter; CC-compatible agent directories are partially read | Partially — structure matches, but `permission`/`model`/`mode` fields differ | **Light** — omit general permission/model fields, emit explicit `mode`, and project an exact read-only permission map for the local inline reviewer; built in `opencodeRuntimeTransform` |
| **Commands** (`.md`) | Markdown + frontmatter in `.opencode/commands/`; `$ARGUMENTS` placeholder | Shared placeholder, native file location | Frontmatter delta + path relocation |
| **Hooks** | Native OpenCode permissions and approvals | **No** | **None** — Team Harness does not install a parallel OpenCode hook plugin |

---

## Cross-Harness Authoring Mandate

Every new distributed implementation must be authorable for both Claude Code and opencode, at the cost the matrix assigns to its asset type:

- **Skills and rules** use canonical sources and generated native adapters.
- **Agents and commands** are authored against the canonical frontmatter. The emit-time frontmatter delta is applied by `opencodeRuntimeTransform` at install time — not hand-duplicated into a per-harness copy.
- **Hooks are a Claude Code runtime surface.** OpenCode relies on its native permission and approval model rather than duplicating those controls in a Team Harness plugin.

### Actionable now (enforceable as review discipline)

- Author skills in their existing `SKILL.md` format with cross-harness-compatible frontmatter.
- Author shared contributor rules in `AGENTS.md`; keep rule content free of CC-specific invocation syntax.
- Keep agent and command bodies free of runtime-specific frontmatter values.
- **Author all new hooks in TypeScript/JavaScript, not Bash.** Decision A is closed.

### Honest enforceability statement

The mandate is binding as authoring and review discipline. OpenCode installation and projection are verified by `go test ./cmd/install/`; Team Harness does not claim dual-runtime hook execution.
