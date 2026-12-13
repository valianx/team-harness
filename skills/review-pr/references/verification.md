# Check your findings against the captured revision

Use the base policy from [snapshot](snapshot.md). With `off`, report
`verification off (policy)`. Otherwise check all proposed blockers, including
body-only blockers. With `all`, check suggestions too. Keep the initial draft
unchanged. This is a second look by the same agent, never an independent opinion.

## Optional evidence

For each selected external source, verify the raw evidence and note against
the captured identity, rules, scope and hashes. Record skips, errors and the
base comparison. Zero results with partial coverage cannot establish a clean scan.
Apply [external evidence](external-evidence.md) before trusting a candidate.

When explicitly requested, use [regression probes](regression-probes.md) for
concrete hypotheses. Record the intended invariant and affected consumer.
Run the same assertion on the captured base and head in separate disposable
copies under permitted isolation. A temporary directory alone does not provide
isolation. Never execute code in the operator checkout or frozen review tree.
Do not install dependencies implicitly. If no probe is justified or executable,
explain the limitation and continue the code review.

Retain the exact evidence coordinates and digests. Recheck them before reuse,
resume and publication. Add a short `Regressions:` line with investigated
invariants and limits. A difference needs a reachable, unintended consequence.
A pre-existing failure or a passing assertion covers only that case.

## Challenge and record

1. Use the [checks guide](checks.md) to try to disprove each selected claim.
   Trace the actual caller and a counterexample before deciding. For a changed
   claim revisit only affected evidence.
2. Write the candidate array to `pr-review-check-input.json` using `path`, `line`,
   `side` and `body`. Include an honest frozen-code locus for each body-only claim.
   It is internal evidence, never an automatic inline comment. If no locus exists
   or multiple claims cannot be represented unambiguously, record the gap and
   use `COMMENT`. Never discard a claim just to make the input fit.
3. Write `pr-review-assessments.json` with exactly one result per selected anchor.
   Use `confirmed` or `refuted` with cited `evidence`, or `unconfirmed` with a
   concrete `reason`. Use `{"findings":[]}` for no selected findings. Bind both
   leaves to the captured identity and hashes in the ledger.

```json
{"findings":[{"path":"src/settings.py","line":18,"side":"RIGHT","status":"refuted","evidence":"The caller normalizes this input at src/loader.py:42."}]}
```

Validate the recorded coverage with the actual selected policy:

```bash
python3 "$REVIEW_CONTEXT_HELPER" apply-verification \
  --artifact-root "$ARTIFACTS" --inline-name pr-review-check-input.json \
  --assessment-name pr-review-assessments.json --verification "$verification"
```

The helper counts confirmed claims over selected claims. It preserves findings.
Resolve any mismatch from the retained evidence once. If coverage is still
missing, use `--assessment-name none` and force `COMMENT`. Keep distinct claims
at a shared anchor in the input and ledger without assigning ambiguous statuses. Never fabricate
a confirmation. Record why each finding survived, changed or was dropped.
A true observation alone may still be unrelated or non-actionable.

Use one `Lenses:` line with each selected focus marked `ran`, `limited (reason)`
or `absent (reason)`, then the helper's coverage fragment. Identify the same
agent explicitly. Missing required coverage prevents approval. For example:

```text
Lenses: general ran, QA limited (one scenario lacks evidence), security ran · same-agent check · verified 1/2
```

Reconcile the final body and inline findings with the ledger and follow
[publication](publication.md).
