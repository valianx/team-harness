# How it works

Team Harness supplies a way of working to Claude Code, Codex, OpenCode and Pi.
The native general agent remains the coordinator; its host provides permissions,
execution, sandboxing, sessions and approvals.

## Entry point: choose a workflow with your general agent

Read the currently installed skill. The user can explicitly select `analyze`
in chat to investigate scope and evidence. The agent does not select it
automatically. Use `plan` for written tasks,
`implement` for a clear task, `review-pr` for reviewing an
existing PR and `create-pr` for preparation/publication. A PR URL alone does
not distinguish reviewing, resolving comments or merging; the request does.

## Development work

Analysis, planning, implementation, validation and publication share one objective
and the existing workspace. Read the [development reference](../skills/plan/references/development-phases.md)
for expected inputs, selected tools, outputs and evidence. The current agent
carries authorized work through to its requested endpoint.

Analysis examines existing behavior, evidence, consumers and reusable contracts,
then returns scope, verifiable criteria and material questions. An analysis-only
request ends there. Planning records useful tasks and decisions. Implementation
produces the product changes and maintained tests. Validation runs the selected
checks, provider assessments and reviews, preserving their scope and limits.
Publication checks artifact hygiene and performs the authorized `create-pr`
action. Reuse approved
decisions, clarify only missing choices or changed effects, and delegate
independent tasks with explicit ownership when that improves the work.

## Other skills

Research, docs, test-pipeline, audit, learning and diagrams remain available
through their skills. Read only the flow needed. They share the workspace method.

## Bug-fix flow (type: fix and type: hotfix)

Reproduce or gather evidence, establish the cause, apply a focused correction and
verify the affected property. Severity informs investigation; it does not select
an authorization lane.

## Resume any time

Use `resume-session` for a read-only brief and `recover` to continue.
Read the saved plan and compare its remaining work with the actual Git state.

## What the workflow contributes

Written intent, coherent tasks, specialist expertise, independent review and
delivery hygiene. Reviewers recommend from partial context; Main evaluates the
evidence, verifies corrections and continues the authorized objective.

## What ships

Skills, role contracts, native adapters, optional observational hooks and
installation tools. Workspace notes use Markdown in the chosen local or
Obsidian home. Database changes always get a data model and frontend work a
wireframe before implementation; other sketches remain on demand. Voice/language preferences
remain native settings. Remote memory is optional and is never required by a flow.

The native agent retains the task and uses the host's permissions, isolation and session controls.

## Verification

Run checks appropriate to the behavior and repository requirements. Review the
candidate independently, preserve findings and coverage limits, and verify real
fixes. Include verification results and remaining limits in the PR.
