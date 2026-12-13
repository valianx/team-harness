# PR review evidence and fact-checking

## Purpose
Keep review evidence bound to an immutable snapshot, separate code analysis from later discussion and report fact-checks performed by the same agent.

## Requirements

### Requirement: The review retains a reconciled ledger
Main SHALL account for every original finding in the ledger, including merged references to shared defects. Record the focus, final disposition and supporting evidence. State the completed checks, scope and limits in the coverage line and identify the verification as same-agent work. Missing required or selected coverage limits the recommendation to COMMENT.

#### Scenario: A blocking finding is demoted
- **WHEN** Main decides that the evidence supports a lower severity
- **THEN** the original finding, final disposition and reason remain traceable in the ledger before preview

#### Scenario: A lens did not run
- **WHEN** a required or selected assessment remains absent after permitted recovery
- **THEN** the published review discloses the absent assessment and does not recommend APPROVE

### Requirement: Frozen review artifacts outlive the work that uses them
Main SHALL retain the captured snapshot independently of the shell or PTY
process that materialized it. Capture commands SHALL use explicit lifecycle
handling rather than a process-exit cleanup hook. The worktree and evidence
remain available through review, verification, integrity checks and the
publication decision. Keep them when the run is deferred or interrupted.

Review directories SHALL use normal platform creation permissions, respecting
inherited Windows ACLs and the POSIX umask, without a TH owner-only directory
policy. Creation SHALL preserve permissions of existing directories. Native
runtime permissions govern access; a previously restricted directory
requires scoped recovery rather than automatic recursive permission changes.

#### Scenario: The capture process ends before review is complete
- **WHEN** the command process that materialized the snapshot exits or yields for longer than 30 seconds while Main still needs the snapshot
- **THEN** the review workspace remains intact and cleanup waits for the work using the snapshot to finish

#### Scenario: A new review uses native directory permissions
- **WHEN** a review creates its workspace, PR parent and run directory
- **THEN** all three retain normal platform permission inheritance and TH adds no owner-only access restriction

#### Scenario: An existing workspace has operator-managed permissions
- **WHEN** a review reuses an existing workspace or PR parent
- **THEN** creation preserves those permissions and reports any actual access failure for scoped native recovery

### Requirement: Acceptance checks disclose criterion provenance
When acceptance coverage applies, Main SHALL record which criteria it evaluated, which remained unverifiable and what the criteria are based on. Missing, unreadable or author-controlled-only intent limits the assessment.

#### Scenario: The frozen snapshot contains no acceptance criteria
- **WHEN** Main has no operator-provenance acceptance criteria
- **THEN** the preview reports limited coverage and its reason

### Requirement: The reviewer analyzes code before conversation
Main SHALL form an initial technical assessment from captured code and applicable anchored requirements before consulting PR discussion or CI conclusions. Use later information to deduplicate and reconsider only supported claims.

#### Scenario: A prior review approved the PR
- **WHEN** the thread contains prior formal verdicts
- **THEN** the reviewer has already formed its draft verdict from code before reading them

### Requirement: Preview and publish are integral
The published body's verdict line SHALL match the chosen event; Main SHALL present any content or destination changes outside the operator's existing authorization before ordinary publication. Approval SHALL bind the event, exact draft bytes and reviewed identity, without requiring the live PR to retain that identity. The normal preview SHALL retain an explicit publish/defer/cancel choice. The explicit `--auto-publish` option SHALL preserve its existing opt-in meaning and disclose reviewed scope without treating PR movement alone as a publication veto.

#### Scenario: The operator overrides the event
- **WHEN** the operator selects a different event than recommended
- **THEN** Main rewrites the verdict line to match. The operator's selection authorizes that alignment and publication of the shown findings and comments

#### Scenario: The draft changes between preview and publish
- **WHEN** the review content differs from what the operator approved
- **THEN** the revised review is presented for approval while retaining completed review evidence

#### Scenario: Only the remote PR changes after approval
- **WHEN** the PR advances but the approved review remains accurate for its disclosed reviewed scope
- **THEN** that movement alone does not invalidate approval or discard the review

### Requirement: Blocking findings are verified against the frozen worktree before preview
Main SHALL fact-check each policy-selected finding against the captured diff,
worktree and reviewed identity. Record `confirmed`, `unconfirmed` or `refuted`
with evidence or a concrete limit. Compare any validated regression evidence
with intended behavior and causality. Preserve the original claims and reasons
for final dispositions. Verification SHALL be reported as same-agent.

#### Scenario: The same agent refutes a proposed blocker
- **WHEN** captured evidence demonstrates the alleged behavior is unreachable or incorrect
- **THEN** Main drops or revises the proposed finding and records why

#### Scenario: A check cannot resolve a claim
- **WHEN** available evidence cannot establish a proposed blocker
- **THEN** Main retains the limitation and only presents a blocker if supporting evidence is established

#### Scenario: Verification did not run
- **WHEN** the required assessment is unavailable
- **THEN** coverage states `verified 0/n (verification not performed)` and preserves the COMMENT fallback

#### Scenario: A bounded probe cannot run
- **WHEN** the execution environment cannot support the selected comparison
- **THEN** Main retains the recorded execution limit and assesses the finding using captured code and any other validated evidence

### Requirement: The review policy sets the verification bar
`.team-harness/review-policy.md` MAY carry a fenced `yaml` block with `verification: blocking-only | all | off` and `max_suggestions: <n>`. Defaults SHALL be `blocking-only` and `5`. `all` SHALL verify Suggestions as well; `off` SHALL skip fact-checking for the policy and print `verification off (policy)` on the coverage line.

#### Scenario: A repository turns verification off
- **WHEN** the policy declares `verification: off`
- **THEN** the published `Lenses:` line states `verification off (policy)`

### Requirement: The review skill fits the skill budget
`skills/review-pr/SKILL.md` SHALL be under 500 lines. Mechanical steps that do not describe the operator-facing flow SHALL live in named `review_context.py` subcommands.

#### Scenario: Lint measures the skill
- **WHEN** `/th:lint` measures `skills/review-pr/SKILL.md`
- **THEN** the line count is under 500 or the check fails naming the file

### Requirement: Reads follow verified snapshot and artifact paths
Main SHALL use known owned artifact leaves and verified regular non-symlink
files inside the frozen worktree. Check resolved containment before reading.
Use the captured diff for deleted files. An absent or unverified path remains
a coverage limit. Treat mismatched reviewed identity or corrupted evidence as
unavailable, preserve unaffected work and use the ordinary refresh procedure
for a remote PR change.

#### Scenario: A relevant project file is absent
- **WHEN** a candidate path cannot be verified inside the captured worktree
- **THEN** Main records the evidence limit and uses the remaining trustworthy sources

#### Scenario: A saved assessment no longer agrees with the snapshot
- **WHEN** the reviewed identity or retained evidence is missing, mismatched or corrupted
- **THEN** Main excludes it from trusted coverage and preserves valid work for recovery
