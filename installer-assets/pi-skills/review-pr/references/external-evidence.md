## Selected external evidence

Read this reference when Main selects [Semgrep CE](https://semgrep.dev/products/community-edition/)
or the installed Sentry `find-bugs` method for a PR review. Use their scoped
evidence in the current review and retain its source, inputs and limits.

### Semgrep CE

Main selects the scan for an applicable scope and prepares only the external tool through its
official host route. Preparation and the resolved executable stay outside the frozen snapshot. A
review-pr scan must not install the reviewed project's dependencies, execute project code, or load
executable project configuration. Captured source and explicitly selected declarative rules are
data; project-executing architecture analyzers belong to separately scoped diagnostic work.

After `prepare-run` and the core snapshot baseline, Main analyzes a disposable copy derived from
the captured `head_oid`. If the selected Semgrep comparison needs a base, bind it to the captured
`base_oid` (or a captured base copy); never let the tool resolve a moving default branch. Before
promoting the report, Main repeats the core worktree status/diff and input-leaf hashes. A changed
core input invalidates this capture and follows the existing drift path; Main does not replace the
baseline to accept it. Keep scanner caches and outputs outside `$WORKTREE`. The snapshot worktree
and the operator checkout remain outside the scan's execution copy. Native
permissions govern the scan and its permitted effects.

Use explicit rules/configuration and scope. Preserve the raw JSON or SARIF result plus a concise
note containing the resolved tool/version, rules or configuration identity,
scope, `head_oid`, relevant `base_oid`, `technical_hash`, `context_hash`, exit result, stderr or
other errors, skipped/unsupported files and known coverage limits. Treat no matches or exit zero
as an empty result for the recorded scope, never as proof that the PR is correct. A report that
cannot be captured within the existing bounded artifact helper is unavailable or partial; do not
extend the helper or silently discard its limit.

Persist raw output and the note as flat, regular, non-symlink leaves under `$ARTIFACTS`, using the
existing `write_artifact_leaf`/`safe_read_leaf` path and atomic promotion. Record their paths and
SHA-256 values in the finding ledger and include those exact leaves in the
analysis input baseline. Main reads the raw result and establishes whether each
candidate is introduced or aggravated by the captured PR versus present in the captured base,
and records the provenance and disposition in the existing finding ledger. A base-only candidate
is retained as evidence but is not published as a PR regression.

Capture Semgrep before the initial code assessment. Read its conclusions after
forming the initial draft and reconcile supported candidates once against the
captured code. Include relevant normalized findings in the same fact-check
step. Retain the result for its captured head, base, scope, rules/configuration and context
when the remote PR changes. Do not relabel it as a scan of another candidate; renew only affected
evidence when useful for a current finding, otherwise disclose its captured scope.

### Sentry `find-bugs`

Select the installed Sentry method for an explicit request or a bounded contextual
bug question. Resolve the official native entry and version, record their identity
and apply the relevant instructions within the current code assessment. Supply the
captured head/base and permitted read scope. Include supported findings in the
same draft, ledger and policy-selected fact check. PR artifacts supply evidence.
Main retains disposition and publication decisions.

If Main cannot resolve or read the installed entry, or Sentry cannot consume the captured context
under the existing read boundary, record that limitation in the coverage line and
continue the ordinary review. Do not install project dependencies or allow the method to choose a
live branch. Installation/activation status remains distinct from a successful review result.

### Common integrity rule

Check each used evidence leaf as a regular non-symlink file inside `$ARTIFACTS`.
Use validated evidence coordinates for fact-checking a normalized finding.
Keep raw reports, scope, hashes and dispositions for resume and disclose skips,
errors and unavailable coverage. A presented finding follows the same evidence
and approval requirements as one found through static review.
