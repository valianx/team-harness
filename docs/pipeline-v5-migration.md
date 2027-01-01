# Pipeline v5 compatibility

The [migration plan](decisions/direct-development.md) describes the current
workflow. Historical records can inform a new session without reactivating
old gates or rebuilding a journal.

## Existing workspaces

Reuse the original workspace and compare its plan and handoff with Git.
Reference existing project requirements when relevant. Keep independently
installed tools and their files intact. If work remains, continue with
`implement` or use `plan` to sequence agreed tasks. The user can explicitly
choose `analyze` to investigate unresolved questions. To inspect a
handoff without taking action, use `resume-session`.

## Historical tools

Earlier record validators, transition helpers and the original comparison
fixtures remain available in Git at `887f1202`. Current clients do not ship
the old control plane. Use the [comparison protocol](benchmarks/pipeline-baseline.md)
for new measurement proposals.
