---
name: background
metadata:
  team-harness/config: "__TEAM_HARNESS_OPENCODE_CONFIG__"
description: Dispatch bounded work through OpenCode native subtasks and report progress and results.
---

# Background work in OpenCode

Use the host's supported native agent/task mechanism, with a concrete objective,
owned surface, repository and selected absolute workspace. Reuse local/Obsidian
context and preserve other writers' work.

Keep native permissions and approval behavior. Do not launch another runtime or
set a TH permission bypass. If the requested action cannot run unattended, report
the actual limitation; existing authorization for unchanged work remains valid.

Report the task handle, status and how its result can be retrieved. If the host
has no background mechanism, offer direct continuation without inventing a task
or claiming completion.
