---
name: test-cross-browser
description: Run relevant tests across browser engines and branded channels to detect rendering and layout regressions.
---

# Cross-browser testing

Use the supplied feature and its bound [workspace](../workspace/SKILL.md).
Without a feature name, inspect existing efforts read-only and use a unique
match with implementation evidence. If ambiguous or absent, report the
candidates or checked location and ask for the intended feature.

Select the relevant supported engine matrix for the reported behavior. Check
the repository's existing browser runner, fixtures and CI configuration.
Use the [cross-browser reference](../../references/testing-refs/cross-browser.md)
for matrix design and diagnosis. Run routine single-engine checks through
[test](../test/SKILL.md). Use the full matrix when a symptom depends on an
engine, branded channel or viewport, or when the release scope requires it.

Run scoped tests in the current thread or delegate a bounded browser check.
Keep maintained tests in the repository and captures in declared local
operational storage. Link actual per-engine outcomes in the current effort,
including unavailable browsers and relevant failures.
