---
name: spec
description: Plan a change in Markdown and carry it to the requested endpoint with the same principal agent.
---

# Spec

Use spec when a change benefits from written acceptance criteria, technical
decisions or a task sequence. A small change can start at implementation.
Read the repository's instructions and recover the current goal, endpoint,
plan and evidence. Existing work enters at the first missing outcome.

Use the bound [workspace](../workspace/SKILL.md) and keep one plan in the
operator's language. Reuse the existing Page or `01-plan.md` and its source
association. The [plan template](assets/plan.md) is optional. Capture constraints,
observable acceptance checks, relevant decisions, remaining tasks and links to
current evidence. Use upstream methods only when a specific question justifies
them. Leave any project-owned OpenSpec workflow and files to the project's own
instructions.

For database changes and frontend work, present or reuse the applicable data
model or wireframe through [sketch](../sketch/SKILL.md). Link the result and
record material design decisions in the plan.

When the request ends at planning, deliver the plan. When implementation is
in scope, continue through [implement](../implement/SKILL.md),
[validate](../validate/SKILL.md) and the authorized delivery endpoint. Maintain
the same plan and use the [shared development guidance](references/development-phases.md)
for evidence, independent review and PR preparation. Delegate independent
questions or isolatable work when the result is worth the extra coordination.

For a change spanning repositories, label tasks and evidence by repository and
test producers before adapting their consumers. Use a branch or fixture at a
known revision to verify the contract when possible. Each repository keeps its
own changes, checks and authorized PR. Keep the plan in its original home and
link the branches and PRs as they become available.
