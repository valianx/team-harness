# What must stay deterministic in Team Harness?

Use this guide before replacing a script with instructions, sharing a rule
between clients or removing a generated file. Start from the behavior a user
depends on. An agent can judge the relevance of a finding. A tool must still
check whether the finding belongs to the commit under review.

## Where to start

The [3.60.4 source snapshot](https://github.com/valianx/team-harness/tree/d4436df0690aa760c1c00711a737577a3dfd890e)
has 74 top-level skills. Of these, 61 contain only Markdown. All 75 files in
`agents/` are Markdown. A license, template or starter project can account for
other files in a skill.

| Canonical skill | Script files | Physical lines | First question |
| --- | ---: | ---: | --- |
| pipeline | 15 | 6,251 | Which helpers handle old records and which run on current work? |
| review-pr | 3 | 4,232 | Which checks protect an immutable snapshot or an owned directory? |
| verify | 1 | 924 | Which inputs bind a review to a local committed range? |
| Other skills | 23 | 3,089 | Is this workflow logic or part of a project delivered to the user? |
| Total | 42 | 14,496 | Count each source once. |

These three workflows account for 78.7% of script lines. Size helps choose
what to inspect. It does not measure how often a helper runs or how much
code can safely be removed.

To refresh the table, enumerate tracked files under `skills/` with a
`scripts/` path component, including scripts nested in starters. Count
JS, MJS, CJS, TS, TSX, JSX, Python, Go, shell, PowerShell, CMD, Bash and
Vue sources. Exclude `tests/` directories, `test_*`, `*_test.go`, `*.test.*`
and `*.spec.*`. Count lines including blanks in Git blobs. Group by the
first directory below `skills/`. Count a skill when that directory contains
`SKILL.md`. Compare equivalent scopes across revisions.

## Optional pipeline workflow

This section applies only when the operator explicitly selects
[pipeline](../../skills/pipeline/SKILL.md). Direct work can proceed
without pipeline stages, logs or approvals. See [workflow selection](../pipeline-lanes.md)
and the [pipeline control contract](../../openspec/specs/pipeline-control-plane/spec.md).

| Decision | What Markdown can express | What must remain checkable |
| --- | --- | --- |
| Plan and coordinate | Scope, order, ownership and when specialist advice helps | Candidate identity, bounds on persisted data and validity of historical records |
| Execute selected checks | Which checks answer the user's question | Exact arguments, working directory, process limits, exit status and evidence tied to the candidate |
| Reuse verification | Explain coverage and residual risk | A changed tree invalidates prior complete quality evidence. Reuse the same tree's valid result at Freeze. |
| Present a result | Findings, rationale and next actions | A partial result stays partial. Missing measurements cannot become a pass. |

The [quality runner](../../skills/spec/references/quality-runner.md) consumes
a declared manifest for a clean candidate. Keep its execution boundaries
separate from the decision to select a check. Preserve the
[Freeze contract](../../openspec/specs/freeze-quality-run/spec.md).
Before extracting a plan template from `control-plane.mjs`, identify a
current caller. Its historical projection includes identity and freshness
checks. Moving its headings into another file alone would add maintenance.

### Pipeline helper comparison

Run `node tests/test_pipeline_simplification_benchmark.mjs`. Its three
synthetic inputs all start with a valid OpenSpec. The table describes
the helper's modeled roles and operations. Actual sessions can choose
different assignments.

| Input | Modeled roles | Modeled tool calls | Complete quality runs |
| --- | --- | ---: | ---: |
| Small fix | implementer, QA | 8 | 1 |
| Public feature with a safe formatting issue | implementer, tester, cleaner, QA | 10 | 1 |
| Security control with ambiguous evidence | implementer, tester, QA, security | 10 | 1 |

The helper counts two initial operations, four decisions and one dispatch
per role. The separate [live comparison fixtures](pipeline-baseline.md)
can start with different design work. Use measured session evidence for
claims about time, tokens or specialist use.

## Keep review evidence tied to its subject

[PR review](../../skills/review-pr/SKILL.md) captures remote code and
conversation state separately. [Local verification](../../skills/verify/SKILL.md)
packages a committed range and selected review questions. Both return
evidence to Main. Neither grants authority to publish.

| Change after PR capture | Expected handling |
| --- | --- |
| Same subject and conversation | Reuse current evidence. |
| Discussion or review status only | Reconcile the conversation and retain technical findings. |
| Head, base or relevant commit moves | Keep results scoped to the captured revision. Reconcile before claiming current coverage. |
| Different PR or invalid stored identity | Recover context before reusing evidence. |

If several changes occur together, recover an invalid context first.
Otherwise, code changes take precedence over conversation updates. The
recent conversation includes at most 20 human and five bot comments.
The most recent updates appear first, with humans first for equal timestamps.

For a local delta review, a finding of blocking severity can move to the
advisory list only when every location is valid and outside the change.
Missing, ambiguous or mixed in-scope locations keep the finding blocking.

An authorized historical comment can identify the original commit. Follow
the [publication procedure](../../skills/review-pr/references/publication.md)
when an inline anchor no longer applies. Test stale anchors and uncertain
delivery with a simulated transport before changing publication.

Review wording and layout are candidates for Markdown. Preserve the ordering
and size limits on conversation excerpts, path ownership, Windows ACLs,
atomic promotion and recovery. Exercise `test_review_context.py`,
`test_review_context_windows.py`, `test_windows_artifact_fs.py`,
`test_review_fan.mjs`, `test_review_surface.mjs` and
`test_regression_evidence.mjs` under `tests/`. Similar names for risk
categories do not establish equivalent inputs or review scope.

## Model tier contracts

The [Go installer](../../cmd/install/transform.go) embeds the
[model catalog](../../cmd/install/model-tiers.json) that the
[Node migration library](../../tools/harness-migrate/migrate.mjs) reads
relative to its own module. The catalog holds model aliases, tier order,
provider families and release pins. Keep the expected outcomes in tests
independent of this data.

- The Go installer gives configured worker profiles precedence. Otherwise,
  an explicit tier flag overrides stored settings. An explicitly empty flag
  clears the selection. An unsupported provider fails validation.
- The Node CLI uses its baseline or worker-profile path. Its exported
  tiered transform is exercised separately. Reverse migration strips the
  Anthropic prefix. See [model configuration](../opencode-model-config.md).
- With legacy tiering active, a bare alias and its Anthropic-prefixed form
  resolve to the same pinned ID. An absent model, unknown alias or already
  concrete ID leaves the agent model unset. Commands stay model-free.
  For a sparse tier map, try the nearest cheaper option before a costlier one.

Compare both implementations against the [shared cases](../../cmd/install/testdata/transform-conformance.json).
Go checks serialized output with line-ending normalization. Node checks
parsed frontmatter and body. These comparisons have different precision.

```sh
node tools/harness-migrate/test_transform_conformance.mjs
node tools/harness-migrate/test_harness_migrate.mjs
go test ./cmd/install -count=1 -run 'TestTransformConformance|TestProviderTierMaps|TestResolveTierMap|TestResolveActiveTierProvider'
```

When changing a pin, verify that one catalog edit reaches both consumers.
Build and run the installer outside the checkout. Exercise the Node tool
from another working directory without invoking Go. Update independent
expectations only for intentional changes.

## Boundaries across clients

| Area | Preserve | Evidence to check before removal |
| --- | --- | --- |
| Claude Code and hooks | Active plugin selection and native event behavior | Hook registration, outputs, TypeScript parity and a profile with an older cached version |
| Codex | Trusted checkout discovery and marketplace setup without a checkout | Generated roster parity and isolated discovery with each source alone and together |
| OpenCode | Managed paths, local edits, chosen general agent and resource aliases | Apply twice, upgrade and compare all six setup files to their sources |
| Pi | Native package ownership, filters, worker settings and reload | Native package and worker tests with a canned provider and no Go installer |
| Workspace and resume | Context selection and continuity across checkouts | Local, Obsidian and Space fixtures with missing or conflicting inputs |
| Templates and diagnostics | Editable standalone examples and reproducible findings | Pack and run examples away from the checkout. Compare valid, invalid and incomplete diagnostics. |

Verify installation and active-session behavior separately under the
[reload contract](../../openspec/specs/runtime-reload/spec.md). A generated
file can be necessary for an independent package. A copy on disk alone
cannot establish which client registered or loaded it.

Workspace selection and binding use the same [mode definitions](../../skills/workspace/scripts/workspace-preference.mjs).
The legacy selector accepts only local and Obsidian files. A Space
preference needs a verified remote identity. A retained binding takes
precedence over a newly selected preference.

## Maintaining this guide

Update the affected row, its source link and the corresponding test in the
same change when a consumer, contract or distribution boundary changes.
Refresh the counts and snapshot together when the measured scope changes.
Use the [test registry](../testing.md) for platform requirements. Record
execution logs, skips, exact revisions and before/after measurements in
the selected external workspace. Keep an unverified behavior open until
its consumer and replacement have been exercised.
