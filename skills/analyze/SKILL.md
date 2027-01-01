---
name: analyze
disable-model-invocation: true
description: Manual analysis of a proposed change or defect. Use only when the user explicitly invokes Analyze to investigate scope, affected consumers, causes or contract reuse.
---

# Analyze

Proceed only when the user explicitly invokes Analyze in chat.
Work read-only in the current chat. Recover the goal, exclusions, constraints
and prior decisions from relevant task and project context. Check nearby
patterns, tests and actual behavior. Separate evidence from assumptions.

Before reusing or adding a field, trace the schema, DTO, mappings, contract
and consumers. Check meaning, units, lifecycle, nullability and visibility.
Reuse only a semantically equivalent, compatible field. Otherwise explain
the gap and the smallest compatible change.

Summarize scope, evidence, affected consumers, verifiable outcomes and material
questions briefly for Implement or Review PR. For analysis alone, stop there.
Do not create a plan or edit files.
