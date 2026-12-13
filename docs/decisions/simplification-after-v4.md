# Simplify Team Harness after v4

**Status** — Proposed work plan. The first implementation PR is the review pilot.
The [v4 migration](direct-development.md) describes the shipped behavior.
This plan reopens its design decisions, including the rules used to judge tests.

## Outcome

A developer can ask the current chat to review a PR, see exactly which revision
was checked, get actionable findings and decide whether to publish. Routine work
should survive a missing local cache, a change in wording or a new chat. Keep
instructions in Markdown and use small deterministic helpers where the native
client lacks a reliable operation.

For each rule or helper, identify a live consumer, an observable failure and the
least expensive way to prevent or explain it. Choose **keep**, **simplify**,
**replace**, **advise** or **retire**. Document disputed decisions here with an
example. Apply this test to the recommendations in this plan too. Avoid a new
registry, scoring system or approval stage.

## Baseline and scope

Start at [v4.0.0](https://github.com/valianx/team-harness/releases/tag/v4.0.0),
commit `e9ce045a`. Use Git history to compare with 3.60.6.

| Observation | 3.60.6 | 4.0.0 |
| --- | ---: | ---: |
| Directories with a canonical skill entry | 74 | 72 |
| Top-level test scripts under tests | 73 | 62 |
| Distinct test script names referenced by the aggregate runner | 66 | 56 |

Count tracked `skills/*/SKILL.md`, top-level `tests/test_*` scripts and distinct
`test_*` script references in [run-all.sh](../../tests/run-all.sh) separately.
These figures describe inventory. They omit individual assertions, platform
jobs and Go coverage. A decrease alone says nothing about review quality.

Use the same inputs on the baseline and candidate. Record the observed outcome,
missed defects, false alarms, manual interventions, repeated reads, generated
files and elapsed time for each case. Separate canonical scripts, tests, prose
and distribution copies. Use existing evidence or synthetic fixtures. A live
model comparison needs an explicit trial limit and matched conditions. Leave
token and cost claims open without measurements.

## 1. Pilot a simpler PR review

Start with [review-pr](../../skills/review-pr/SKILL.md) and the
[review checklist](../../skills/review-pr/references/checks.md). Trace the
helper commands, Windows file handling, external reports, workspace imports,
drafts, policy options and publication call sites before removing any of them.
Use the two findings from [PR #735](https://github.com/valianx/team-harness/pull/735)
as examples of useful review outcomes.

### Normal path

1. Resolve the intended repository, PR, base and source branch. Fetch the source
   ref and record its full commit SHA. For a same-repository PR, use the updated
   origin branch. For a fork, use the PR head ref or verified source remote.
   Compare against the PR head reported by GitHub. Avoid relying on a stale
   tracking ref or a same-named branch in another repository.
2. Inspect the merge-base diff and relevant callers at that SHA. Read committed
   objects directly when possible. Reuse an existing clean checkout at the
   reviewed SHA for suitable tests. Preserve local edits and use a disposable
   checkout when necessary. Keep unfamiliar code away from credentials and
   use the host's isolation when execution warrants it.
3. In this chat, check correctness, acceptance, regressions and relevant security
   boundaries. Run pertinent checks, challenge each blocker once and merge
   duplicates. Give location, consequence, evidence and a correction. Separate
   missing evidence from demonstrated defects. Keep independent review available
   when explicitly requested or required by the target project.
4. Return findings, recommendation, checks, limits and reviewed SHA in chat.
   End here for review-only work. Offer a portable Markdown draft for handoff.
   A new chat can recover from the PR and the draft or review the current head.
5. Before an authorized write, refresh the PR identity and head. Retain valid
   work and inspect any material delta, including base changes that affect the
   diff. Preserve the original scope and show changed conclusions. Reuse existing
   authorization where it still applies. Check for an existing review before
   retrying an uncertain write. Never silently publish against a different SHA.

### Recovery decisions

| Situation | Expected result |
| --- | --- |
| No saved run, ledger, hashes or workspace | Review directly from Git and the PR. No setup ceremony. |
| Origin is stale or the branch advances | Refresh once, show the reviewed SHA and any uncovered changes. Avoid a retry loop. |
| Remote unavailable or target ambiguous | Offer a clearly scoped local review when possible. Identify the missing target before posting. |
| CI pending, optional tool missing or tests unsafe to run | Deliver the assessment with the specific coverage gap. |
| Two distinct findings share a line | Keep both claims, using the body when inline placement is ambiguous. |
| PR author cannot submit the recommended event | Deliver the recommendation locally. Leave the event and account unchanged. |
| A previous draft exists | Read it without modifying the old run. Recheck changed claims and preserve the author's edits. |

First show that the flow works without a mandatory private snapshot, ownership
token, context hashes, assessment files or ledger. Remove redundant machinery
and exclusive tests together after checking other callers. Keep safe handling
for any file operations that survive. If old resume, reply, editing, policy,
scanner, regression or auto-publish options need a new interface, document the
mapping and migration before changing them. Default to a preview.

**Pilot evidence** — Exercise a clean branch, a dirty checkout, a fork, an
advancing PR, a missing draft, a known defect, a clean change and an uncertain
publication response with simulated remotes. Demonstrate correct target selection,
no lost findings, no unrequested writes and no duplicate post. Compare ordinary
steps and required artifacts with v4. Record any capability lost before reuse
of the approach elsewhere.

## 2. Reassess security by current exposure

Separate host permission decisions from TH operations. Review the current
[manifest](../../.claude-plugin/hooks.json), installer, update paths, GitHub
identity selection and generated client packages. Trace callers and run safe,
synthetic examples before keeping or removing each control.

| Candidate | Proposed action and evidence |
| --- | --- |
| Retired permission and process hooks | Consolidate overlapping lists in the registration and compiled-hook suites. Verify the actual installed events and their effects. Check upgrades for stale active registrations. |
| [Self-scan](../../skills/audit-security/scripts/security_scan.py) | v4 emitted six warnings for its six shipped commands. Exercise the launcher with arguments and direct Node invocation alongside invalid fixtures. Keep actionable diagnostics and retire stale command-shape assumptions. |
| [Installer secret checks](../../cmd/install/secretscan_test.go) | Remove the exact count tied to the deleted policy hook if representative detection and harmless-input tests protect the live ledger writer. Use synthetic data. |
| Credentials, settings and files | Check that updates preserve user-owned files, credentials stay out of reports and writes stay in their intended destination. Retire obsolete artifact-specific tests with the corresponding writer. |
| Sketch completeness | Trace the remaining callers of the sketch helper. Classify planning feedback separately from security. Retire unused code and stale gate instructions together. |

A warning should identify a useful action. Reserve blocking checks for a
demonstrated consequence, such as a leaked credential or an unintended write.
An unavailable safeguard limits the affected operation. Continue unrelated work.

## 3. Simplify tests and CI

- Revisit [testing guidance](../testing.md), the [README](../../README.md#what-gets-a-test),
  lint rules and the test that polices other tests. Try a harmless rewording,
  shortening and internal refactor. Correct output should still pass.
- Evaluate removing the fixed word ceilings and retired phrase bans from CI.
  Keep optional size feedback only if it helps authors. Check real broken links
  separately. A migration note mentioning a retired command should be possible.
- Compare the lane-marker source search with the existing subagent hook payload
  tests. Keep observable valid, absent and malformed input cases. Drop duplicates.
- Derive package expectations from supported entry points and use installation
  fixtures to detect missing resources. Avoid freezing private filenames. Keep
  an independent expected outcome so a broken generator cannot validate itself.
- Map the aggregate runner and native jobs to operating system, runtime, inputs
  and effect. Investigate repeated Codex runtime, reference and prose checks.
  Merge equivalent executions only. Correct the duplicate direct-development
  entry in the test inventory and document intentional platform differences.

**Evidence** — Show that a harmless refactor passes and a broken entry point,
wrong PR target or overwritten user file still fails a focused check. Record
which risk each removed suite covered and where it is now handled, if applicable.
Compare executed checks, skips and duration on equivalent runners.

## 4. Apply the findings to the rest of TH

Work in small PRs by consumer. Start with review feedback, PR creation and
local verification. Then examine planning, implementation, validation, delivery,
workspace recovery and optional integrations. Review installation, update,
generation and distribution separately for Claude Code, Codex, OpenCode and Pi.
Include contributor rules and CI conventions in the evaluation.

For each group, trace entry points through Markdown, scripts and native tools.
Identify duplicate state, repeated approvals, unused abstractions, retry loops
and copies with no packaging requirement. Prefer a native operation or concise
guide when it produces the same outcome. Keep one maintained source and one
independent installation per client. Preserve project-owned integrations and
unrelated user preferences. Reintroducing Pipeline or OpenSpec is outside scope.

## 5. Validate and release incrementally

Update affected skills, requirements, contributor guidance, migration notes
and generated assets in the PR that changes their behavior. Check fresh installs,
upgrades from v4, repeated updates and a new chat on each affected client.
Distinguish fixture results from live activation. Report untested clients.

Use the existing release process for shipped changes. Choose the version after
assessing compatibility. Revert an affected PR and its generated outputs together
if a supported action disappears, a finding is lost or user data is affected.
Keep existing user drafts readable. Do not require a new persistent tracking
system to complete the migration.

## Progress

| Work | State | Next evidence |
| --- | --- | --- |
| Baseline | Initial inventory complete | Representative before/after cases |
| PR review pilot | Next | Review and publication simulations |
| Security | Assessment pending | Live consumers and observed effects |
| Tests and CI | Assessment pending | Refactor and fault examples |
| Other skills and clients | Pending pilot results | Capability and installation comparisons |
| Release | Per implementation PR | Compatibility, checks and rollback notes |
