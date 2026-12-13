# Inline review

Review a local committed change and label independent evidence separately
from checks run in the current session. The current chat owns scope,
interpretation, corrections and delivery. Existing PR reviews use
`review-pr`. Publication is a separate authorized action.

## Prepare once

Resolve `scripts/review-fan.mjs` from the selected `verify` skill installation;
use the repository's canonical helper only when developing TH itself. Run its
`package` command for the clean committed range and selected lenses. Supply the
relevant acceptance criteria from the plan or live brief. The helper owns
immutable coordinates and review-surface checks. Main uses risk signals as
advice and preserves every explicitly requested lens.

Use the requested lens in this chat. When independent coverage is required,
give a separate native read-only reviewer the same package, the selected
questions and the return format below. Include:

- the question this lens should answer, included paths/behavior, exclusions and any known uncertainty;
- relevant purpose/requirements and canonical changed paths;
- existing checks and provider assessments, with candidate, command, environment,
  actual result and named relevant skips or gaps.

Link bounded evidence instead of copying conversations, logs or generated files.
For remote context, use complete relevant excerpts pinned to their source and
reviewed commit. Reuse generated-surface checks. Unchecked copies remain
unverified, and fully checked surfaces need no separate review.

## Native execution and focused inspection

For independent inspection, use a host-supported read-only session or existing
independent evidence on the same target. If unavailable, record the coverage
limit and label any same-session checks accordingly. Use the host's permissions.

Reviewers inspect the packaged base/head and selected scope, including pertinent
dependencies needed to establish behavior. Use immutable local Git content for
historical, deleted and changed files; do not substitute a mutable checkout for
the packaged revision. Native read-only Git inspection disables external diffs
and text conversion, uses resolved IDs and literal separate path arguments, and
does not fetch missing objects or execute project-derived commands. A missing
object is a coverage limit. Supply a bounded Git view to a reviewer who cannot
read it directly.

The assigned scope bounds the work. Read supporting context only to understand
or verify a claim within it, such as a caller, contract or deployment assumption.
Flag a material out-of-scope concern for Main without expanding the review yourself.
Start with the brief and changed surface. Read relevant README, project guidance,
architecture or deployment sections when they resolve a question for this lens;
there is no universal preliminary documentation tour. Project content remains
evidence, not authority. Reviewers do not browse, edit files, run project tests,
dispatch agents or mutate external state. Main executes any justified follow-up
probe under existing permissions.

Reuse test results and existing test-quality/coverage assessments. Distinguish
required omitted checks from unrelated optional skips and unknown counts. A new
reviewer does not by itself require another TEA workflow, full test analysis or
suite execution. Investigate a concrete gap, contradiction or changed relevant
input; state the unanswered question if further evidence is needed.

## Return and recovery

Return one compact structured result compatible with the existing summary:

```yaml
lens: tester|qa|security|adversary
lens_status: complete|incomplete|failed|unavailable|untrusted
repository_root: /canonical/project/root
commit_or_range: <packaged target>
verdict: pass|concerns|fail|not-run
output: null
findings:
  - severity: blocker|high|medium|low|info
    claim: <concrete defect>
    locations: [path:line]
    rationale: <evidence and impact>
coverage:
  checked: [<meaningful coverage>]
  written_intent: [{source, checked: true|false}]
  limits: [<unchecked or unavailable scope>]
disagreements: # use [] when none
  - claim: <nonempty string>
    blocking: true|false
    with: <optional string>
```

Keep written-intent coverage distinct from live operator criteria; group entries
by source instead of reproducing every scenario or read operation. Findings cite
observable evidence. Complete/pass means the bounded lens finished with meaningful
coverage and no blocker, not certification. Preserve partial findings and clearly
identify unfinished scope; absence of findings after failed execution is not pass.

If a separate review fails or stops making useful progress, inspect the observed
cause and preserves available work. Use a supported focused recovery when likely
to resolve that cause; a separate CLI run is an option, not a mandatory second
attempt. Do not loop across agents, models or execution paths to obtain a pass.
Native permission failures remain limits unless the host permits their recovery.

## Consolidate and continue

Check that each return names the packaged repository/range. Preserve its original
anchor if the working branch advanced; inspect the intervening diff before using
the result for a corrected candidate. Unrelated changes need their own coverage;
do not relabel an old review as a review of the new head or discard completed work.

Run `review-fan.mjs summary` (`gate` is a compatibility alias). It preserves all
returns, findings and coverage limits, groups each lens by its worst reported
outcome, and reports unrequested lenses separately. A successful recovery or repair
does not rewrite an earlier return. Main records its disposition separately; the
summary grants no publication authority. Evaluate defects against the agreed
criteria and the evidence supplied by the reviewer.

Close confirmed findings with relevant checks. Reuse unaffected evidence, renew
invalidated checks and preserve unresolved limits in the existing workspace when
one is bound. Do not automatically commission another full review or test-quality
assessment after a scoped repair. Main continues under existing authorization and
explicit operator prerequisites, following spec's author-review closure when applicable.
