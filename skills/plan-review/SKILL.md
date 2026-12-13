---
name: plan-review
description: Review a plan on explicit operator request.
---

# Plan Review (explicit direct mode)

Use this on-demand review when the operator selects `plan-review`.

## Input

1. Read the supplied bound context's logical plan (`01-plan.md` in file modes)
   and relevant linked requirements. If no locator is supplied, ask the caller to
   select one; do not search by date, mtime, or newest directory.
2. Use supplied validation or
   review notes and, for a corrected plan, any supplied relevant delta, previous
   findings or versions. Unavailable history does not block review or require
   reconstructing unrelated conversations. Do not require a generated projection
   identity.
3. Never modify planning sources or coordinator state.

## Review

Main supplies pinned plan excerpts/captures to one read-only review per invocation.
Claude Code and OpenCode use their semantic `plan-reviewer` role. Codex has no registered
`plan-reviewer`: read the canonical [role guidance](../../agents/plan-reviewer.md)
and pass its body to one available native read-only review assignment, preserving
that assignment's existing model, effort, tools and permissions. The review checks
whether the plan aligns with the objective, acceptance criteria and evidence.
Main retains the return in the same Page, or `reviews/01-plan-review.md` in file modes.

The report must distinguish a functional defect, a security finding, a structural contradiction,
and an editorial concern. It includes file/section pointers and a concise verdict.

This mode does not dispatch the dedicated `security` specialist unless the
operator explicitly requests that separate assessment.

## Output

Print the combined `pass|concerns|fail` verdict and the artifact pointer:

```text
Plan review: {pass|concerns|fail} — {one-line finding summary}
Report: {retained context location}
```

Main updates the plan for accepted changes. Review a revised plan when the
operator requests another review.
