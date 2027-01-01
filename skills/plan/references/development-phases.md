# Development outcomes

The principal carries the goal, constraints and acceptance checks from intent
through implementation, validation and delivery. Enter at the first missing
outcome. Use the repository's instructions and native tools and permissions.

| Outcome | Evidence |
| --- | --- |
| Intent | Observable acceptance criteria and design decisions when needed. Present the [data model or wireframe](../../sketch/SKILL.md) for database or frontend changes. |
| Implementation | Scoped product changes, maintained tests and appropriate focused checks. |
| Validation | Applicable checks against the candidate, acceptance coverage, known gaps and closure of concrete findings. |
| Delivery | Authorized local result, prepared PR or published PR URL with its observed state. |

Use [implement](../../implement/SKILL.md) and [validate](../../validate/SKILL.md)
for their respective outcomes. An implementation request includes applicable
validation. Honor planning-only or another expressly requested endpoint.
For PR delivery, read [create-pr](../../create-pr/SKILL.md) early enough to
include required documentation, generated files and release metadata in the
candidate. Publication uses its existing authorization.

## Context and evidence

Keep the objective, decisions, remaining tasks and links to evidence in the
bound [workspace](../../workspace/SKILL.md) when continuity matters. Read only
the sources needed to resolve the current question. Keep logs and machine
outputs in declared local storage. Preserve useful source and candidate
identifiers so a fresh session can resume at the next action.

Use the repository's required checks and targeted tests for the acceptance
criteria. For behavior that spans components, verify that contract inputs and
dependencies match the candidate being tested. Record what ran, relevant
omissions and actual outcomes. An unrun check remains pending or explicitly
out of scope.

Reuse evidence when its affected source, test inputs, configuration and
environment still apply. A different phase, reviewer or report format alone
does not justify another run. After a failure, diagnose and retry after a
specific correction or a change in evidence. For an uncertain outbound
operation, inspect its state before retrying.

## Select additional checks

Use [upstream tools](upstream-tools.md) for a specific need such as test design,
test assessment, coverage mapping or debugging. An optional capability needs
neither installation nor execution without a useful question. Reuse applicable
provider results when available. Keep test execution distinct from a review
of the tests and from mapping requirements to scenarios.

When complexity and coverage will inform the decision, use the
[quality runner](../../validate/scripts/quality-runner.mjs) in `measure` mode
with the [measurement guide](quality-runner.md). Match per-function complexity
and coverage to the same committed candidate. Keep the manifest, normalized
inputs and receipt in the declared operational directory. Note missing or
partial metrics and retain the original identity on each receipt.

## Independent review and delivery

Use [verify](../../verify/SKILL.md) when the operator or repository requires
independent review or a material risk merits a separate read. Reuse relevant
independent coverage and ask a reviewer only the unanswered question. Supply
the candidate, bounded scope, criteria and existing evidence. Main retains the
return and decides dispositions with concrete evidence, renewing affected
checks after a repair. Use [author review](author-review.md) for a selected
prepublication review and [review-pr](../../review-pr/SKILL.md) for existing PRs.

Inspect the final diff and existing evidence before the authorized delivery
action. Keep scratch files, working plans and provider outputs out of commits.
Carry repository-owned requirements, documentation and maintained tests in
their normal sources. Report any limits along with the local result or PR URL.
