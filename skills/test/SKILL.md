---
name: test
description: Design and run tests for a feature or component.
---

# Test

Resolve the requested behavior and acceptance checks. Reuse the bound
[workspace](../workspace/SKILL.md) when the task has one. Ask for the intended
feature only when distinct candidates would change what gets tested.

Select tests and checks with the [testing guide](../../references/tester.md).
Use the [testing references](../../references/testing-refs/_index.md) for the
affected boundary. Look for frontend changes from the diff and project manifests.
Include browser, accessibility or visual evidence when the behavior needs it.
Use a relevant upstream test design, review or trace method from
[upstream tools](../spec/references/upstream-tools.md) when it answers a concrete
question. Reuse existing evidence.

Write warranted regression tests and run focused checks through the current
client. Report what ran, the result and coverage limits. Retain useful evidence
in the selected Page or `03-testing.md` when a working context exists.
