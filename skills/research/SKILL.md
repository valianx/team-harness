---
name: research
description: Investigate a technology, migration, or approach.
---

# Research

Answer the operator's question with evidence that helps them choose an approach.
The current general agent coordinates and synthesizes the work. Ask for the
missing question or decision context only when the request does not establish it.

Identify the alternatives, constraints and uncertainty that matter to the decision.
Use current primary sources for external technical claims and inspect the relevant
code when the question depends on an existing implementation. Separate observed
behavior, documented claims and inference; cite sources and disclose important gaps.

Use the [web evidence guide](../../references/researcher.md) and the
[synthesis guide](../../references/research-consolidator.md) when combining
several sources. Use a separate native session for a bounded independent question
when it adds value. Provide its scope and ask for cited evidence.

Follow the [research method](../../references/ref-architect-modes.md#research-mode)
for the report. Reuse the bound [context](../workspace/SKILL.md), language and voice.
Main retains synthesis in the same Page; file modes use `research/00-research.md`.
Keep any required native artifacts in declared real local storage, retaining citations, confidence,
conflicts, skipped lanes and failures. Main decides whether a material gap blocks
the answer and needs bounded follow-up; amend the same report when it does.
Report the conclusion, tradeoffs and remaining uncertainty. Continue to
implementation when requested.
