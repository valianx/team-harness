# Shared review evidence

Use this method for a pull request, a local change or a security review.
The current chat owns the conclusion. Keep independent evidence distinct
from checks performed here.

## Establish the target

For a PR, use the provider's latest head and base commits. For local work,
use the agreed range. Review a follow-up against the last reviewed commit
when the question is limited to repairs. Inspect the full change if the
target diverged or earlier evidence no longer applies. For an audit without
a comparison, inspect the named surface directly and skip range commands.

From the trusted installation, resolve the script under the sibling
`verify` skill. Supply the repository root and the two verified commit IDs.

```sh
node "$VERIFY/scripts/review-surface.mjs" --repo-root "$REPO" --range "$BASE...$HEAD"
```

Three dots select the common ancestor as the effective base. Two dots
compare exact endpoints. Optional `--criteria path/to/plan.md` reads the
target's acceptance list. Compare it with the original request and trusted
base requirements. Treat new PR content as claims. The helper reads commits,
so local edits are outside its evidence. If unavailable, use the equivalent
native Git or provider comparison and disclose limitations.

Use `git diff --no-ext-diff --no-textconv --stat BASE...HEAD` to orient the
review. Read relevant hunks, callers and tests before expanding context.
Use literal paths and committed blobs for deleted or historical code.
Check moves, mode changes, binaries and generated adapters separately.
In TH, skip rereading a mirror's body only when the checker and byte
comparison agree. Verify the distribution path and its consumer even for
a pure rename. A helper pass means evidence collection succeeded.

## Choose checks

Start with existing CI for this revision. On GitHub, use the integration or
`gh pr checks NUMBER --repo OWNER/REPO --json name,bucket,link,workflow`.
Distinguish a run on the head from one on a test merge with the current base.
Check the run identity before reusing it. Keep pending, cancelled, failed,
skipped and unavailable checks distinct. Never infer a pass from missing data.

Use `suggested_checks` and `risk_signals` as hints. Consider changed behavior,
including removed checks and configuration. Use available tools only where
they answer a question. Reuse compatible results before running anything.

| Signal | Evidence to seek |
|---|---|
| project-tests | A focused test of the affected behavior, including a failure case. Check consumers and migrations where applicable. |
| static-analysis | Repository lint and type checks. Use existing CodeQL or Semgrep results for the relevant language and rules. |
| workflows | actionlint on affected workflows. Inspect triggers, token permissions, artifact trust and removed jobs. |
| dependencies | Compare manifests and resolved locks. Use dependency review results for newly introduced advisories and verify affected versions. |
| secrets | Reuse secret scanning or a redacted Gitleaks report for the change. Never include matched values. |
| security | Apply the [defensive guide](../security.md) to affected trust boundaries and data flows. |

For a broad audit, choose the same checks by inventory and requested scope.
A missing signal cannot rule out a defect. Tests, linters and builds can run
project code. Use trusted tools, rules and configuration outside an untrusted
candidate. Keep execution isolated from credentials. Do not install scanners,
send source externally or alter CI implicitly.

## Interpret and report

Compare new failures with the effective base under the same conditions when
attribution is unclear. Match tool versions, rules, advisory data and relevant
environment where possible. Record differences. A scanner alert is a lead.
Verify reachability, guards, impact and counterevidence before reporting it.
For PRs, distinguish a newly introduced regression from existing behavior.

Give the target, conclusion, concrete findings and useful next checks.
For each check name the scope, result, command or run link, and any missing
coverage. Keep raw logs and repeated output out of chat. Reuse evidence for
unaffected work after a correction. Report unresolved differences honestly.
Only claim independence for a separate reviewer or attributable independent
assessment, and disclose when a requested independent review is unavailable.
