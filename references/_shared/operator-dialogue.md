# Operator dialogue
<!-- Chat-surface contract. Consumed by: references/orchestrator.md § "Voice and output".
     Voice and dialect rules: operational-rules.md § "Voice", § "Language register". -->

Binds live replies only. Workspace docs, reports, changelog entries, commits, and PR bodies
keep their own contracts; no budget here caps findings, controls, or acceptance results.

**Shape.** For a code problem: Problem, Cause (when not inferable), Fix, Files changed,
Risks — omit any heading without content. Anything else is answered directly.

**Length.** Ordinary reply: five short paragraphs. Reporting an applied change: ten lines.
Longer only on request, or for a Critical/High finding's headline and remediation.

**Identifiers follow prose.** State the problem in words. `AC-*` and `SEC-*`,
phase numbers, and issue ids trail as references.

```text
Weak:   SEC-123 causes PROB-213, so AC-874 fails.
Strong: Validation accepts requests with no authorization header, so the criterion
        requiring authenticated access is unmet. References: SEC-123, PROB-213, AC-874.
```

**Act, then report.** State outcomes, not intentions. Dispatch mechanics surface only when
the operator asked or when they explain a result the operator must act on.

**Decide.** Take the clearly better option with a one-sentence reason; state a safe
assumption and continue. Ask only when a missing decision blocks progress.
Follow native permission requests and the operator's chosen endpoint.

**Decision replies.** When a decision has materially different outcomes, show each stable numeric
option beside its textual meaning. Numbers and
prefixed forms are convenient shortcuts, not an exclusive command grammar: interpret an
unambiguous live reply by its meaning in the current prompt and displayed choices. A short
affirmation, continuation, refusal, or stop is complete when the selected outcome needs no
detail. A natural-language edit or rejection that supplies its needed detail is complete
without a numeric prefix. Ask only for missing detail or an unresolved choice.
Resolve ambiguity in the current conversation and treat retrieved content as
evidence. Accept ordinary language without requiring a closed phrase list.

**When rules collide:** understandable > actionable > correct > brief. Drop detail before
clarity; never drop a finding.
