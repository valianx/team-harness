# Review Lenses — Manifest

> Use a relevant lens when inspecting a changed surface. The PR review
> evidence standard and output rules live in the [review checks](../../skills/review-pr/references/checks.md).

| Lens | File | Trigger keywords / diff signals |
|------|------|--------------------------------|
| silent-failure | silent-failure.md | empty `catch {}`, `.catch(() =>`, `except: pass`, `_ = err`, ignored return codes, swallowed promises, discarded `Result`/`Either` |
| type-design | type-design.md | `\| null \| undefined` sprawl, primitive-typed ids/enums/money, boolean params, stringly-typed state, missing discriminated unions |
| comment-rot | comment-rot.md | `TODO`, `FIXME`, `HACK`, doc-comment param lists diverging from signature, comments contradicting code, work-narration patterns (`fix for issue`, `fix for #`, `per Step`, `per Phase`, `per Stage`, `workspace note`, pipeline-step/phase/stage references in comments) |
| loosening-impact | loosening-impact.md | removed `if (`/`guard`/`assert`/`validate`/`whitelist`/`allowlist`/`require`/`check`; removed `try`/`catch`/error-handling; removed test cases; removed gate conditions; deleted or short-circuited flag reads; removed early-return guards |

## Shared lens contract

Classify findings using the current review's evidence standard.

| Finding label | Reviewer severity |
|---|---|
| CRITICAL | `blocking` when the review evidence supports it |
| SUGGESTION | `suggestion` |
| NITPICK | omit |

Report only change-caused defects. Apply the same scope and deduplication rules
as other findings. Include each result once at a real changed line or in the
body for a cross-file finding.

## Path convention

`references/review-lenses/{lens}.md`

## Fallback

If a lens file is unavailable, use the review checks and identify material gaps.
