# Direct development with native agents

Maintainers can use this plan to move all four clients to one principal agent while preserving independent review and verifiable delivery.

For the subsequent change from private snapshots to remote commit review, see
[review-pr](../../skills/review-pr/SKILL.md).

## Target behavior

Start with the objective, constraints and observable acceptance checks. For a small fix, implement directly. For a design decision or a long task, use one Markdown plan in the existing workspace. Keep decisions, remaining work and links to evidence there. A fresh session should recover the next action without replaying logs.

The principal implements, tests and inspects the change. Delegate a bounded question when independent judgment or parallel work justifies it. Return findings and evidence references. Reuse unchanged checks. After a failure, retry only with a concrete correction or new evidence. Report a genuine blocker if progress stops.

For development in this repository, finish with a PR unless the operator requests another endpoint. Respect the consumer's chosen endpoint elsewhere. Preserve native permissions and explicit publication scope.

## Work and acceptance checks

1. Inventory the 3.60.6 baseline at `887f1202`. Identify live consumers of helpers, generated projections, specialist roles and existing product requirements. Keep consumer-owned files and unrelated installations intact.
2. Move shared code to its surviving owners before retiring the Pipeline entry point, exclusive roles, state transitions and obsolete tests. Prove that identity checks, bounded commands, review scope and independent review still work.
3. Keep useful task planning in `plan` and offer `analyze` only when explicitly selected by the user. Retire the separate specification workflow and its provisioning, validation and archive machinery. Preserve applicable product requirements in maintained documentation and tests. Leave external projects' specifications alone.
4. Align setup, resume, contribution guides and generated packages. Check independent installation and update paths for Claude Code, Codex, OpenCode and Pi. Verify stale managed assets disappear without deleting user assets.
5. Replace the five PR review roles with a [single review guide](../../skills/review-pr/references/checks.md). Retain the frozen snapshot, explicit focuses, acceptance checks, optional external evidence, challenge of blockers and approval-bound publication. Prove review works with no specialist installed. A same-agent check cannot count as an independent opinion.
6. Compare a small fix, a feature with a saved plan and a sensitive change with independent local review. Check for missing requirements, duplicate work, publication without authorization and retries without progress. Run the maintained suite and inspect the generated diff before opening the PR.

## Measurement and rollback

Report changes to canonical code separately from tests, documentation and packaged copies. Count required handoffs and repeated checks. A live comparison requires a separate trial limit, matched tasks, models and effort. Record quality, elapsed time, native token categories and failures. A smaller repository alone proves no runtime savings.

If a client loses a supported capability, restore its previous package and revert the affected change with its generated outputs. Keep saved plans and old evidence readable. Recover historical implementation details from Git.

## Migration result

The canonical skill scripts fall from 14,466 to 12,201 physical lines using
the [baseline method](../benchmarks/behavior-baseline.md). Nine helpers still
serve clients and move with their consumers. The standalone Codex usage
collector remains a repository benchmark tool. See [retained requirements](../requirements/README.md)
for the disposition of the 54 original topics.

The default path requires zero specialist handoffs. Use `verify` for independent
review. Its optional `--criteria` argument accepts a tracked Markdown file from
the reviewed commit. Keep private workspace plans outside the repository.

## Follow-up

Evaluate BMAD, TEA and Superpowers individually for unique outcomes, overlap and context cost. Keep optional integrations available while assessing them. Removing unrelated methods or altering host permissions is outside this migration.
