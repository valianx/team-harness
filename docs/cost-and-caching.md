# Cost and Caching — Operator Reference

Use this guide to understand context costs and the host's caching settings.

## How Claude Code caches

Caching is automatic, on by default, and requires no harness-side configuration. The cache key is built from the exact bytes of the rendered prompt up to each implicit `cache_control` breakpoint; a single byte change anywhere in the prefix produces a cold miss for everything after it. Claude Code builds the prefix in this order: tools (including tool definitions from MCP servers) then system prompt then project context then conversation.

**Invalidation events.** The following actions bust the relevant cache layer:

- `/model` or `/effort` change: full cache miss (the key is per-model, per-effort).
- Working-directory change: full cache miss (the system prompt embeds the working directory, platform, and shell).
- Tool-set change (MCP server connect or disconnect, permission denial of a whole tool): system-prompt layer miss.
- `/clear` or `/compact`: project-context layer miss (CLAUDE.md and auto-memory reload).
- Claude Code upgrade: system-prompt layer miss.

**CLAUDE.md mid-session:** editing CLAUDE.md during a session has no effect — Claude Code loaded the version at session start into the cached project-context layer. The edit neither applies nor invalidates the cache. New content loads on `/clear`, `/compact`, or restart.

**Batching agent edits per release (superseded — history kept for context, not the current model).** each distributed agent file (`agents/*.md`) that changes cold-invalidates that agent's cached prefix for every operator whose Claude Code session loaded it. team-harness previously deferred its own plugin-version bump to a separate release cut (`/th:release`), so feature PRs accumulated changes in `changelog.d/` without bumping the version and operators only paid one batch cache-cold-start per release instead of one per PR. That deferred model is **retired**: team-harness now bumps its own project version once per PR during implementation assembly, before Freeze (see the [working agreements](./working-agreements.md) and `agents/_shared/implementation-assembly.md`). The batching saving was real but modest, and the operator's workflow-cost judgment — the release-cut ceremony (a dedicated tool, a marker/trailer discriminator, a second review pass) cost more in process overhead than the batched cache-cold-start saved in per-session warm-up — is why it was superseded rather than kept as an opt-in.

**team-harness's own version sites (bumped per PR during implementation).** The current tree has five synchronized sites: `.claude-plugin/plugin.json` `"version"` field (canonical), `.claude-plugin/marketplace.json` `plugins[0].version` (NOT the schema/top-level `"version"` field, a different field that must never be touched), `plugins/team-harness/.codex-plugin/plugin.json`, `cmd/install/main.go`'s fallback `var version` literal, and the Pi root `package.json`. `AGENTS.md` is contributor guidance, not release metadata, and intentionally carries no mirrored version. The installer fallback and Pi package version are checked in CI and release validation. Repositories predating an optional version site retain historical compatibility until its path exists. `CHANGELOG.md` receives the `## [X.Y.Z] - YYYY-MM-DD` heading directly in that same PR before Freeze (`agents/_shared/implementation-assembly.md`). `changelog.d/` is batch/fallback-only here: use it only when a session intentionally groups changes before one cut, never as team-harness's normal per-PR publication path.

**Three cache layers:**

| Layer | Content | Stable or volatile |
|---|---|---|
| System prompt | Core instructions, tool definitions | Stable per session; busted by model/effort/tool-set change |
| Project context | CLAUDE.md (project + user), auto-memory | Stable per session; busted by `/clear`, `/compact`, restart |
| Conversation | Messages, responses, tool results, hook `additionalContext` | Volatile — changes every turn |

The `session-start.sh` hook injects config-driven text (orchestrator-disposition directive, language directive, workspace-mode directive) via `additionalContext`, which lands in the conversation layer and does not bust the stable layers above it.

## Subagents and cost

The principal keeps one working context. A separate agent can add independent
judgment or process disjoint inputs in parallel. Each dispatch adds instructions,
tool outputs and a result that the principal must interpret.

Delegate a focused question with an explicit scope. Link to inputs, return
findings and avoid copying logs into the plan. For a stalled task, compare the
latest evidence with the last attempt before retrying. A fresh session can
recover decisions and remaining work from the saved plan.

Measure quality, elapsed time and native token categories separately. The
[benchmark guide](benchmarks/README.md) explains comparable trials.

## Operator cost controls

These are environment variables set on the operator's machine before starting Claude Code. The harness documents them; it never sets them in any distributed file.

| Variable | Effect | Recommended for |
|---|---|---|
| `ENABLE_PROMPT_CACHING_1H` | Opt into the 1-hour cache write TTL | API-key, Bedrock, and Vertex operators (subscription operators get the 1-hour TTL automatically) |
| `DISABLE_PROMPT_CACHING` | Disable caching for all models | Debugging and cost-measurement baselines only |
| `DISABLE_PROMPT_CACHING_HAIKU` | Disable caching for Haiku models only | Per-model debugging |
| `DISABLE_PROMPT_CACHING_SONNET` | Disable caching for Sonnet models only | Per-model debugging |
| `DISABLE_PROMPT_CACHING_OPUS` | Disable caching for Opus models only | Per-model debugging |
| `DISABLE_PROMPT_CACHING_FABLE` | Disable caching for Fable models only | Per-model debugging |
| `FORCE_PROMPT_CACHING_5M` | Force the cheaper 5-minute write TTL regardless of auth method | Bursty or short-lived workloads where the 1-hour write cost exceeds the expected read savings |

**Observing cache performance.** Claude Code exposes per-session usage — including `cache_read_input_tokens` and `cache_creation_input_tokens` — through the statusline `current_usage` object documented under "Check cache performance" in the Claude Code prompt-caching docs. A statusline script can surface the cache-read ratio live. (The exact output of the `/cost` slash command is not documented; do not rely on it showing cache figures.) A `cache_read / total_input` ratio above roughly 60% indicates the stable prefix is being reused effectively.

## Pricing reference

Multipliers are relative to the base input token price for the same model. These values can change — verify current numbers at https://platform.claude.com/docs/en/about-claude/pricing before cost planning.

| Operation | Multiplier vs base input |
|---|---|
| 5-minute cache write | 1.25x |
| 1-hour cache write | 2.0x |
| Cache read (hit) | 0.10x |

**Break-even.** With the 5-minute TTL, two requests on the same prefix already pay off (1.25x write + 0.1x read = 1.35x, vs 2x uncached). The 1-hour TTL doubles the write cost, so it needs at least three reads to beat paying uncached — use it only when traffic has gaps the 5-minute window would drop.

**Minimum cacheable prefix.** Prompts below a model-dependent token threshold are not cached (no error — `cache_creation_input_tokens` is simply 0). Current minimums:

| Model | Minimum prefix |
|---|---|
| Opus 4.8 / 4.7 / 4.6 / 4.5, Haiku 4.5 | 4,096 tokens |
| Fable 5, Sonnet 4.6, Haiku 3.5 / 3 | 2,048 tokens |
| Sonnet 4.5 / 4.1 / 4 / 3.7 | 1,024 tokens |

Check the provider's current model-specific thresholds before estimating cache reuse.

## Historical measurement — CLAUDE.md density pass

This measurement used the repository's former root `CLAUDE.md`, loaded into
Claude Code's project-context cache layer on dispatch cold starts. The recorded
run loaded that file once per dispatch, while other large prompts
(`orchestrator.md`, `delivery.md`, `architect.md`) loaded once or twice per run.
This records Claude Code's native `CLAUDE.md` loading. [`AGENTS.md`](../AGENTS.md)
is the current contributor entry point; each host controls instruction loading
and caching. The historical token savings describe the recorded run.

| Metric | Before | After | Delta |
|---|---|---|---|
| `CLAUDE.md` size (`wc -c`) | 34,862 bytes (~8.5K tokens) | 34,413 bytes (~8.4K tokens) | −449 bytes (−1.3%) |
| Estimated per-run cost (measured against a ~39-dispatch full-lane run) | ~330K tokens | ~326.5K tokens | ~−3.5K tokens/run |

**Historical scope of the cut.** At the time of this measurement a fenced-surface guard snapshotted every control/gate/security-relevant block in the largest agent prompts and in `CLAUDE.md` by SHA-256, and density reduction was scoped to whatever survived outside it. **That guard has since been retired** with the rest of the prose-assertion corpus (README.md § "What gets a test"): a byte-exact snapshot of prose is the clearest case of a check that freezes wording instead of verifying behaviour. The then-fenced sections of `CLAUDE.md` — §5, §6.2, §6.4, §6.5, §6.6, §10, §15 — carried the highest floor-per-line density in the file and were excluded from that cut. Its reducible surface was what remained (§1-§4, §6.1, §7, §7b-§16 minus the fenced subsections), and most of that surface was already lean from prior slimming rounds (§6.3, §7b, §11, §13 were already one-line pointers; §2-§4 were golden-reference tables/trees). A small number of low-risk cuts were applied outside the fenced surface; no further cut was forced to hit a target size. That pass used a density standard evaluated per section rather than a byte-count target.

**Reproducing historical byte counts:** in a Git revision containing the former
root file, use `git show REVISION:CLAUDE.md | wc -c`, replacing `REVISION` with
the commit reference. Those counts describe the historical file. For a current
instruction-density pass, compare
`wc -c AGENTS.md` before and after the edit, review the changed rules, and run
the checks required by [`AGENTS.md`](../AGENTS.md#validation-and-delivery).

## Measured reductions — implementer context budget

The implementer combines a cold agent prompt with task-specific workspace and repository reads. Its density pass preserves the control-bearing scope, commit, constraint, sketch, and status contracts while moving stack-specific facts behind an on-demand reference.

| Metric | Before | After | Delta |
|---|---:|---:|---:|
| `references/implementer.md` size | 43,959 bytes | 14,832 bytes | −29,127 bytes (−66.3%) |
| `references/implementer.md` words | 6,576 | 2,105 | −4,471 words (−68.0%) |
| Stack guardrails | included on every dispatch | 1,455-byte conditional reference | removed from unrelated stacks |

The larger dynamic saving comes from knowledge loading. `docs/knowledge.md` was previously a mandatory full read (154,506 bytes at measurement time). The implementer now consumes the task-scoped `00-knowledge-context.md` when present or at most three grep-selected entries / 80 lines. Exact token savings vary by task and cache state, so this table reports bytes rather than fabricating a token total.

The behavioral budget is equally important: successful tool work is silent, each input is read once, analogous-code discovery stops at two examples per changed concern, and Context7 is limited to changed third-party API surfaces.

## Known issue — TTL regression

Claude Code issue 46829 (https://github.com/anthropics/claude-code/issues/46829) documents a regression in which the default cache TTL silently dropped from 1 hour to 5 minutes for a period in early 2026, inflating cache-creation cost by roughly 20–32% on subscription plans. The issue was closed as "not planned." Periodically confirm the `cache_read_input_tokens` ratio (via the statusline `current_usage` object) is consistent with expected behavior; a sudden drop in hit rate can indicate a TTL regression of this kind.

## Sources

- Claude Code prompt caching: https://code.claude.com/docs/en/prompt-caching
- Claude Code subagents: https://code.claude.com/docs/en/sub-agents
- Claude Code memory (CLAUDE.md load order): https://code.claude.com/docs/en/memory
- Anthropic prompt caching (mechanics, minimum prefixes): https://platform.claude.com/docs/en/build-with-claude/prompt-caching
- Anthropic pricing (multipliers): https://platform.claude.com/docs/en/about-claude/pricing
- TTL regression report: https://github.com/anthropics/claude-code/issues/46829
