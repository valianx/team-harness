# Deterministic Quality Runner

The maintained quality-runner guide lives with the `plan` skill and supplies
the shared workflow reference to all four clients.

[Quality runner reference](../skills/plan/references/quality-runner.md)

This file remains a repository-facing pointer for contributors. The runner
itself is a diagnostic evidence tool: it records exact checks against one
clean candidate and computes CRAP in measure-only mode when a selected project
adapter provides matched complexity and coverage inputs. It does not select
tools, install dependencies, edit source, or decide whether a change should be
merged.
