# Code-Hygiene Gate — Contract and Site Enumeration

> Single source of truth for the Stage-2 code-hygiene contract: the canonical work-narration
> categories, the deterministic helper, the operational definition of "source-code comment," and
> the enumeration of every execution site that dispatches or consumes this contract. Sibling to
> `docs/code-comments.md` (the authoring guide this gate enforces) and `docs/testing.md`
> (the structural suite that pins the enumeration below).

---

## 1. Why two layers

`references/implementer.md § Comments` and `§ Best Practices — Non-Negotiable → Reviewability`
state the producer contract (WHY-only comments, no work-narration, explained cap exceptions).
Until this gate existed, compliance depended entirely on the generator's own self-review — no downstream check ever
re-verified it. This gate closes that loop with two complementary layers:

- **Layer 1 — deterministic, mechanical, pre-verify.** A versioned helper scan that
  the orchestrator runs once per task, before the parallel verify block opens. No judgment, no
  model call — a script decides.
- **Layer 2 — judgment, holistic, in-verify.** `qa` (validate mode) audits the same diff for
  violations a mechanical scan cannot catch: over-cap functions without a documented exception,
  WHAT-restating comments, dead code, magic numbers.

The versioned pattern implementation lives only in `skills/validate/scripts/code-hygiene.mjs`;
this document owns its meaning and lifecycle rather than copying its regular expressions.

---

## 2. Operative definition — "source-code comment"

An added diff line counts as a **source-code comment** when BOTH hold:

1. The file's extension is NOT in the prose exclusion list: `.md`, `.markdown`, `.rst`, `.txt`,
   `.adoc`. Files with these extensions are prose by convention (agent prompts, docs) and a
   heading like `# Phase 2 — Implementation` is structural markdown, not a work-narration
   violation — excluding these extensions makes the harness's own dogfooding safe by
   construction.
2. The first non-whitespace token after the leading `+` is a comment leader for that
   language: `//`, `/*`, `*`, `#`, `<!--`, `--`, `;`.

Anything else — non-comment code, deleted lines, context lines, prose files — is out of scope
for Layer 1. This is a deliberate narrow scope: Layer 1 catches work-narration IN COMMENTS only;
non-comment violations (dead code, magic numbers, over-cap functions) are Layer 2's job, because
they require judgment a fixed pattern set cannot express.

---

## 3. Work-narration patterns (canonical set)

The set the implementer contract already forbids (`references/implementer.md § Comments`):
references to `workspaces/` paths, pipeline phase/stage/step tokens used as narration, task- or
issue-ID narration, session-context phrasing, and plan-artifact identifier tags (`AC-{n}`,
`TC-{n}`, `SEC-{n}`).

### 3.1 Deterministic helper

When selected, Main resolves `code-hygiene.mjs` from the installed validation skill and invokes it
with five exact flag/value pairs: `--repo`, `--workspace`, `--base`, `--candidate`, and
`--output`. `--base` is `verification_base_ref`; `--candidate` is the clean current HEAD; and
`--output` is an authorized absolute evidence coordinate below the workspace.

The helper owns pattern versioning, prose exclusions, bounded Git access, file/line resolution,
base ancestry, clean-tree and current-candidate checks, atomic evidence persistence, and terminal
exit status. It always emits one bounded `team_harness_code_hygiene_receipt`; the referenced
schema-v1 result binds repository, base/candidate SHA, diff SHA-256, scanned bytes, pattern
version, and bounded `{path, line, pattern}` violations. Pass exits zero. A violation or any
contract/runtime failure persists a fail-shaped result when the output coordinate is valid and
exits nonzero; exit zero without the receipt and hash-matched result is never evidence.

---

## 4. Applying the scan

Use the candidate and base that bound the change. Inspect each finding in its
actual code context. Check unaffected evidence once and repeat the scan after
a correction to the candidate.

## 5. Layer 2 — `qa` Code Hygiene audit (judgment)

**Owner:** `references/qa.md`, Phase 3, validate mode — a mandatory `## Code Hygiene` section in
`reviews/04-validation.md`, in addition to the existing per-AC verdicts.

**Scan target:** the same task-diff resolution `qa` already uses for AC evidence
(`git diff --name-only` against state `verification_base_ref`) — no additional tree read.

**What it audits (requires judgment; NOT expressible as a fixed grep pattern):**

1. **Over-cap functions without a documented exception.** A function exceeding 40 lines, 4
   parameters, or 3 nesting levels (`references/implementer.md § Reviewability`) with no matching
   entry in `02-implementation.md § Reviewability Exceptions` is a finding. A function that
   exceeds a cap **with** a matching entry is NOT a finding — the gate is **"explained or under
   cap"** (see § 6 below for the byte-consistency requirement).
2. **WHAT-restating comments** — a comment that only repeats what the adjacent code already
   says, with no WHY.
3. **Work-narration comments** — the same pattern set as Layer 1 (§ 3), re-checked here as a
   judgment backstop in case a variant phrasing slipped past the fixed pattern set.
4. **Dead code** — commented-out blocks, unreachable branches, unused exports left behind by the
   change.
5. **Magic numbers** — unexplained numeric/string literals that should be named constants.

**Reported as findings.** Each unjustified item is a finding with severity, location and
grounds; `qa` emits no separate verdict field. Whether one holds the ship is decided by the
ordinary severity floor, not by a conjunction of its own. A hygiene finding that does hold
the ship reaches `failure-brief.md` through the same path as every other held finding, with
the same `Blast radius: localized {file:line}` or `structural` declaration.

---

## References

Use the [comment guide](code-comments.md) for judgment and the maintained
`test_code_hygiene.mjs` suite for executable coverage.
