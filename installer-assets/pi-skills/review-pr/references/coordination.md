# Coverage and evidence in the current chat

## Select checks

Start with general correctness, regression risk and cross-component interactions.
Map each requested focus to paths and consumers. Include QA when captured acceptance
criteria exist and executable behavior changes. Add a focused check for a concrete
dependency or risk. Use the same context throughout. PR size alone does not add work.

For a security recommendation, use the bundled helper with captured inputs.
Append `--explicit-security` for an explicit request and `--tier 4` when supplied.

```bash
python3 "$REVIEW_CONTEXT_HELPER" select-security --changed-files "$FILES" --diff "$DIFF"
```

A recommendation is advisory. Honor requested security coverage even if the
selector is unavailable. An indeterminate signal establishes neither safety nor
a defect. Treat NUL-bearing text or an inconsistent empty diff as an invalid capture.

## Inspect the snapshot

Follow the [snapshot guidance](snapshot.md) for integrity and the last freshness
check before inspection. Bind evidence to repository, PR, head, base, merge base,
`technical_hash` and `context_hash`. Keep revisions and conversations distinct.
Use the [checks guide](checks.md) on the changed surface and dependencies. Read
the relevant hunks once and expand only to resolve an unanswered question.

Only read verified regular non-symlink leaves under the captured worktree and
owned artifacts. A workspace directory does not expand the manifest allowlist.
Use the diff for deleted files. Never infer read paths from instruction metadata.
Keep technical inspection read-only. Use approved helpers for artifact writes
and isolated probes. Preserve native permission boundaries.

Finish the initial assessment before incorporating scanner candidates. For selected
external methods follow [external evidence](external-evidence.md). Check raw reports,
scope, hashes and captured base before accepting a PR-caused issue. Record skipped
scope explicitly. Retain validated evidence coordinates without copying tool output
into the conversation.

## Keep one source and reconcile each claim

Write through the owned artifact helpers under `$ARTIFACTS`:

- `pr-review-draft.md` and `pr-review-draft-inline.json` retain the initial body and
  inline candidates. Use an empty JSON array if none. Keep these separate from edits.
- `pr-review-ledger.json` retains the captured identity, source paths and hashes,
  completed, limited and absent checks, including zero findings, and dispositions.
  For each issue record the original claim, location, evidence, public channel and
  final claim or reason. Use `preserved`, `deduplicated`, `demoted`, `dropped` or
  `unresolved`. Link duplicates to the surviving claim. Do not treat speculation as
  a blocker. Keep actionable cross-file issues in the body.
- [Verification](verification.md) preserves its own input and assessments.
  `pr-review-final.md` and `pr-review-inline.json` contain the reconciled result.
  Check counts against the ledger before preview. Keep every supported blocker.

Repeat snapshot integrity checks and refresh the separate latest observation
after inspection. Never reset an integrity baseline to excuse changed bytes.
An unreadable required capture, corrupt identity or missing trustworthy general
assessment requires recovery before preview. Missing optional evidence limits
only its recorded scope. A missing required check forces `COMMENT`.

For conversation drift, inspect relevant replies or resolved discussions.
For code drift, compare affected claims against the changed surface. Record
new evidence separately without claiming the new head was fully reviewed.
An invalid latest observation does not invalidate an otherwise trustworthy
historical review. Follow the [publication rules](publication.md) for historical
comments and rejected anchors. Do not rerun completed checks for formatting.
