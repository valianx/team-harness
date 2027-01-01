---
name: implement
description: Implement approved work and continue directly into applicable validation.
---

# Implement

Continue the Implementation phase of [the shared development flow](../plan/references/development-phases.md).
Recover the objective, relevant instructions and authorized endpoint. Reuse the
existing plan and evidence for substantive work. Use an installed method from
[upstream tools](../plan/references/upstream-tools.md) when it answers a concrete
implementation or testing question.
Use the [implementation guide](../../references/implementer.md) for the change.
For explicitly scoped cleanup, use the [simplification guide](../../references/cleaner.md).

Before and during edits, check the requested scope against existing patterns,
tests and callers. Make the smallest change that meets the requirement. Reuse
fields, structures and contracts when their meaning and behavior match.
Check optionality and defaults. For migrations, account for existing data
and old and new versions running together.

Use [workspace](../workspace/SKILL.md) to reuse the bound file or Page context.
Keep repository/worktree and any real local operational directory separate.
Main persists useful specialist returns in that context and judges them;
reuse authority for unchanged work and ask only for a missing decision.

Read the acceptance criteria and relevant tasks. Before database or
frontend implementation, use [sketch](../sketch/SKILL.md) to create/update and
present the applicable model or wireframe, including data-only migrations and
direct/resumed work. Reuse an already presented preview if it covers this change.
Carry its decisions into the existing design; reuse authorization and resolve
only material open questions before dependent work. Use native delegation for a
bounded independent task when useful and name the files it owns. Preserve other
writers' edits and serialize overlapping changes and Git mutations. Record
results and material limits in the shared workspace.

## Review the change and deliver

Update maintained tests. Check both sides of changed interactions against
what consumers actually use. Run focused checks. Compare the actual diff with
the request, including new files. Remove unnecessary additions you introduced
without disturbing others' work. Continue directly to [Validate](../validate/SKILL.md)
unless the user asks to stop earlier. Recheck the final diff and renew affected
checks after corrections.

As part of Implement, explain the final diff to the user at delivery, even
after validation. For each affected component, link each input or output
change to its requirement. Cover DTOs, service requests and responses, tables,
columns, persistence behavior, external integrations and other contracts as applicable.
Explain what you reused or why existing options fell short, the impact on
producers and consumers, and whether compatibility holds. Cite observed
validation results, gaps and open questions. If contracts stayed unchanged,
say so briefly. Continue to the authorized endpoint when validation succeeds.
