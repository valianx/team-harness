# Simplify Team Harness after v4

Start with [review-pr](../../skills/review-pr/SKILL.md). Make ordinary reviews
possible with one chat, Git, GitHub and a short Markdown guide. Keep a helper
only when it solves a concrete problem more reliably than those tools.
The [v4 design](direct-development.md) and its tests are open to revision.

## First PR — simplify review-pr

1. Fetch the source branch from origin and confirm its latest SHA matches the
   PR head. For forks, use the PR head ref. Read the merge-base diff at that SHA.
   Preserve local edits. Use a separate checkout only when needed for testing.
2. Use the [checklist](../../skills/review-pr/references/checks.md) in this chat.
   Check behavior, acceptance and relevant risks. Run suitable tests when safe.
   Challenge each blocker once and combine duplicate findings.
3. Return the reviewed SHA, findings, suggested fixes, checks and gaps. A missing
   tool or pending CI should leave a useful review. Save Markdown only on request.
4. Publish only when authorized. Refresh the head before posting. If it changed,
   review the affected delta or state what remains unchecked. Keep the reviewed
   commit explicit. Check for an existing post before retrying an uncertain write.

Remove mandatory snapshots, ownership tokens, context hashes, ledgers and
intermediate reports from the normal path. Delete unused helpers and their
exclusive tests together. Check callers first, especially saved drafts, external
evidence and publication options. Preserve existing drafts and explain any
incompatible changes. Avoid building another state manager.

**How to tell it worked** — Review a known change from a fresh chat without
a saved workspace. Confirm the correct commit and recover the known findings.
Try a stale local branch and a PR that advances. The review should continue
without losing local edits, repeating the full review or posting twice.
Compare required steps and files with v4. Stop simplifying if quality suffers.

## Next priorities

| Area | Work to consider |
| --- | --- |
| Security | Trace each control to a current consumer. Remove obsolete hook lists and the fixed secret-pattern count. Check that real credential leaks and unintended file writes are still caught. Investigate why the scanner warns on all six shipped hook commands. |
| Tests | Let harmless wording changes and internal refactors pass. Retire word ceilings, phrase bans and source searches where a behavior test already covers the risk. Keep useful writing advice optional. |
| CI | Compare duplicate Codex, reference and prose checks. Run equivalent checks once. Keep distinct platform coverage. |
| Other skills | Apply useful lessons to PR creation, local verification and workspace recovery. Prefer native tools, one maintained source and independent client installations. Leave working flows alone unless there is a concrete problem. |

Use small PRs. Update the relevant documentation, tests and client packages
alongside each change. Judge each removal by the user-visible consequence.
A smaller test count or fewer lines alone cannot demonstrate an improvement.
