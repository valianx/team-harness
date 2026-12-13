---
name: create-pr
description: Prepare, publish or resume a pull request for completed repository work. Use for requests to create, open, update or publish a PR. Existing PR review, review comments and merge-only work have separate workflows.
---

Analyze `$ARGUMENTS` by the requested action before extracting any PR number or URL. A number
or URL identifies the target; it does not choose the workflow. Route a request to review an
existing PR to `review-pr`, a request to evaluate or apply its comments to `apply-review`, and a
merge-only request to the repository's merge flow. Enter this skill only for preparing or
publishing a PR from completed repository work.

Use this skill when an agreed PR endpoint reaches candidate preparation or the
operator requests a PR directly. Main reuses the current evidence and
authorization and uses the active runtime's native tools. Push, PR, merge and
issue-closing actions each retain their existing scope.

## Checkpoint 1: prepare the candidate

This is candidate assembly within [the shared development phases](../spec/references/development-phases.md).
Recover the existing plan, selected capabilities and exact evidence links. Resolve
missing relevant validation within the authorized scope; do not restart completed
stages, relabel stale receipts or treat pending accepted review as declined.
Preparation may occur during Validation; outward publication follows it.

Before final review or publication authorization, resolve the exact repository, working branch,
base, candidate head, and intended PR scope. Respect repository instructions, project
branch conventions, PR templates, commit conventions, and native permissions.
Read those conventions while planning validation, not after declaring PR readiness:
include required release metadata, generated copies and supported test environments
in candidate preparation. Reuse a version bump already included in this PR.
Local completion may precede PR preparation; report that distinction explicitly.

Before committing, resolve native Git authorship and the required commit format.
Reuse a configured or already established author; do not invent one from an
unrelated commit or change global settings to repair a local gap.

- Inspect the full base-to-candidate diff and worktree status. Preserve unrelated
  tracked or untracked changes; do not stage, discard, or fold them into the PR.
- Keep maintained tests, tools, fixtures, and required shipped generated outputs that
  belong to the candidate. Main retains narrative in the bound context; place logs,
  scratch and captures in declared real local operational storage, outside commits.
  Apply [workspace's artifact guidance](../workspace/SKILL.md#keep-context-useful)
  in every consumer repository, including provider-generated work files and local
  installations. A necessary durable project artifact may remain; explain its role
  rather than treating every generated or Markdown file as disposable.
- Reuse verification that still applies to this exact candidate and scope. Run the
  selected required checks when needed, and report omitted checks, their reasons, and
  unknown counts honestly. Unrelated optional skips do not erase sufficient evidence.
- Confirm applicable repository-owned requirements and delivery checks. Link
  completed provider assessments when they still apply.
- When independent author review applies, follow
  [author review](../spec/references/author-review.md). Honor explicit
  review-before-publication instructions and keep each result and correction
  tied to its candidate.
- Keep the draft body in declared local operational storage when a file is needed.

Prepare the title, body, issue references, and any required metadata from the repository
template and approved scope. Use closing keywords only for issues fully resolved by the
candidate; reference a partially resolved issue without auto-closing it. Keep the
candidate reviewable and report the files inspected, prepared, or retained with the
rationale for any scope decision.

End every prepared or published PR body with one localized human verification flag:
`Human verification required: true` / `Human verification required: false` in English,
or `Verificación humana requerida: true` / `Verificación humana requerida: false` in Spanish.
Main uses `false` when no necessary human check remains; automated validation and
advisory agent reviews can provide sufficient evidence. Use `true` only for a concrete remaining
check that needs a person; identify that check above the footer. Technical risk, pending
CI or an omitted automated check alone does not establish that need. Report actual risk
and validation limits in the body and preserve existing completion conditions.
Refresh the flag when the candidate or evidence changes. Keep template content above
it; the footer contains only the flag. It adds no approval step or publication/merge authority.

Use the [delivery guide](../../references/delivery.md) for release material.
Carry out authorized Git writes and publication through the native client.

## Checkpoint 2: publish or resume

Recover the GitHub identity already established for this repository/effort and
resolve any configured route through the installed [setup](../setup/SKILL.md)
GitHub identity helper for the active runtime. A temporary worktree path or the
globally active account does not override retained repository identity. Verify
the selected account and target access before the first write, using native
credential facilities and the existing isolated route or supported process scope.
Keep credentials out of output, files and PR bodies; preserve unrelated account
settings. If identity is genuinely unresolved, ask only for that missing choice.

Publication reuses the completed preparation and its existing authorization. Revalidate
the exact repository, base, head commit/tree, branch, worktree, body bytes, and applicable
candidate review or authorization evidence before an outward write. An ordinary in-scope repair
may advance the head or revise its body after this diff check while reusing existing
authority; ask only for a decision when scope, acceptance, security authority, or another
real prerequisite is new. Distinguish the reviewed and corrected candidates
and renew evidence affected by a repair.

Publish the prepared candidate once applicable completion and author-review
conditions are satisfied. If preparation changes the candidate, verify the changed
surface before the outward write. A native permission prompt remains a technical
boundary; it is not silently answered by this skill.

Make the operation idempotent: first inspect for a PR in the exact repository with the
exact head and base. If a network or transport result is uncertain, inspect that exact
state before retrying; never replay an unknown outward write blindly. Preserve an open
ready-for-review PR and surface a merged or closed stale branch according to the delivery
contract.

When `gh` is used, pass explicit `--repo`, `--base`, `--head`, and `--body-file` values
whenever available, and include only flags supported by the installed command. Use a
local temporary body file when needed. Do not fabricate flags or use
`gh pr create --dry-run` as a preview because it may push or otherwise change state.
Reuse the repository's sanctioned fallback when `gh` is unavailable. If push succeeds
but PR creation fails, report the pending PR state and do not push again.

Finish with a concise PR URL and state, plus validation limitations or a precise pending
reason. Do not wait for CI or merge, and do not auto-publish review comments.
