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

Use [spec](../spec/SKILL.md) to capture acceptance criteria, dependencies and
tasks in one workspace plan. Label work that can proceed independently and
preserve material scope decisions. Create GitHub issues for tasks only when
that external action is authorized.

A planning-only request ends with the plan. For `plan-and-execute` or an
explicit request to also implement, continue directly from the plan through
implementation, applicable validation and the authorized delivery.
