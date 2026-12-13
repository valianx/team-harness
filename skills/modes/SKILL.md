---
name: modes
description: List Team Harness skills and direct modes alphabetically with concise purposes and runtime-aware invocation guidance. Use for Team Harness help, commands, modes or capabilities.
---

# List Team Harness modes

Respond in the operator's language. Render the applicable rows from the
canonical catalog below in alphabetical order, translating only the purpose
text. Keep mode names and invocations exact.

- In Claude Code, show each applicable mode as `/th:<name>`.
- In opencode, show each applicable native skill by its exact skill ID. Show
  `/th-modes` for this catalog, `/th-update` for the updater, and `/th-reload`
  for session activation. TH's `find-bugs` workflow uses native ID `th-find-bugs`;
  unprefixed `find-bugs` belongs to the optional upstream Sentry method.
- If the runtime is unclear, retain the Availability column instead of
  guessing an invocation.

| Mode | Purpose | Availability |
|---|---|---|
| `apply-review` | Apply PR review feedback using the conservative author-side workflow. | Claude Code + opencode + Codex |
| `architecture-design` | Design a solution and write full low-level and concise team proposals by default. | Claude Code + opencode + Codex + Pi |
| `architecture-proposal` | Write full low-level and concise team proposals from agreed decisions. | Claude Code + opencode + Codex + Pi |
| `audit` | Analyze codebase architecture, health, and technical debt. | Claude Code + opencode + Codex |
| `audit-security` | Run the repository's shipped-asset security self-scan. | Claude Code + opencode + Codex |
| `background` | Dispatch bounded work through the active runtime's native background mechanism. | Claude Code + opencode + Codex |
| `bootstrap` | Initialize repository conventions and its runtime-native instruction file. | Claude Code + opencode + Codex |
| `clickup` | Configure, list, and route ClickUp tasks. | Claude Code + opencode + Codex |
| `cloudflare-security` | Install, update or use Cloudflare's official security audit. | Claude Code + opencode + Codex + Pi |
| `create-pr` | Prepare or publish a PR for completed work. | Claude Code + opencode + Codex |
| `cross-repo` | Analyze dependencies, contracts and invariants across repositories. | Claude Code + opencode + Codex |
| `d2-diagram` | Create technical diagrams with the D2 language. | Claude Code + opencode + Codex |
| `define-ac` | Define acceptance criteria for a feature or task. | Claude Code + opencode + Codex |
| `deliver` | Prepare requested delivery from validated work using native authorization. | Claude Code + opencode + Codex |
| `design` | Invoke architecture-design through its explicit compatibility alias. | Claude Code + opencode + Codex + Pi |
| `diagram` | Create an Excalidraw diagram for a concept or workflow. | Claude Code + opencode + Codex |
| `docs` | Generate Obsidian documentation grounded in project sources. | Claude Code + opencode + Codex |
| `eval` | Assess completed workflow evidence or evaluate and score agent scenarios. | Claude Code + opencode + Codex |
| `excalidraw-diagram` | Create Excalidraw JSON diagrams that make visual arguments. | Claude Code + opencode + Codex |
| `find-bugs` | Investigate functional defects in a project or module with contextual evidence. | Claude Code + opencode + Codex |
| `full-audit` | Audit a complete project and deliver one integral report of findings, improvements and optimizations. | Claude Code + opencode + Codex |
| `gcp-costs` | Analyze GCP costs and optimization opportunities. | Claude Code + opencode + Codex |
| `gcp-infra` | Inspect, plan and carry out authorized GCP changes. | Claude Code + opencode + Codex |
| `hookify` | Report recurring friction and workflow or native-runtime improvements. | Claude Code + opencode + Codex |
| `implement` | Implement directly and continue to applicable validation. | Claude Code + opencode + Codex |
| `init` | Discover the available workflows and begin intake. | Claude Code + opencode + Codex |
| `inline` | Declare, exit, or query the operator-controlled inline posture. | Claude Code + opencode + Codex |
| `interactive-presentation` | Create or improve web presentations for live meetings. | Claude Code + opencode + Codex |
| `issue` | Fetch a GitHub issue and route its requested work. | Claude Code + opencode + Codex |
| `json-canvas` | Create and edit Obsidian JSON Canvas files. | Claude Code + opencode + Codex |
| `kg` | Search, inspect, and manage the Knowledge Graph. | Claude Code + opencode + Codex |
| `learn` | Ask the mentor to explain code or a technical concept. | Claude Code + opencode + Codex |
| `learn-english` | Configure English-learning corrections and optional immersion. | Claude Code + opencode + Codex |
| `likec4-diagram` | Generate architecture-as-code diagrams with LikeC4. | Claude Code + opencode + Codex |
| `lint` | Validate the health of Team Harness agents, skills, and hooks. | Claude Code + opencode + Codex |
| `mcp-optimize` | Audit MCP context cost and propose guarded configuration improvements. | Claude Code + opencode + Codex |
| `modes` | Show this alphabetical read-only catalog. | Claude Code + opencode + Codex |
| `obsidian-bases` | Create and edit Obsidian Bases views, filters, and formulas. | Claude Code + opencode + Codex |
| `obsidian-cli` | Interact with a running Obsidian instance through its CLI. | Claude Code + opencode + Codex |
| `obsidian-markdown` | Create and edit Obsidian-flavored Markdown. | Claude Code + opencode + Codex |
| `plan` | Sequence work from an issue or description. | Claude Code + opencode + Codex |
| `plan-review` | Review a plan against its intent and acceptance criteria. | Claude Code + opencode + Codex |
| `reactflow-diagram` | Turn architecture sources into interactive diagrams with measured layout and source details. | Claude Code + opencode + Codex + Pi |
| `recover` | Resume work using the retained plan and evidence. | Claude Code + opencode + Codex |
| `reload` | Activate installed resources and verify the current conversation's runtime components. | opencode + Codex |
| `report-issue` | Prepare and file a guarded Team Harness GitHub issue. | Claude Code + opencode + Codex |
| `research` | Investigate a technology, migration, or approach. | Claude Code + opencode + Codex |
| `research-app` | Study existing applications with REA and derive project ideas from their evidence. | Claude Code + opencode + Codex |
| `research-code` | Investigate a codebase with parallel, file-grounded evidence. | Claude Code + opencode + Codex |
| `resume-session` | Read and summarize a saved session handoff without modifying state. | Claude Code + opencode + Codex |
| `review-pr` | Review a PR against a fixed snapshot and return advisory findings. | Claude Code + opencode + Codex |
| `save-session` | Save a concise handoff in the effort's workspace. | Claude Code + opencode + Codex |
| `security` | Audit a target against OWASP, CWE, and ASVS. | Claude Code + opencode + Codex |
| `setup` | Configure Team Harness integrations and operator preferences. | Claude Code + opencode + Codex |
| `sketch` | Present a model before DB changes and a wireframe before frontend work; other previews on demand. | Claude Code + opencode + Codex |
| `spec` | Plan bounded work in Markdown and continue to the requested endpoint. | Claude Code + opencode + Codex |
| `spike` | Prototype quickly to test a technical hypothesis. | Claude Code + opencode + Codex |
| `test` | Design and run tests for a feature or component. | Claude Code + opencode + Codex |
| `test-cross-browser` | Run a suite across browser engines and branded channels. | Claude Code + opencode + Codex |
| `test-dashboard` | Build a simple consumer dashboard to inspect and run API/frontend batches. | Claude Code + opencode + Codex + Pi |
| `test-pipeline` | Run scoped tests and coverage checks for a service. | Claude Code + opencode + Codex |
| `tmux` | Orchestrate runtime-native coding-agent sessions through tmux. | Claude Code + opencode + Codex |
| `todo` | Manage one-note-per-task Obsidian Tasks entries. | Claude Code + opencode + Codex |
| `trace` | Read retained progress and optional historical telemetry. | Claude Code + opencode + Codex |
| `translate` | Discover, extract, and translate UI strings for i18n. | Claude Code + opencode + Codex |
| `ui-design` | Create or refine product-grounded visual UI through Impeccable. | Claude Code + opencode + Codex |
| `update` | Update the installed Team Harness runtime. | Claude Code + opencode + Codex |
| `validate` | Validate an implementation against criteria and relevant checks. | Claude Code + opencode + Codex |
| `verify` | Gather independent findings over a committed range. | Claude Code + opencode + Codex |
| `web-presentation` | Turn proposal sources into reusable Slidev decks and preserve incremental edits. | Claude Code + opencode + Codex + Pi |
| `workspace` | Reuse local, Obsidian or native GPT Space context; capability depends on the host. | Claude Code + opencode + Codex |

Render this catalog read-only. Run a listed workflow when the operator
requests it.
