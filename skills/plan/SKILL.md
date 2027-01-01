---
name: plan
description: Break a scope into sequenced tasks from an issue or description, with optional authorized execution.
disable-model-invocation: true
---

# Plan

Start from the supplied task, issue or existing plan. Read a named GitHub issue
using the active host and the [read fallback](../../references/_shared/gh-fallback.md).
If the issue cannot be fetched, use its supplied description or ask for the
issue body. Text descriptions need no GitHub access.

Reuse the existing [workspace](../workspace/SKILL.md) plan or Page and any
available findings. The [plan template](assets/plan.md)
is optional. Record acceptance criteria, dependencies, decisions and tasks.
For database or frontend work, link the applicable [sketch](../sketch/SKILL.md).
Label tasks and checks by repository when needed. Identify independent work and
preserve material scope decisions. Create GitHub issues for tasks only when
that external action is authorized.

A planning-only request ends with the plan. For `plan-and-execute` or an
explicit request to also implement, continue directly from the plan through
[implementation](../implement/SKILL.md), applicable validation and the
authorized delivery using the [development guide](references/development-phases.md).
