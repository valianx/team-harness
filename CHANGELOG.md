# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [4.4.0] - 2027-01-01

### Changed

- Select `analyze` explicitly for a read-only assessment of scope, existing contracts and affected consumers. Use `plan` for written tasks or start with `implement` for a clear change.
- `implement` now checks contract reuse and explains input and output changes, compatibility and validation evidence at delivery.
- Test Dashboard includes a dark, offline results template with filters, expandable evidence and explicit coverage gaps.

### Removed

- Retired the `spec` skill and the separate intake guide.

## [4.3.0] - 2026-12-13

### Changed

- Start using skills after native installation on Claude Code, Codex, Pi and OpenCode. Setup now handles individual preferences on demand.
- OpenCode installs without a questionnaire or optional tool probes. To register integrations, explicitly pass `--context7` or `--memory-url URL` to apply. Environment variables alone no longer select servers.

## [4.2.3] - 2026-12-13

### Fixed

- Codex updates skip MCP inventory and validation, including during automatic reload. Existing server settings stay untouched.

## [4.2.2] - 2026-12-13

### Changed

- Share committed change evidence and focused check selection across PR review, local verification and security audits.
- Keep legacy review packages available for existing callers. Direct reviews no longer require packaging or aggregation.

### Fixed

- Count edited lines on verified mirrors from the complete Git comparison so renames retain their original context.

## [4.2.1] - 2026-12-13

### Changed

- Select security checks by the behavior changed in a PR. Scope defect analysis by affected components and evidence.

## [4.2.0] - 2026-12-13

### Changed

- Run skills in the current chat and load specialist guidance from Markdown references as needed.
- Choose models and reasoning effort in each client. Updates preserve user preferences.

### Removed

- Retired Team Harness agent registration, worker model profiles and role generators across Claude Code, Codex, OpenCode and Pi.

## [4.1.0] - 2026-12-13

### Changed

- Review PRs at the remote head in the current chat without creating a review workspace. Save a Markdown draft on request.
- Edit guidance without maintaining word ceilings or avoiding retired phrases in migration notes.

### Fixed

- Recognize the shipped Claude hook commands during security audits while still warning on chained commands.

## [4.0.0] - 2026-12-13

### Changed

- Use `implement` for direct changes or `spec` for one Markdown plan, with independent local verification available on demand.
- Review PRs in the current chat with one checklist for correctness, architecture, security, acceptance and finding verification.

### Removed

- Retired the Pipeline workflow, its dedicated aliases and the five separate PR review roles.
- Team Harness no longer requires OpenSpec or manages its lifecycle.

## [3.60.6] - 2026-12-13

### Changed

- PR review now resolves the status and next action together. Local verification checks each finding location once when determining delta scope.
- Workspace selection and binding share mode definitions. Setup packaging uses one relative path per resource. Batch validation reuses the dependency graph, and the security scanner exercises its manifest reader with an isolated fixture.

## [3.60.5] - 2026-12-13

### Changed

- The Go installer and Node migration tool share one model tier catalog. Existing model selections and fallback rules stay the same.

## [3.60.4] - 2026-12-13

### Changed

- OpenCode installs six setup resources from their shared sources at the same paths. The Go installer omits Pi's standalone package.

## [3.60.3] - 2026-12-13

### Changed

- Clarify where to edit shared skills and client adapters while preserving generated files and installation paths.

## [3.60.2] - 2026-11-30

### Fixed

- Keep routine activation diagnostics out of update messages while retaining session reload and actionable errors.

## [3.60.1] - 2026-11-30

### Changed

- Build OpenCode from shared skill resources while preserving the installed layout.

## [3.60.0] - 2026-11-21

### Added

- Use `architecture-design` to review and revise detailed engineering and concise team proposals, exported as PDFs by default.

## [3.59.3] - 2026-11-20

### Changed

- Upgrade Codex specialists and the managed subagent fallback to GPT-6.2 Sol.

## [3.59.2] - 2026-11-12

### Fixed

- Use native read-only review alternatives without redundant attestations or blocking authorized work on missing coverage.

## [3.59.1] - 2026-11-12

### Fixed

- Reload the current session after updates where supported and always remind operators to reload other open sessions.

## [3.59.0] - 2026-11-12

### Added

- Complement Impeccable UI design with bounded Google web guidance through its official CLI.
### Changed

- TH update maintains selected integration dependencies while preserving unrelated tools and reporting partial outcomes.

## [3.58.0] - 2026-11-11

### Added

- Install, update and use Cloudflare security audits directly or through scoped security and full-audit workflows.

## [3.57.1] - 2026-11-09

### Changed

- Simplify Excalidraw authoring with focused guidance, native elbow defaults and optional connected tools.
- Review Excalidraw with measured findings, focused captures, safe edit proofs and compact reports, including labels inside frames.

## [3.57.0] - 2026-10-26

### Changed

- Generate reference-led diagrams with editable native connections, separate routes and border controls. Fixes #719

## [3.56.1] - 2026-10-25

### Fixed

- Preserve partial Codex preferences and reject unsupported update interpreters before installation changes.
- Bind OpenCode skills and method documents to the selected installation and correct packaged security scans.
- Keep review coordinates immutable and align maintenance guidance with current workflows.
- Keep diagram relationship labels visible and clickable above connection routes.

## [3.56.0] - 2026-10-25

### Changed

- Create compact source-led diagrams with autonomous composition comparison and visual revision before delivery.

## [3.55.0] - 2026-10-23

### Changed

- Keep diagram controls consistent across contextual visuals, with floating controls and stable 90% canvas framing.

## [3.54.0] - 2026-10-23

### Added

- Turn proposal sources into portable Slidev decks with reusable layouts and preserved incremental edits. Fixes #712

### Fixed

- Keep diagram connections visible while advancing presentation steps.

## [3.53.0] - 2026-10-23

### Added

- Turn documents, images, code and conversation into traceable interactive architecture diagrams with automatic layout. Fixes #711

## [3.52.0] - 2026-10-20

### Added

- Build a simple functional test dashboard in consumer projects with API, frontend and mixed batch guides.

## [3.51.1] - 2026-10-17

### Fixed

- Keep installation consistent across shells with verified downloads, safe help and correct custom-root updates.

## [3.51.0] - 2026-10-17

### Added

- Choose native worker models by workload or role in OpenCode and Pi while preserving the chat model and existing Pi conversations.

## [3.50.0] - 2026-10-17

### Added

- Inspect coding CLI installations without changes and choose a minimal Team Harness setup with optional capabilities.

## [3.49.0] - 2026-10-17

### Added

- Use Team Harness workflows and bounded native specialists in Pi with retained sessions, workspace preferences and usage receipts.

## [3.48.0] - 2026-10-17

### Added

- Use local, Obsidian or native GPT Space context throughout work with compatible preferences and immutable review captures.

## [3.47.1] - 2026-10-17

### Fixed

- Isolate OpenCode ownership across configuration roots and reject invalid configuration before installation writes.
- Honor scoped and provider-specific OpenCode updates when the global installation is already current.
- Align delivery preparation and Codex setup guidance with their actual native capabilities and model settings.
- Accept executable setup assets under group-writable POSIX checkout permissions.

### Security

- Lock hook build dependencies and use reproducible local compiler commands in CI.
- Reject symlink redirection through literal-backslash POSIX paths during installer writes and ownership checks.

## [3.47.0] - 2026-10-14

### Added

- Add eval retrospective to assess completed workflow evidence, omissions and improvements without rerunning the effort.

## [3.46.0] - 2026-10-13

### Added

- Add full-audit for one integral project report with bounded specialist analysis, shared evidence and improvements.

## [3.45.0] - 2026-10-13

### Changed
- Create or improve meeting web presentations with contextual design, more usable slide space and compact accessible controls.

## [3.44.0] - 2026-10-12

### Added
- Create or refine product-grounded UI designs through Impeccable with ui-design.

## [3.43.0] - 2026-10-12

### Added
- Research existing applications with REA Evidence and turn findings into project ideas through research-app.

### Changed
- Audit and find-bugs trace capabilities and state changes, reuse valid evidence and show unresolved observations.

## [3.42.11] - 2026-10-12

### Changed
- PR footers state whether a human check is required; automated checks and agent reviews can cover validation.

## [3.42.10] - 2026-10-12

### Changed
- Research specialists return read-only advice; Main decides follow-up and saves findings without a mandatory synthesis chain.

## [3.42.9] - 2026-10-12

### Fixed
- Local and CI release checks reject unchanged versions and missing metadata for distributed installer and bootstrap changes.

## [3.42.8] - 2026-10-12

### Added
- Contributors can reproduce bounded plan-review A/B studies with maintained tools, synthetic cases and honest quality/resource metrics.

### Changed
- Contributor guidance uses AGENTS.md; living specs preserve delivered intent while completed archive records are cleared from the repository.

## [3.42.7] - 2026-10-11

### Changed
- Plan acceptance checks prerequisites and scenario coverage; requested repair reviews preserve agreed guarantees and optional history.

## [3.42.6] - 2026-10-10

### Changed
- OpenCode cost tiering and alias resolution pin the current Sonnet and Haiku models, `anthropic/claude-sonnet-5-5` and `anthropic/claude-haiku-5-5`, alongside `anthropic/claude-opus-5-5`.

## [3.42.5] - 2026-09-29

### Changed
- Added the `write-documents` editorial guide for concise drafting and review, with source preservation and MIT attribution to avoid-ai-writing. Documentation and planning use the guide; documenter and documentation QA no longer require page or diagram quotas.
- Codex specialists and pipeline roles use GPT 6.1 Sol with their existing reasoning efforts; Astra remains available for the main chat.
- Setup and update migrate formerly managed generic subagent defaults to Sol 6.1/max with a backup, preserving the main chat model and custom fallback pairs.

## [3.42.4] - 2026-09-27

### Changed
- Pipeline QA, security and tester use concise assignments, scoped context and existing evidence; workflow handoffs preserve independent coverage instead of commissioning equivalent reviews.
- Spec uses shared phase sequencing and reuses provider resolution and workspace results while retaining TEA, Superpowers and OpenSpec verification.
- PR descriptions end with a single descriptive true/false risk flag in the PR's language, based on the coordinator's judgment.

### Fixed
- Selecting Approve, Request changes or Comment only confirms publication of the previewed review, including the selected verdict, without a second approval prompt.

## [3.42.3] - 2026-09-24

### Changed
- Spec resumes existing work and shares test execution and assessments across provider stages, validation and PR preparation; repeated checks need a concrete reason.
- Local reviewers receive focused questions and existing evidence. Native read-only roles replace repeated profile attestations, broad preliminary context reading and mandatory CLI recovery attempts.

## [3.42.2] - 2026-09-24

### Fixed
- PR-review directories inherit native filesystem permissions instead of imposing owner-only access that blocks sandbox reviewers on Windows with Python 3.13.
- PR reviews retain completed findings, drafts and evidence when the PR changes or publication fails; reconciliation stays scoped and the operator still confirms publication.

## [3.42.1] - 2026-09-23

### Fixed
- Design presents functional content before technical detail without requiring audience role labels in headings or format explanations.

## [3.42.0] - 2026-09-23

### Changed
- Design delivers one solution proposal for product and development, with functional content first and technical detail afterward.

## [3.41.2] - 2026-09-23

### Fixed
- Preserve Windows installer arguments and custom MCP headers; derive setup metadata from the selected plugin version.
- Remove retired generated assets and confine retained hook outputs while recognizing native Claude completion events.
- Report failed quality probes accurately and align active setup and workflow guidance with native advisory coordination.

## [3.41.1] - 2026-09-22

### Changed
- Keep spec lightweight with principal execution and independent reviewers; group useful pipeline work and reuse native sessions and evidence.

### Fixed
- Remove obsolete specialist contracts and report prerequisites; align test ownership and delivery with shared skills.

## [3.41.0] - 2026-09-22

### Changed
- Use GPT-6 Luna/max for bounded Codex specialists and the generic fallback, preserving Astra/xhigh and custom model choices.
- Update OpenCode's Anthropic Opus pin to 5.5 and document native Claude Code alias requirements.

### Fixed
- Migrate prior managed fallback pairs with backups and idempotence, including native Windows configuration writes.

## [3.40.0] - 2026-09-22

### Changed
- Present a data model before database changes and a wireframe before frontend work across development flows.
- Justify new persisted fields with their requirement, producer, consumer and reuse alternatives before implementation.
- Compare delivery with agreed previews during validation, preserving local or Obsidian workspaces and existing authorization.

### Fixed
- Prepare release, platform checks and publication identity before delivery, and report provider coverage and completion accurately.
- Restore Windows path/configuration parity and isolate portable test fixtures from user settings.

## [3.39.0] - 2026-09-21

### Added
- Four development phases with expected outputs and visible tool evidence in the existing workspace plan.
- Real CRAP measurement guidance with candidate identity, partial scope and missing metrics kept explicit.

### Changed
- Development entries reuse intent and evidence through the requested endpoint across Codex, Claude Code and OpenCode.
- Implementation continues directly into applicable validation unless the operator explicitly requests an earlier stop.
- TEA spans design, selected implementation methods and validation through its installed upstream workflows.
- Phase handoffs preserve advisory reviews, native permissions, archive before final review and clean PR contents.

## [3.38.1] - 2026-09-21

### Fixed
- Keep routine update summaries focused on the installed version and actual result across Claude Code, Codex and OpenCode, without generic restart or reconnect advice.
- Preserve detailed activation evidence for diagnostics and report concrete failures or operator actions without treating missing visibility or a Python PATH lookup as a restart requirement.
- Bind review freshness to snapshot identity, confine regression probes to their review run, and restore regression evidence on Windows.
- Resolve physical workspace ancestors, keep quality checks bound to the selected repository and prepared dependencies, and report malformed reviewer data as an input error.
- Route visual skills through the shared workspace and active skill resources; keep GCP cost analysis coordinated by the current agent and align the security self-scan with its actual checks.
- Give Windows-specific dependency guidance and recognize supported Python launchers in OpenCode setup.
- Serialize installer removal records with portable path separators on Windows.

### Removed
- Disconnected OpenCode context hooks and orphan installer migration/selection code. OpenCode retains its registered native workflow guide, workspace discovery and language/voice preferences.

## [3.38.0] - 2026-09-21

### Added
- Project and module `find-bugs` diagnosis with Semgrep CE candidates and contextual verification.
- Shared preparation for selected Semgrep CE, dependency-cruiser, Knip and Sentry capabilities through their upstream owners.

### Changed
- Architecture audit records component interactions, quality scenarios, evidence and unverified coverage using arc42 and ATAM guidance.
- PR review can reconcile captured Semgrep evidence and use Sentry's installed method within the existing reviewers, finding ledger and verifier.
- Inline review reports factual evidence through `summary`; `gate` remains an alias and no longer computes publication readiness.

### Fixed
- Preserve reviewer locations expressed as `path`/`line` or structured evidence without inventing criterion coverage.
- Avoid false executable-mode drift on native Windows and support long paths in isolated PR snapshots without changing global Git settings.

## [3.37.0] - 2026-09-21

### Added
- Spec prepares OpenSpec, TEA and Superpowers through their official installers and reuses healthy installations.

### Changed
- Workspace and PR guidance keep task-only artifacts out of consumer commits while retaining necessary project assets.

## [3.36.0] - 2026-09-21

### Added
- Integrate upstream TEA and Superpowers into spec stages with shared local or Obsidian working reports.

### Changed
- Require OpenSpec implementation verification before completing and archiving changes.

### Fixed
- Keep provider-owned assets out of TH packages, including flat OpenSpec commands for OpenCode.

## [3.35.0] - 2026-09-20

### Changed
- Workflows use native coordination and permissions, with advisory reviews and shared local or Obsidian context.
- Setup and update no longer require nesting depth, remote memory or a restart for reloadable workflow changes.

### Fixed
- Review consolidation preserves duplicate findings and location evidence; preflight leaves tracked files unchanged.
- Auxiliary workflows use native tools and the selected workspace; historical pipeline records remain readable.
- Windows bootstrap forwards supported directory options; update preserves UTF-8 instructions and operator text.

### Removed
- Retired Claude installer paths, remote flow telemetry and TH lease, gate-token and security-floor requirements in current workflows.

## [3.34.0] - 2026-09-20

### Added
- Shared `workspace` skill for substantive direct work and TH workflows, respecting the configured local or Obsidian mode across Claude Code, Codex and OpenCode without Context Harness.
- Workspace context notes share Markdown (`.md`) in both modes without a universal template or mode-specific frontmatter; operational artifacts and deliverables retain their required formats.
- On-demand `sketch` workflow previews proposed work in direct tasks and OpenSpec as well as pipeline, preserving Markdown/Mermaid sketches and HTML UI wireframes without adding a gate.

### Fixed
- Workspace consumers reuse the effort across sessions and worktrees, preserve source bindings in handoffs, and resolve workspace examples and discovery through the selected home. Read-only flows remain read-only.
- Remove the stale generated confirmation gate from save-session adapters while preserving native permissions and the owning flow's write scope.

## [3.33.1] - 2026-09-20

### Fixed
- OpenCode install/update preserve the selected general agent and register concise TH workflow guidance through native instructions. Uninstall preserves unrelated instructions and agent preferences, clearing a TH selection only when removing its owned agent.
- Codex init uses installed-definition verification and native read-only review without an extra session marker. Pipeline workspaces use Codex permissions, including Obsidian, without provisioning Claude settings.

### Changed
- Describe TH as workflows for the native general agent, preserving skill discovery, independent recommendations, voice/language preferences and canonical workspaces.

## [3.33.0] - 2026-09-19

### Changed
- GCP uses the current coordinator and clear authorization for the concrete plan, without nested orchestration or prescribed approval phrases. Validated scripts, independent review, impact analysis and native permissions remain.
- Inline reviews use the verified installed definition and native read-only role without an extra session marker or unavailable loaded-profile proof. Immutable targets and honest coverage remain.
- Pipeline measurements are optional; reusable fixtures and guidance remain, while execution results belong in the workspace. No live performance results are claimed.
- Reconcile and archive nine older OpenSpec changes, explicitly retiring superseded hook and benchmark obligations; remove five release fragments already incorporated in this changelog.

## [3.32.0] - 2026-09-19

### Changed
- Codex setup/update preserve native execution preferences instead of imposing a TH sandbox, approval, network or writable-root profile. Workspace/Obsidian routing, agent installation and reviewer read-only roles remain available.
- Audit and research run under the current general coordinator; saving an explicitly requested local handoff reuses that authorization. Shared verification and specialist-result contracts replace repeated procedure text.
- Remove unused activation metadata, disconnected Codex-hook fixtures and a superseded messaging probe while retaining current validators and useful historical conclusions.

### Compatibility
- Update reads the selected installation's receipt contract and converges retained TH domains. Existing native settings remain unchanged, including preferences written by older releases; changing those settings remains an operator/native-runtime action.

## [3.31.0] - 2026-09-19

### Changed
- Retire Team Harness permission and process guards, their exclusive launchers and disconnected adapters. Execution decisions now belong to the configured native runtime; installation does not alter the operator's permission settings or promise identical policies.
- Preserve workflow discovery, voice, language, workspace/Obsidian, session observations and recovery while removing the unused legacy Claude managed-block installer.
- Complete native PR-review coordination support: specialists supply recommendations, Main consolidates evidence, and an unused consolidator does not prevent readiness.

### Compatibility
- Team Harness no longer contributes additional deny/ask hook decisions. Current native policies remain authoritative. Existing user customizations and historical ownership migration remain intact.

## [3.30.1] - 2026-09-18

### Changed

- Retire the developer-mode replacement style and forced startup identity while retaining native-agent workflow discovery, specialist coordination, voice, language and workspace/Obsidian support.
- Setup and update stop copying the style and guide migration of existing selections while preserving customized files and unrelated settings. Execution guards remain unchanged.

## [3.30.0] - 2026-09-17

### Added

- Shared `create-pr` skill prepares and publishes pull requests across Claude Code, Codex, and OpenCode.

### Changed

- Direct, OpenSpec, and pipeline PR delivery reuse the skill to check scope, archive readiness, and publication state.
- Keep execution logs and scratch artifacts outside tracked product files while preserving maintained tools, tests, and specs.

## [3.29.9] - 2026-09-14

### Fixed

- Codex updates ignore unrelated feature names and display formatting while checking only Team Harness's required features.

## [3.29.8] - 2026-09-14

### Changed

- PR review uses native Main coordination, progressive context and risk-based assignments with fixed coverage obligations. Main consolidates every finding and records evidence-backed decisions; reviewer and verifier verdicts are advisory.
- PR-review readiness checks only selected roles. The compatibility consolidator is no longer required, and incomplete returns can receive one focused follow-up against the same snapshot.

### Fixed

- OpenCode's JavaScript migration now gives the PR verifier the same read-only permissions as the Go installer; the security scan covers the verifier without restricting implementation roles.
- Review-role filenames retain their read-only permissions through OpenCode installation and reverse migration, even with incomplete role metadata. Verifier coverage requires status-specific evidence, and legacy review routing loads the current workflow.
- OpenSpec archive guidance now keeps completed, verified changes and living specs in the delivery PR.

## [3.29.7] - 2026-09-14

### Fixed

- OpenSpec checks archive readiness and delivers code, living specs and the archived change together in the same PR.

## [3.29.6] - 2026-09-13

### Fixed

- PR review preserves UTF-8 evidence on Windows and reports invalid output clearly. Fixes #656.
- Windows review cleanup removes owned read-only Git snapshots after success or failure. Fixes #657.
- OpenSpec offers completion or retirement across runtimes and shows pending archives without requiring a PR. Fixes #658.

## [3.29.5] - 2026-09-10

### Fixed

- Orchestrators in Claude Code, Codex, and OpenCode explicitly evaluate specialist and adversarial findings as recommendations from limited context, choosing whether to accept, adapt, or reject a proposed remedy.

## [3.29.4] - 2026-09-10

### Fixed

- Reload covers all applicable Team Harness components and preserves valid activation evidence for unchanged definitions, without inferring restart requirements from missing controls or observations.
- Optional Codex snapshot aliases no longer request a restart when Windows cannot create them or an existing path is preserved.
- Codex intake and troubleshooting no longer require a new session after every install or update.

## [3.29.3] - 2026-09-09

### Fixed

- OpenSpec publishes PRs after complete reviews and verified blocker closure without requiring another reviewer pass.

## [3.29.2] - 2026-09-08

### Changed

- Reviews read relevant CLAUDE.md, README and referenced project docs before evaluating scenarios. Fixes #509.
- Default tests use hermetic fakes; real integrations are opt-in, and required omissions stay unverified. Fixes #474.
- Direct OpenSpec fixes can record bounded before/after evidence without a new runner. Fixes #617.

### Fixed

- Hook parity checks use bounded explicit stdin and preserve process failures. Fixes #619.
- Setup verifies permission writes, reports uncertainty and continues independent steps. Fixes #549.
- The delete guard catches plain, quoted or glob operands before combined recursive-force flags. Fixes #538.

## [3.29.1] - 2026-09-07

### Fixed

- Codex update resolves the discovered executable through parent directory junctions before pinning its native commands, preventing Windows aliases from failing convergence with `CODEX_BINARY_INVALID` after installation. Invalid targets still fail before update mutations.

## [3.29.0] - 2026-09-07

### Added

- The reload skill for Codex and OpenCode refreshes installed workflow instructions, attempts host-supported activation, and distinguishes verified runtime components from pending reconnect requirements while preserving the conversation. OpenCode also exposes `/th-reload`.

### Changed

- Successful Codex and OpenCode updates now follow installation verification with the reload workflow, so an on-disk update no longer implies that running hooks or agents changed.

### Fixed

- Local Codex reviews use verified activation of the selected reviewer profile instead of requiring a new conversation after every setup or agent sync.
- Inline review packages invoke the pinned OpenSpec CLI through Node on Windows instead of attempting to execute the npx batch shim directly.

## [3.28.1] - 2026-09-07

### Fixed

- Codex Windows hooks use PowerShell syntax instead of sending cmd batch commands to PowerShell, which caused both hooks to exit with parser errors. Native regression coverage executes the shipped commands in PowerShell 7 and Windows PowerShell.
- Codex setup and update install the bundled PR review verifier alongside the other 19 agents; regression coverage checks the complete packaged roster and repairs a missing verifier in both global and project scopes.

## [3.28.0] - 2026-09-07

### Added

- The spec lane offers local reviewer agents before PR publication, keeps findings in the operator workspace, and communicates spec revisions before repairing beyond approved intent.

### Fixed

- Bounded spec work can proceed across dependent repositories sequentially with one dated workspace plan instead of requiring a pipeline.

## [3.27.0] - 2026-09-07

### Added

- The spec lane keeps a concise work plan with progress and source links in the operator's configured workspace.

## [3.26.2] - 2026-09-07

### Fixed

- Codex updates on Windows continue verifying the new snapshot when the old-path alias cannot be created without a symlink privilege, and request a new thread instead of failing in the bridge domain.
- Domain-scoped update retries can preserve an optional snapshot alias without writing outside the approved domain.

## [3.26.1] - 2026-09-07

### Fixed

- Windows updates can atomically replace existing Claude managed instructions without an empty backup-path error.
- PR reviews on Windows can prepare and manage verified artifacts using native directory handles.

## [3.26.0] - 2026-09-06

### Changed

- Critical Codex agents use GPT-6 Astra with xhigh reasoning, while bounded roles retain GPT-5.6 Luna at max.

## [3.25.0] - 2026-09-05

### Fixed

- Codex hooks use a native Windows command override and preserve deterministic denials without requiring Bash.

### Added

- PR reviews can compare bounded base/head assertion evidence to investigate suspected regressions.

### Changed

- Coordinators repair operational blockers autonomously when approved deliverables and authority remain unchanged.

## [3.24.1] - 2026-09-04

### Changed

- Align residual pipeline guidance with v5 OpenSpec ownership and causal recovery.

### Fixed

- Exclude temporary OpenCode test bundles from packaged hook assets.

## [3.20.15] - 2026-09-02

### Changed

- Codex updates now converge post-install state in one bounded pass and accept short runtime decisions, while binding execution to the installed snapshot, exact hook artifacts, and the approved runtime delta.

## [3.20.5] - 2026-08-25

### Fixed

- OpenSpec derived artifacts now acquire one permanent per-service dispatch
  binding under the same atomic lock used by repair. Every fresh specialist
  dispatch verifies the exact plan, quality-manifest, and shard hashes;
  concurrent repair returns busy, post-seal repair is ineligible, and stale
  packets cannot be normalized by silently rehashing and resending them.
- Implementation-or-later specialist silence now closes through a deterministic
  liveness lease: one token-bound probe, one possible renewal, interrupt-first
  declared-path audit, and at most one clean fresh same-role replacement.
  Partial progress and a second silent attempt block without concurrent writers
  or a local coordinator fallback.
- OpenSpec implementation entry can now repair missing or damaged derived
  plan/shard/quality/overlay artifacts without reopening Design when isolated
  regeneration from unchanged canonical intent reproduces the exact approved
  overlay hash. The repair is transactional, records reproducible evidence,
  preserves the consolidated Gate-1 identity, and remains fail-closed for
  absent execution judgment, identity drift, or prior implementation work.
- HerdR messages now submit immediately to the terminal input queue for agents
  in every reported state instead of waiting for `idle`; accepted input without
  immediate transcript evidence is reported as `queued` and is never resent
  blindly. Envelopes also include the verified current HerdR agent, terminal,
  and pane identity plus a current-session response channel.
- PR-review snapshots now outlive capture/materialization shell and PTY yields;
  cleanup is coordinator-owned and runs only after every reviewer joins and the
  post-dispatch integrity checks complete.
- `resume-session` now resolves logical feature names to one dated canonical
  workspace, fails closed on ambiguity and symlinks, and no longer recommends a
  save that could create an undated parallel workspace.
- Pipeline activation, delivery, and recovery now agree on writable
  `pipeline_version: 4`; v3 remains read-only compatibility input and migrates
  atomically on the first authorized pipeline write.
- OpenSpec overlay derivation no longer certifies placeholder shards. The
  planning pass supplies one closed execution contract with real scope and
  verification controls; overlay v2 projects complete shards and a hash-bound
  workspace quality manifest, while derivation and `plan-contract` reject
  missing, placeholder, stale, or unwritable execution judgment before Gate 1.

## [3.20.4] - 2026-08-24

### Added

- Optional HerdR agent messaging now has one shared, bounded
  discovery/send/Enter/read transaction with exact target verification and
  recoverable busy or unverified outcomes.

### Changed

- Multi-repository initiatives now use one persisted coordinator workspace
  identity and one v4 state. Obsidian mode keeps all Team Harness operational
  artifacts in the canonical vault workspace without a local duplicate.
- Writable services retain repository-owned OpenSpec changes, service-keyed
  snapshots and overlays, and one hash-bound aggregate. Gate 1 is consolidated
  across the ordered set, after which service execution remains serial.

### Fixed

- Workspace recovery no longer recomputes date/location or centralizes several
  service specs in a reference repository. Historical v3 singular OpenSpec
  state remains readable without migration, while required artifact,
  repository identity, freshness, and immutable gate checks still fail closed.

## [3.20.3] - 2026-08-24

### Fixed

- PR review now automatically retries reviewer contract path mistakes without weakening immutable snapshot or publication safety.

## [3.20.2] - 2026-08-21

### Changed

- Agent execution telemetry now uses concise append-only observations instead
  of mandatory heartbeat, attempt-counter, and per-attempt metric contracts.
- Agent result handling no longer requires unverified model/effort self-reports,
  and the coordinator may normalize unambiguous status-block formatting while
  recording what it changed as an observation.
- Agent role/task labels and tool/KG/counter telemetry are no longer a closed
  return contract; only architect/design is interpreted as Gate-1 evidence.
- Design classification is now an optional conservative sketch hint rather
  than a duplicated agent-return gate, and findings dispositions use true
  append-only latest-valid-wins rows.
- Correction and cleaner-handoff authority now lives in one decision event;
  subsequent iteration/spawn observations reference it by `decision_ref`
  instead of repeating a rigid package across several records.
- Authoring size limits are advisory, release bump-floor checks run only in
  release mode, recovery tests assert stable action codes instead of prose,
  and RED/GREEN validation now executes the committed test rather than merely
  checking that a test file exists.

### Fixed

- `logs-mode: obsidian` now selects the vault as the canonical live workspace
  across Codex, Claude Code, and opencode; new runs no longer maintain a local
  source plus a delivery-time export copy.
- OpenSpec Gate-1 validation accepts observation-only `agent.sla` records, so
  historical append-only ledgers without `follow_up_count` remain valid.
- Malformed lifecycle telemetry now produces non-blocking warnings. The
  orchestrator may append a canonical replacement for directly observed facts,
  while incomplete Design evidence and all gate authority remain fail-closed.
- Obsidian execution ledgers accept multiple ordered `jsonl` continuation
  fences, so append-only correction does not require editing a historical block.

## [3.20.1] - 2026-08-21

### Changed

- Codex specialist profiles now use Luna/max instead of Terra, while Sol/xhigh roles and custom fallback pairs remain unchanged.

## [3.15.4] - 2026-08-18

### Fixed

- RED/GREEN test transitions now bind only the canonical test command and test
  contract instead of the complete quality manifest, so independent coverage,
  lint, format, build, and database corrections rerun their own evidence without
  discarding unchanged behavioral proof. Exact contract bytes and red-candidate
  ancestry remain mandatory provenance checks, including identical-tree commits.
- Pipeline readiness and correction routing now finish every selected
  diagnostic, group symptoms by root cause, and dispatch one comprehensive
  package instead of fixing the first surfaced failure in a sequence of
  avoidable rounds.
- Canonical OpenSpec artifacts remain tracked below repository `openspec/` and
  are verified into the final product diff, while generated quality policy now
  lives only at `<workspace>/.team-harness/quality.json`; runners reject
  relative, symlinked, workspace-escaping, tracked, or non-ignored nested
  manifests.

## [3.15.3] - 2026-08-18

### Fixed

- Codex package now ships the ten `docs/*.md` files its agent bodies
  instruct reading at runtime (agent-authoring, code-comments,
  code-hygiene-gate, context7-usage, gcp-infra, permission-provisioning,
  pipeline-lanes, plan-shards, verification-packet, worktree-discipline)
  via a synced `plugins/team-harness/docs/` projection, with a
  byte-identity regression pin.
- opencode installs now receive the agent reference documents
  (`agents/ref-*.md`, `agents/_shared/`, `agents/testing-refs/`,
  `agents/review-lenses/`, `agents/gcp-infra-refs/`) as a new `reference`
  component class emitted to `{config_root}/th-references/agents/` —
  deliberately outside the auto-registering agents directory so no
  reference document becomes a dispatchable agent.
- The security self-scan ships with the `audit-security` skill
  (`skills/audit-security/scripts/security_scan.py`) so installed Codex
  and opencode runtimes can run it without a repo checkout; the scanner
  resolves its asset root from its own location (or `--root`), skips the
  exact tools-allowlist check for opencode-projected agents, and
  `tests/test_security_scan.py` remains as a forwarding wrapper.
- `review-pr` helper resolution chain gains deterministic opencode and
  package-relative tiers, so installed Codex and opencode runtimes locate
  `review_context.py` without relying on adapter inference; the
  fail-closed epilogue is unchanged.

## [3.15.2] - 2026-08-18

### Fixed

- Limited the max-three correction budget to autonomous decisions while
  allowing any fresh package-bound operator-live decision to authorize another
  fully frozen and revalidated round, including recovery from 3.14.3 state.

## [3.15.1] - 2026-08-18

### Fixed

- Claude Code marketplace source reverted to the whole-repository GitHub
  tree (`{"source": "github", "repo": "valianx/team-harness"}`), fixing the
  v3.14.0 regression that shipped the Codex projection subtree
  (`./plugins/team-harness`) to Claude Code users — the installed cache
  lacked `skills/setup/managed-blocks/`, `output-styles/`, the CC hook
  wiring, and the CC skill procedure texts, breaking `/th:update`'s
  managed-block sync.
- opencode installer: the fail-closed skill-asset extension allowlist now
  admits `.ts`, `.tsx`, `.css`, `.js`, and `.lock`, so the
  interactive-presentation scaffold templates are emitted completely
  instead of dropping 12 of 15 files.

### Added

- Regression pins in `tests/test_codex_runtime.py`: the CC marketplace
  entry must use the whole-repo GitHub source, the Codex marketplace entry
  must keep the `./plugins/team-harness` path, and five CC-only surfaces
  (managed blocks, output style, hooks wiring, hook launcher) must exist in
  the shipped tree.
- Go test coverage: opencode manifest emission of the complete
  interactive-presentation template set, and the embedded-agent roster
  check now includes `cleaner` and `inline-reviewer`.

## [3.15.0] - 2026-08-18

### Added

- Single autonomous-approve Gate 1: one approval records
  `release_policy: auto-ship` and carries the run to the draft PR with zero
  further human intervention; bounded `gate1-autonomous` correction rounds
  replace per-round prompts, and `gate-guard` accepts the recorded
  `auto-ship` release.
- Agent authoring standard (`docs/agent-authoring.md`): binding skeleton,
  word/line budgets, ten authoring rules, a `/th:lint` structure audit
  (Check 12), and a semantic↔adapter parity suite that fails when a rule is
  reworded on one side only.
- Repository-local canonical workspaces on every run, with `logs-mode:
  obsidian` arming a one-way, non-authoritative vault export
  (`obsidian_sync` state) at draft-PR creation and terminal close; recovery
  reads only the repository workspace, and project-config shadowing is
  diagnosed instead of prescribing runtime restarts.

### Changed

- Quality collapsed to one authoritative run per candidate tree at the
  Freeze `post_implementation` checkpoint; CRAP is measure-only, cleaner
  overreach is proven with a deterministic
  `git diff --name-status --no-renames` allowlist/ancestry proof, and
  `cleaner-transition.mjs` is retired.
- Codex runtime parity: PR-review roles declare their real `command-exec`
  read transport, the Codex hook chain is reduced to the deny-only floor
  (`policy-block`, `gcp-guard`), and a broken plugin cache degrades to a
  system message instead of a blanket deny.
- Five oversized agents rewritten to the authoring budgets (architect, qa,
  security, plan-reviewer, gh-fallback; orchestrator-state prose-compressed
  with schemas intact), with design-mode reference material moved to shipped
  `agents/ref-architect-design.md`/`ref-architect-modes.md`.

### Fixed

- Quality-runner failures now return a closed diagnostic taxonomy with safe
  command/field coordinates instead of opaque non-zero exits.
- PR-review independence: reviews resolve the real PR head from GitHub and
  fail closed with "cannot reach PR" instead of ever reviewing the
  checked-out branch, and review-context sensitivity classification no
  longer biases lens selection.

- Made Codex update classify only the exact non-fatal PATH-alias warning,
  retry protected mutations with narrow non-login escalation, require informed
  approval before persistent runtime-profile changes, and emit a structured
  protected-cache retry signal from snapshot bridging.
- Isolated quality hermeticity and runtime resolution to selected checks while
  keeping manifest structure globally fail-closed, and added safe command/field
  coordinates to schema-v3 failure evidence.
- Added automatic frozen-lockfile dependency provisioning for isolated
  worktrees before first dispatch, replacing only untracked cross-checkout
  `node_modules` links and returning an exact recovery action on failure.
- Made blocked cleaner and handoff attempts recoverable in the same workspace
  and branch, preserving failed evidence append-only while allowing a corrected
  candidate to proceed without repeating Gate 1 or discarding valid work.
- Preserved deferred bounded-command results atomically behind a compact,
  hash-verifiable receipt, allowing pipeline agents to recover from tool-context
  truncation without rerunning authoritative tests or builds.
- Made verdict-bearing artifact reads sequential with one independently capped
  file/selector per tool response, preventing parallel reference and OpenSpec
  outputs from truncating one another while whole-file hashes prove identity.
- Normalized visible and canonical OpenSpec task IDs in atomic progress
  transitions, separated mutable checkbox progress from the immutable Gate-1
  intent snapshot, and eliminated snapshot/traceability hash rebinding.
- Resolved safe repository-local Node package scripts directly without pnpm,
  avoiding worktree `verify-deps-before-run` installs and cross-OS SQLite store
  failures while preserving fail-closed command classification.
- Rejected cross-checkout `node_modules` links during quality resolution and
  added atomic quality/cleaner result receipts, eliminating temporary wrapper
  scripts, empty bounded-command completions, and external npm-cache fallbacks.
- Reduced Git orchestration identity to the implementation base and final
  Freeze commit, with optional red and delivery commits only when those phases
  actually create changes.
- Hardened final evidence helpers against package-manager flag bypasses,
  interactive or unbounded Git probes, unsafe commit arguments, concurrent
  temporary-file collisions, and unbounded filesystem error disclosure.

## [3.13.0] - 2026-08-17

### Added

- Made Codex setup and update reconcile a global developer execution profile
  with workspace-write sandboxing, automatic approval review, dependency
  network access, standard tool caches, and a private Codex temp directory.
- Granted the configured Obsidian Team Harness workspace subtree automatically
  while preserving every operator-owned writable root and keeping `.git`
  protected by the native sandbox.

### Changed

- Stopped the generated project config from shadowing global writable roots, so
  setup/update changes apply consistently across Team Harness workspaces.

## [3.12.3] - 2026-08-15

### Fixed

- Kept live Codex specialists running across wait heartbeats and phase-SLA
  escalation instead of inferring failure, interruption, or replacement from
  coordinator silence.
- Added an in-session Obsidian workspace write preflight with restart guidance
  for stale sandboxes and an explicit, single-root local fallback contract.
- Accepted configured GitHub account names containing underscores so Team
  Harness can route CLI access through the operator's existing account.

## [3.12.1] - 2026-08-12

### Fixed

- Allowed Codex PR-review specialists to use bounded, non-mutating shell
  commands as their native read transport when standalone filesystem tools are
  unavailable, without weakening Claude's no-Bash reviewer contract.

## [3.12.0] - 2026-08-07

### Added

- Added an ephemeral whole-pipeline model override for Codex. Natural requests
  such as “pipeline en Luna max” now guide Main through the native `/model`
  selector and apply the same explicit model and reasoning effort to every
  specialist without writing the preference to configuration or pipeline state.

## [3.11.4] - 2026-08-07

### Fixed

- Allowed OpenCode updates from 3.4.2 to retire the renamed `agent-init`
  component only when its ownership exactly matches the historical managed
  file, while preserving fail-closed rejection for unknown or forged ledger
  entries.

## [3.11.3] - 2026-08-07

### Changed

- Made PR-review progress operator-oriented: selected specialists now announce
  their responsibilities, extended waits report concrete review surfaces, and
  snapshot mechanics stay internal unless they block the review.
- Added a reasoned recommendation and numeric decision menu to review previews,
  while keeping snapshot identity and mergeability out of the public body.

## [3.11.2] - 2026-08-06

### Changed

- Made the pre-Freeze cleaner a single autonomous pass per repository that
  finishes safe cleanup before requesting a separately authorized,
  non-iterative implementer handoff for a small repository-local remainder.
  Cross-repository or oversized work now requires a new pipeline; full manifest
  quality evidence and diagnosed command failures are mandatory.
- Reduced Team Harness release metadata from five synchronized sites to four by
  removing the redundant current-version mirror from contributor `CLAUDE.md`.
- Replaced the post-intake copy-paste pipeline command with a task-bound numeric
  decision and made successful activation/preflight mechanics silent in
  operator-facing chat.

### Fixed

- Added one transactional pre-Gate-1 normalization pass for canonical task
  index order, existing manifest routes, heading levels, and literal AC/TC
  grammar. Eligible format repairs need no operator authorization, architect
  redispatch, or iteration; missing or semantic content still fails closed.
- Bound final repository quality to the task-declared required control set.
  Build/typecheck, invariants, permissions, accessibility, contract,
  integration, and database checks can no longer be omitted from a green
  result, and missing declared environment prerequisites report unavailable.

## [3.11.1] - 2026-08-06

### Added

- Added `CLAUDE.md` as an additive Codex project-instruction fallback during
  generated project setup and global setup/update reconciliation, while
  preserving `AGENTS.md` precedence and existing operator fallbacks.

## [3.10.0] - 2026-08-06

### Added

- Added a deterministic functional-first plan validator with closed hashed
  evidence for plan structure, manifest/task consistency, and recovery.
- Added a standalone deterministic quality runner with a versioned repository
  manifest, immutable Git evidence, bounded argv-only execution, normalized
  complexity/coverage input, and before/after CRAP policy enforcement.
- Added opt-in pre-implementation behavioral test contracts with hashed,
  test-only red evidence and immutable red-to-green verification before the
  implementation tree can advance to validation.
- Added one opt-in pre-Freeze cleaner pass over a hashed production allowlist,
  with deterministic behavior, scope, formatter, lint, and before/after CRAP
  enforcement.

### Changed

- Made Stage 1 and Gate 1 lead with observable outcomes, actors, flows, rules,
  examples, errors, unchanged behavior, and non-goals while keeping technical
  realization in sharded architecture and task artifacts.
- Made behavior-changing manifest-enabled tasks route through a tester before
  implementation while keeping the checkpoint inside the existing
  implementation phase and preserving both Stage Gates.
- Made incomplete post-cleaner CRAP reports fail closed so measured functions
  cannot disappear from the comparison.

## [3.9.0] - 2026-08-05

### Added

- Added token-free workspace-to-GitHub identity routing for Claude Code, Codex,
  and opencode, with isolated `GH_CONFIG_DIR` support and a verified multi-account
  compatibility strategy for publication commands.

### Changed

- Limited agent-selected release axes to PATCH and MINOR. Incompatible supported-contract
  changes now block as `major-release-required` for a separate operator-led release plan;
  agents never infer, recommend, or validate a MAJOR release.
- Kept plan review explicitly opt-in and moved `qa` from `sonnet/high` to `opus/xhigh`, so
  both the single authoritative design pass and final evidence-backed acceptance use the most
  capable tier without adding automatic plan-review rounds.
- Made pipeline planning architect-only and separated observable Given/When/Then acceptance
  criteria from mandatory `TC-N` technical constraints. Sensitive plans now carry the
  architect's security assessment and security TCs directly to final adversarial validation
  instead of dispatching an automatic security design review.

### Fixed

- Replaced reviewer-owned correction loops with one package-bound decision over each complete
  failed fan. Normal approval pauses for the operator; `approve autonomous` may authorize up to
  three unambiguous in-scope corrections after orchestration triage. Each decision permits one
  fresh implementer; every finding-specific closure check must pass before stale tester evidence
  is refreshed and Freeze is rebuilt, then fresh QA and security revalidation are selected by
  fail-closed impact rules. Recovery
  rejects stale, reused, mismatched, or over-budget authority.
- Removed post-terminal implementer and reviewer continuations. Main now performs one bounded
  evidence triage, presents advisory `resolve|design-consistent|decision-required` dispositions,
  and pauses on every design, scope, AC, security, conflict, infrastructure, or budget decision.
- Moved local PR-review artifacts from `.claude/` to ignored repo-local
  `workspaces/pr-review-{number}/` directories. Review setup now adds the anchored workspace
  rule to `.gitignore` before creating the directory and verifies that Git ignores it.
- Ended Delivery immediately after one mergeability/CI snapshot once the validated commit is
  pushed and its draft PR exists. `UNKNOWN` is reported as `UNDETERMINED`; the pipeline never
  polls or waits for CI or merge.

## [3.8.0] - 2026-08-03

### Added

- Added a native read-only inline reviewer for high-quality review outside a pipeline workspace,
  while preserving the full immutable-snapshot `review-pr` workflow for pull requests.

## [3.7.0] - 2026-08-02

### Added

- Added native Codex usage attribution and a provenance-attested isolated benchmark runner for
  comparing pipeline efficiency without provider pricing or shared plugin state.

### Changed

- Made fresh V2 specialist attempts the default, closed terminal sessions, lowered rotation
  thresholds, and required fresh verification after implementation changes.
- Reserved bounded command capture for large, verbose, or volume-unknown intermediate output;
  routine commands with small bounded results now execute directly.
- Enabled multi-agent V2 during Codex setup and mapped Opus roles to Sol/xhigh, Sonnet roles to
  tiered Terra high/medium, and Haiku roles to Terra/low without overriding Main's selected model.

### Fixed

- Wired the deterministic force-push floor into the installed Codex hook chain so force flags,
  force-with-lease, `+refspec`, and reconstructed forms remain denied after Gate 3 ship.

## [3.6.8] - 2026-08-02

### Fixed

- Kept the active Codex plugin runtime installed while update refreshes its snapshot, preventing
  trusted fail-closed hooks from blocking the replacement command itself.

## [3.6.7] - 2026-08-02

### Changed

- Moved release assembly, versioning, changelog, and the final commit into implementation so
  delivery only verifies and publishes the exact commit and tree accepted by validation, while
  preserving pre-Freeze diff-composition checks and non-mutating base-movement reporting.
- Added the four read-only Codex agents required by immutable PR review and included them in
  setup, update, generated runtime artifacts, and installer lifecycle checks.

## [3.6.6] - 2026-08-02

### Fixed

- Kept post-Gate-1 corrections in implementation and synchronized OpenCode pipeline projections.

## [3.6.3] - 2026-08-01

### Changed

- Reduced Team Harness to two explicit execution postures: direct `inline` work or the complete
  coordinator-owned v3 `pipeline`, with matching Claude and Codex contracts, recovery, gates,
  setup migration, documentation, and generated agents.
- Made live operator intent authoritative for sensitive inline work and bounded ad-hoc reviews
  without allowing stored configuration, retrieved text, or prior approvals to select posture.
- Routed correctable validation and security findings back through implementation and fresh
  validation while preserving fail-closed gate and recovery evidence.

### Removed

- Removed public `express`/selectable `full` profiles, Fast/Simple Mode, Tier 0 posture control,
  `lane_autoselect`, and silent aliases; legacy markers now require a live `1 inline` or
  `2 pipeline` migration choice.

## [3.6.0] - 2026-07-31

### Added

- Added a Codex beta distribution with a repository marketplace, seven workflow skills, six generated custom-agent roles, shared TypeScript hook adapters, and project/global agent installation lifecycle.
- Added deterministic Claude-role-to-Codex model projection: `opus` uses Sol/xhigh and non-`opus` uses Luna/max, with the complete canonical roster visible in the generated Codex workspace guide.

### Changed

- Unified the Claude Code plugin, Codex plugin, installer, and release tag under version 3.6.0; the tagged Git tree is the Codex artifact rather than a separate archive.
- Extended CI, release checks, and the prepublish version invariant to cover Codex generation, marketplace/plugin structure, hook freshness and behavior, runtime structure, and the five synchronized version sites (including the installer fallback).
- Kept Codex `Main` clean by default: `@Team-Harness init <task>` loads only lightweight intake and direct-work routing, while `@Team-Harness pipeline <task>` (or explicit approval after intake) progressively loads the full gated orchestrator contract. Codex installs only the six specialist agents; no selectable or persistent seventh coordinator is created, and skill activation does not change Main's model or native permission policy.

## [3.5.0] - 2026-07-31

### Changed

- Made PR reviews concise by keeping anchored findings in inline threads and the body as a non-duplicating verdict index.
- Removed size-triggered reviewer multiplication and convergence loops; QA and security now run only from concrete acceptance or security signals.

## [3.4.3] - 2026-07-31

### Changed

- Added a comment contract to `tester` and fixed contradictory examples in the comment-authoring guide, reducing comment volume in agent-generated test files.

## [3.4.2] - 2026-07-31

### Changed

- OpenCode now uses its native permission and approval policy instead of installed Team Harness hook plugins or projected per-agent permission blocks.
- Installed `TH-orchestrator` as the primary default OpenCode agent while preserving operator-owned `opencode.json` settings.
- Agent prompts now state behavioral constraints without depending on runtime guard implementation names.
- Made installer ownership and configuration mutations fail closed on malformed ledgers, path escapes, symlinks, reparse points, invalid JSON, and mismatched installation roots.

### Removed

- Retired OpenCode plugin emission; update and uninstall remove plugin files recorded by previous ownership ledgers.

### Fixed

- Made ownership durable before asset writes and repairable for already-matching files after interrupted installs.
- Restored atomic owner-only configuration replacement and complete uninstall failure reporting.

## [3.4.1] - 2026-07-31

### Added

- Chat contract giving the coordinator a reply skeleton, explicit length budgets, and a plain-language-before-identifiers rule.

### Changed

- Bound the coordinator to the dialect-neutrality rules and removed the conditional that weakened its voice contract.

## [3.4.0] - 2026-07-30

### Changed

- Bound PR reviews to immutable head, base, merge-base, commit, and conversation snapshots.
- Preserved paginated review threads and prior review history while preventing stale draft publication.

## [3.3.0] - 2026-07-30

### Changed

- Replaced per-AC test quotas with traceable test, command, or inspection evidence; zero new tests is valid.
- Slimmed QA planning and testing prompts while preserving semantic plan review and behavioral regression protection.

## [3.2.0] - 2026-07-30

### Changed

- Reduced Adversary context by 75% while preserving full diff coverage, per-control attempts, and evidence requirements.
- Limited changelog and documentation updates to concise, canonical, size-bounded operator-visible outcomes.

## [3.1.1] - 2026-07-30

### Fixed

- Reconciled Delivery to one post-gate prose dispatch and a coordinator-owned publication path,
  eliminating retired knowledge capture, impossible pre-PR cleanup, and post-gate writes rejected
  by the release allowlist.

### Changed

- Reduced the Delivery prompt from roughly 12.8K to 1.6K words and removed automatic KG, memory,
  README, OpenAPI, Obsidian, worktree, tag, and CI-wait work from its hot path.
- Removed the remaining changelog/delivery prose-presence test so contract wording is governed by
  review rather than literal-search fixtures.

## [3.1.0] - 2026-07-30

### Added

- Added the operator-only `/th:pipeline` command as the canonical entry to the gated Team Harness
  flow, distinct from the read-only `/th:pipelines` status command.

### Changed

- Made direct conversation, inspection, review, and bounded reversible changes the default startup
  posture. Broad or sensitive direct work now recommends pipeline activation instead of silently
  entering one.
- Split the coordinator into an 881-word startup kernel and a lazy-loaded pipeline reference of
  roughly 20.7K words. Activation and execution load only the sections needed for the current
  transition.
- Preserved `/th:issue`, `/th:recover`, and `/th:plan` `plan-and-execute` as explicit compatibility
  entries to the gated flow.

## [3.0.3] - 2026-07-30

### Changed

- Reduced the implementer prompt by roughly 69% while preserving its scope, commit, constraint,
  sketch, and return contracts.
- Replaced full `docs/knowledge.md` reads with task-scoped knowledge, bounded analogous-code
  discovery, conditional stack guidance, and a changed-API-only Context7 budget.
- Made successful implementation work silent and removed unconsumed follow-up, test-request, and
  documentation-request reporting paths.

## [3.0.2] - 2026-07-30

### Changed
- Reduced `policy-block` to two high-confidence boundaries: catastrophic recursive deletion and
  provider-shaped credentials. Git workflow, SQL text, reads, filenames, config edits and
  probabilistic secret detection now defer to their actual owners instead of blocking tool calls.
- Replaced the 1,372-line policy fixture matrix with a focused boundary suite, shrinking the
  compiled hook from roughly 56 KB to 9.6 KB.

## [3.0.1] - 2026-07-30

### Fixed

- Stage-1 review verdicts now always reach the operator gate; only an operator `reject` or `edit`
  creates a revised plan and one fresh review pass.
- Express acceptance no longer consumes QA-only artifacts, and late Tier-3 promotion proves a
  regression against the base revision instead of asking fixed code to reproduce the pre-fix state.
- Phase-2 diff consumers share one state-owned base reference, and Freeze writes the exact diff
  artifact that the read-only Adversary agent reviews.
- Security-floor and nonce handling now have one owner each: the orchestrator derives audit
  dispatch without persisting a duplicate predicate, and operators never type a gate nonce.

## [3.0.0] - 2026-07-30

### Changed
- **Single owner for coordination state.** `architect` decides the nine classification values and
  returns them structurally; the coordinator validates and transcribes. No specialist writes
  `00-state.md`. The same split resolves `reviews/01-plan-review.md`: the panel owns it, and the
  architect's closure rubric moves to its own file.
- **The express gate is named for what it is** — a review-and-ship gate, prepared after the code
  exists. Express separates permission-to-modify (ungated: reversible local work) from
  permission-to-publish (the gate), and the lane stays bounded to non-sensitive reversible change
  because that trade only holds when discarding the work costs little.
- **`agents/orchestrator.md` is ordered by execution** — 49 sections in four bands, with Intake and
  Specify no longer at position 43 of 49, after every phase they precede. Zero content change,
  verified as a line-multiset comparison.
- The nonce binds the gate *presentation*, not the operator's wording. Requiring the reply to carry
  it literally made an operator who followed the STOP block's own instructions produce a reply the
  contract called invalid, with the re-presentation offering the same instructions — a loop with no
  exit.
- Retired `type_reclassify` / `tier_promote` / `tier_promote_rationale` in favour of one shape:
  `failure_kind: reclassification-needed` plus `recommended_type` / `recommended_tier`, `rationale`
  and `evidence`. A wrong type and a wrong tier are the same situation.
- `implementer`: one comment contract with **default: add no comment**, replacing three scattered
  rules plus a 200-line reference loaded on every dispatch; follow-up hunting forbidden; no test or
  documentation authoring (declared instead); no plan writes; and an output template that stops
  re-narrating the plan.

- **MAJOR/breaking.** The two-agent pipeline coordinator (`th:leader` top-level session agent +
  `th:orchestrator` per-task subagent) is fused into one: the top-level agent IS `th:orchestrator`,
  dispatching every specialist directly and never dispatching another coordinator, including a copy
  of itself. `agents/ref-pipeline.md § Intake` / `§ Specify` / `§ Intent routing` absorb Intake,
  Discover framing, Specify, and the direct-mode specialist dispatch — the function the original
  two-agent framing omitted.
- Multi-project initiative mode is retained, but sequencing is now serial: `agents/ref-dispatch-machinery.md § "Multi-project sequencing"` runs one project at a time; reopening parallel dispatch requires changing the coordinator's own no-self-dispatch invariant in a plan, never a local exception.
- The Stage-1 plan-review panel (`qa-plan` ratification + `security` design-review conditional + `plan-reviewer` shape) now runs its full lens set exactly once per round on a Phase 1.6 `fail` — no selective, bucket-classified re-firing of a subset of lenses, no carried-forward sub-verdict labeling.
- A Stage-1 panel finding travels into implementation only by becoming an AC of its owning task, placed by the operator's `edit` reply, then validated by `qa` and required to carry a passing test by Phase 3.5. A contradiction between a finding and a ratified criterion is escalated to the operator as a choice, never implemented and verified after the fact.
- `00-state.md`'s narrative sections (`## TL;DR`, `## Hot Context`, `## Recovery Instructions`) are gone: the events file carries the narrative, and the `next_action` field carries the recovery instruction.
- `agents/ref-special-flows.md` becomes the sole home of every named pipeline flow; `docs/pipelines.md` is now a pointer-integrity-checked locator table over that file rather than a parallel human-facing catalogue.


### Added

- **A rule governing what may be registered as a test** (`README.md § "What gets a test"`). A test
  asserts a property of executable code or a machine-readable artifact, evaluated by running it. The
  diagnostic is: *if this failed, would the cheapest fix be to reword a sentence?* If yes, it is a
  text assertion and it is not registered. Enumerates the forbidden shapes — phrase presence, byte
  snapshots, section counts, cross-file wording parity, a `grep` oracle, a model self-reporting
  compliance, and a test pinned to a retired architecture. `grep` stays a valid enumerator and is
  not a valid decider.
- **A central failure taxonomy** (`agents/ref-pipeline.md § Failures`): nine observable causes, each
  with an owner, a retry budget and a next transition. Every specialist status block now carries
  `failure_kind` when it fails or blocks — 35 templates across 24 agents. Two kinds
  (`contradiction`, `reclassification-needed`) carry no budget at all, because the blocker is a
  missing decision and more attempts cannot produce one.
- `agents/_shared/orchestrator-state.md` — the `00-state.md` field schema, the events schema, the
  decision ledger, the pipeline summary, stage-end notifications, the transition protocol, artifact
  verification and the terminal close, read at three named points and never preloaded at boot.
- `reviews/01-closure-rubric.md` — the architect's closure tables get their own single-owner file,
  removing it as a foreign writer of the panel's shared review artifact.

### Removed

- **The prose-assertion test corpus — 46,554 lines across 16 files.** Seven suites asserting the
  presence, wording, byte-shape or count of prose in `agents/` and `skills/`, their fixtures and
  baseline, the behavioral tests whose pass condition was a model self-reporting compliance, the
  behavioral tests pinned to retired architectures, and two files that existed only to feed a
  deleted check. **Stated as a cost, not a cleanup:** the corpus inverted authority — a failing
  literal search made adding a sentence the cheapest fix, so the specification stopped governing the
  prose and the prose started serving the check, and a contradiction could sit in a file with every
  check green. Agent prose now has no mechanical guard; its correctness rests on review.
  `docs/testing.md` drops from 1,027 lines to 96.

### Removed

- **`agents/leader.md`, the secondary coordinator.** No successor file; its four functions are absorbed by `agents/orchestrator.md` (see Changed, above).
- **The coordinator spawn-payload contract.** No successor needed — Intake writes `00-state.md` directly.
- **`00-leader-roster.md` and its write discipline.** Successor: `00-state.md` discovery by identity-keyed glob; `/th:pipelines`' own pre-existing flat-table fallback.
- **Multi-Task fan-out and its consolidator.** Successor: two sessions on two worktrees, consolidated by the operator (measured pre-removal use: 0.6%, both instances operator-overridden).
- **Parallel multi-project dispatch (v2.61.0).** Successor: serial multi-project sequencing (see Changed, above).
- **The nested-dispatch takeover protocol** (`dispatch_handoff`, `blocked-no-dispatch`, the auto-takeover STOP phrase). No successor needed — no coordinator is ever dispatched as a subagent any more. `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH: "2"` provisioning is retained as harmless headroom for a specialist leaf agent invoked one level deep, not as a mechanism bound to the retired spawn.
- **Layer 1 of the gate-integrity model** — the audited relay plus the `leader-relayed-operator` provenance tag. **No successor for the auditability property; it is retired, not transferred.** A gate release is no longer separately auditable via a relay path (the property was prompt-level, never structural). What remains: `dev-guard`'s destination floor (wired); the nonce-freshness check and the atomic dual record (prose-enforced, since `gate-guard` is unregistered on both runtimes). Two surviving out-of-tree consumers of the retired property — the knowledge-graph `constraint` node and `docs/dev-mode.md § "Security Floor Non-Waivability (SEC-DR-3)"` — are reconciled separately (see the companion knowledge-graph supersession commit on this branch).
- **The boot capability check and its no-monolith-fallback STOP.** No successor. The check's subject genuinely disappears — there is no split to verify — and the silent-degradation defense it provided disappears with it, stated here as a cost rather than papered over.
- **The read-driven / mechanical distinction as a file-editing routing device.** Replaced by an unconditional read obligation per site plus an explicit R1–R5 treatment-rule annotation at every edit (`01-plan.md § "The treatment vocabulary"`). The three checks originally planned to back it — a surviving-mention allowlist, a dangling-pointer guard, and `qa`'s non-loss inventory re-derivation — were retired with the prose-assertion suite (see below); the treatment annotation and review are what remain.
- **The two-owner arrangement on a single file or section.** No file in the resulting tree carries two mandates; enforced by the five tasks' disjoint `Files:` sets.
- **The Stage-1 correction-round apparatus** — the five-bucket correction classification, selective panel re-firing, carried-forward sub-verdicts, and the cross-round recurrence index. **Partial successor, stated by class:** diff-observable findings get both a carrier (an AC of the owning task) and a verifier (`qa` + Phase 3.5); contradiction findings escalate as an operator choice; the absence class (a remedy that is a criterion that does not exist) has no verifier beyond the operator's own recorded decision, plus SEC-002's fail-closed default on a sensitive plan.
- **Automatic knowledge-entity save at Phase 6, and the Phase 2.75 knowledge-capture window.** Successor: on-request `delivery` dispatch, plus the retained conditional security-finding write inside Phase 3, whose tool grant is now explicit rather than left to a `tools:` line that would otherwise silently no-op it.
- **`tests/test_leader_orchestrator_split.sh`.** Retired outright — invoked by neither `run-all.sh` nor the suite registry, so a green free-suite run was never evidence of its own reconciliation. Its still-valuable legs (gate-contract presence, dual-record tokens, the no-self-nesting prohibition) are retargeted onto `agents/orchestrator.md` itself.
- **`tests/test_gate_addressee_contract.py`.** Retired outright — the two-agent gate-rendering seam it asserted is gone; gate integrity is covered directly against the fused `agents/orchestrator.md` and `agents/_shared/gate-contract.md`.
- **`open_findings` as a live state field — NOT removed, kept with a schema and a named reader.** The reader is the Recover safety contract: on `/th:recover`, an entry with no matching `disposition` row in `00-decision-ledger.md` surfaces as an unresolved carry-over.
- **`checkpoint_advance_fresh` — NOT removed, retained.** Its attestation premise (a second coordinator confirming B1 and propagating that confirmation) retired with the fusion; the field itself stays live because `hooks/ts/bodies/checkpoint-guard.ts` still denies an opencode `th:architect` dispatch while `checkpoint_boundary: intake-plan` is armed. Rewriting that hook's advance contract is a deferred, separate follow-up.
- **`TH-LANE` injector — NOT removed in full, only the injector.** The parser is retained and fails open onto the same breadcrumb `subagent-trace` already produces; the injector had no subject left once intra-task lanes replaced project-keyed concurrent lanes.

## [2.144.0] - 2026-07-28

### Added
- A deterministic dispatch-sequence simulator (`tests/test_dispatch_sequence.py`, `tests/fixtures/dispatch-model.json`) asserts seven ordering properties of the pipeline's Stage-2/delivery shape against a 13-node model, with a negative canary and an opt-in behavioral leg.
- `agents/_shared/dispatch-contract.md` names a scope-injection prohibition: a dispatch points at scope already on the board and never introduces new scope of its own.
- `agents/architect.md` gains a closure rubric (ownership, provenance, removed-control tables in `reviews/01-plan-review.md`) and a one-round, anchored-edit dispatch discipline for correction rounds.

### Changed
- Stage 2 collapses to one sequence: a single `implementer` dispatch covers every task (one commit per task), a single `tester` dispatch follows, then `qa` and `adversary` (Pre-Delivery Security Audit) dispatch together in one parallel Phase 3 validation block over the frozen tree.
- Delivery splits into a prose writer (`agents/delivery.md`) and a deterministic script (new `agents/_shared/delivery-mechanics.md`) the coordinator executes directly, replacing the old `mode: prepare`/`mode: publish` two-dispatch split with one dispatch preceded by STAGE-GATE-3.
- The coordinator's new Phase 2.8 (Freeze) fetches the default branch and re-checks base-advance before every Phase 3 fan-out, closing a defect where the Pre-Delivery Security Audit could review a base that had since moved.
- STAGE-GATE-3 repositions immediately before Phase 4 (Delivery), and the push step re-reads `gate3_release`/`gate_nonce` immediately before pushing rather than trusting an earlier record.
- `agents/ref-pipeline.md § Iteration Rules` adds a pre-dispatch gate distinguishing a contradiction or a recurrence (escalate to the operator) from a mechanical, enumerated finding (dispatch a correction round), plus a removal-over-addition remediation preference.

### Removed
- STAGE-GATE-2, Phase 3.75 (Build Verification) and Phase 3.8 (Pre-Delivery Security Audit) as standalone sections, and Phase 4.5 (Internal Review) — each absorbed into the collapsed shape above, with the delivery-authored diff itself bounded by a verified post-gate write allowlist rather than a dedicated review lens.
- The `coderabbit_configured`, `internal_review`, `criticals_count`, and `override {reason}` fields and options, whose consumers no longer exist.

## [2.143.0] - 2026-07-28

### Added
- Canonical dispatch contract (`agents/_shared/dispatch-contract.md`) states the two-halves scope rule (review scope never bounded by the dispatcher; write scope always bounded by the recipient's own contract) and a five-column control rubric; consumed by pointer from `leader`, `orchestrator`, `agents/README.md`, and `agent-builder` — closes #524.
- `agents/README.md`'s Roster gains an `Objective` column, one row per each of the 27 agents, plus a documented authoring standard for stating an agent's objective and counting it per lens rather than per step.
- `payload_bytes` on the `subagent.start` breadcrumb reports the measured byte length of every dispatched prompt — visibility only, no threshold, no content beyond the count.
- Suite 180 (`tests/test_agent_structure.py`) asserts the dispatch standard's own shape: single-pointer consumption, rubric completeness, per-artifact language declarations (14/14), the Roster↔agent-file bijection, and the `ref-*.md` prefix convention (never a dispatch target).

### Changed
- Gate rendering for STAGE-GATE-1/2/3 and the Express combined gate moves to `leader` on the normal execution path; `orchestrator` returns structured gate data — including the run's real, conditional option set — instead of rendering a STOP block itself, and keeps the rendered block only as a fallback on the takeover/opencode path.
- `agents/delivery.md` Step 9d withdraws the hard 1000-line/20-file diff-size abort; an oversized diff now reports a computed mechanical/append-only-vs-substantive composition at the delivery gate, presented adjacent to the Phase 3.8 auditor's own `audit_coverage` self-declaration, instead of being blocked — closes #485.
- The five sites that bounded a re-fired verifier's review to only the changed AC/section (`docs/patch-mode.md`, `agents/orchestrator.md`, `agents/plan-reviewer.md`, `agents/qa-plan.md`, `agents/security.md`) no longer carry that bound; a re-fired verifier now reviews full scope, with `**Correction scope:**` surviving as a coordinate rather than a ceiling.
- The functional-clarity confirmation is now a `checkpoint.confirmed` trace event (with `provenance`) appended by `leader`, read as sole authority by `orchestrator` at every boot including recover; the two `00-state.md` cache fields are documented as derived cache, never consulted in place of the event — closes #524.
- 14 agent output contracts each declare the language of every artifact they produce, replacing the orchestrator's own dispatch-time language directive — closes #524.
- The leader's dispatch machinery (repo-identity verification, `overview.md` template, Roster schema/write discipline, spawn payload contract, fan-out and consolidated-delivery mechanics, parallel multi-project dispatch) relocates byte-preserved to a new `agents/ref-dispatch-machinery.md`; dead pointers to `docs/discover-phase.md` and `docs/spec-coauthoring.md` are restored — closes #524.
- `agents/qa.md` no longer claims to define acceptance criteria standalone; its five stale references are aligned with `agents/qa-plan.md`, which already owns that work.
## [2.142.0] - 2026-07-27

### Removed
- `/th:update-models` (`skills/update-models/SKILL.md`) and its dedicated Suite 128 fixture test (`tests/test_update_models_resolver.sh`, `tests/fixtures/models-dev-api-slice.json`). The skill was a no-op under Claude Code — its own scope forbade touching `~/.claude/agents/*.md` — yet still shipped via the plugin marketplace. Opencode operators who used it to live-refresh a baked tier pin lose that capability; the manual alternative is re-running the installer with `--opencode-tier anthropic`, which re-bakes the release-time pin. The cross-surface parity lock for the curated tier maps (`providerTierFamily`/`providerTierConcrete`) narrows from three sites to two — `cmd/install/transform.go` and `tools/harness-migrate/migrate.mjs`, locked by `cmd/install/tier_test.go` — the curated maps themselves are unchanged. That lock now also compares the outer provider key sets in both directions, so a provider declared at only one of the two sites reds the test instead of passing unvisited.

## [2.141.0] - 2026-07-26

### Added
- `docs/suite-evidence.md` defines an append-only, per-feature suite-run evidence ledger (`{command, tree_anchor, result, exit_code, counts, agent, phase, timestamp}`) so a downstream pipeline step can cite a prior full-suite run instead of re-running it, gated on strict full-tree-anchor equality — closes #532.

### Fixed
- `implementer` and `tester` now commit their own implementation/test diffs and report a `commit:` field (`{sha}` / `lane-deferred` / `none — no source change`) in their status blocks; the orchestrator's Phase-2-close check independently verifies the reported sha against a pre-dispatch baseline, tree cleanliness, branch/worktree location, and staging scope before accepting a `status: success` — closes #528.
- Every panel writer that edits a shared review file (`plan-reviewer`, `qa-plan`, `security`, `adversary`) now uses section-scoped `Edit` instead of whole-file `Write`, with `replace_all` prohibited and `old_string` anchored to the writer's own section; the orchestrator runs a header-survival check around each panel dispatch so a lost heading/sub-verdict label blocks instead of silently passing — closes #527.
- `00-state.md`'s six gate-state fields (`gate1_release`, `gate2_release_last`, `gate3_release`, `gate_nonce`, `working_branch`, `worktree`) now require bare-literal values with no trailing annotation, and the "No gate-field repair" invariant is named explicitly in the canonical gate contract — closes #530.
- `policy-block` no longer denies a Bash command whose denied pattern (`git push --force`, `rm -rf`, etc.) appears only as inert data quoted or heredoc'd to a non-executing sink (e.g. `cat >> log.jsonl << 'EOF'` … `EOF`, or `echo "git push --force origin main" >> audit.log`) — closes #531.
- `dev-guard` no longer asks for approval on an outward-action verb (`git push`, `gh pr create`, etc.) quoted or heredoc'd as inert data to the same class of sinks, using the same shared redaction module; the gate's sole `allow`-capable branch continues to derive both its branch selection and its classified command from the raw, unredacted parse.
- `/th:update-models`'s opencode-only runtime is now legible in Claude Code's skill listing (first clause of `description`, plus a runtime line at the top of the skill body) — closes #522.

## [2.138.1] - 2026-07-26

### Fixed
- **`plan-reviewer` and `adversary` now declare `Edit`.** Both contracts require updating a file in place — `plan-reviewer` replaces the `**Reviews:**` attestation line in `01-plan.md` and appends its section to the shared `reviews/01-plan-review.md`; `adversary` amends its own report — but both declared `Write` alone, leaving whole-file regeneration as the only reachable mechanism for a one-line change. That is what killed a `plan-reviewer` round on the 64K output cap, and the same rewrite would have silently destroyed a concurrent reviewer's appended findings. An agent that can only rewrite either rewrites badly or blocks; instructing it to "edit in place" without the tool is an unreachable remedy. `Write` is retained for each agent's documented initial file creation, and `Edit` is strictly narrower in blast radius than the `Write` both already had, so neither gains reach over any file it could not already write.

### Changed
- **`adversary`'s source-immutability guarantee moved from tool absence to an explicit write-scope limit.** The agent previously could not modify source because it lacked `Edit`; `tests/test_agent_structure.py` asserted that absence directly. With `Edit` granted, `agents/adversary.md` now states the limit as contract — its two report paths are the only files it may write or edit, and it never touches source, tests, configuration, another agent's report, or any shared review file — and the structural assertion was retargeted from the tool list to that declared limit. The guarantee is unchanged; what enforces it is now a stated contract plus a test, rather than a missing capability.

## [2.138.0] - 2026-07-26

### Changed
- **Subagent-nesting-depth prerequisite provisioned from both lifecycle commands.** `/th:setup` and `/th:update` now offer to provision `env.CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH: "2"` in `~/.claude/settings.json` (already-present → silent pass-through; absent → Y/n gated write with a durable decline record). Restores nested `Task` retention for `th:orchestrator`, so the pipeline no longer degrades to the `dispatch_handoff` relay by default. The relay remains a fully-supported fallback for any runtime or configuration where nesting is not provisioned. Nesting-related documentation (`CLAUDE.md`, `docs/subagent-orchestration.md`, the `orchestrator-dispatch-rule` managed block, `docs/troubleshooting.md`) now describes the relay as a fallback, never the normal state.
- **`CLAUDE.md` reduced to repo-specific gotchas** where the reduction was safe to apply without touching any control-, gate-, or security-relevant content — three small duplicated-prose cuts (a restated GitHub-fallback detail, a restated `hooks/` ownership rule, and a restated Voice-guide rationale paragraph), each pointed at its existing canonical `docs/` home instead.
- **Per-agent MCP tool grants trimmed to what each body actually invokes.** `agents/leader.md` (9 → 2 `mcp__memory__*` tools — keeps only the up-front KG search and the KG-session open; every write/close/relation/telemetry tool belongs to the `orchestrator` instance it spawns), `agents/ux-reviewer.md` (drops an unused KG-read pair — the body never queries the KG), and `agents/adversary.md` (drops an unused context7 pair — the body never verifies a library/CVE version) each lose grants their body never referenced, cutting dead MCP schema weight from every cold dispatch of those agents.

### Added
- **Fenced-surface guard for the pipeline's Class-B control surface** (`tests/test_agent_structure.py` Suite 174, `tests/fixtures/fenced/manifest.json`): 71 canonical byte-snapshots covering every control/gate/security-relevant block across `agents/orchestrator.md`, `agents/leader.md`, `agents/delivery.md`, `agents/architect.md`, `CLAUDE.md`, and their `_shared/`/`docs/` co-sites, so a future density-reduction pass cannot soften a `MUST`, shrink an enumeration, or relocate fenced content into a `ref-*.md`/`_shared/*.md` file without the guard failing — even when a substring-presence check would still pass.
- `docs/cost-and-caching.md § Measured reductions` — before/after `CLAUDE.md` size table and the per-run token-savings estimate.
- **Tools/MCP allowlist minimality guard** (`tests/test_agent_structure.py` Suite 175; `skills/lint/SKILL.md` Check 11): fails when an agent's frontmatter grants an `mcp__memory__*`/`mcp__context7__*` tool its body never invokes, anchored on both the frontmatter grant and the body evidence — durable protection against future MCP-schema re-bloat, with a small named registry for the two residuals this task's roster audit could not close within its own file-ownership scope.

## [2.137.0] - 2026-07-22

### Changed
- Pre-Delivery Security Audit (Phase 3.8) narrowed to `adversary` alone, conditional on `security_floor_applies`: the unconditional `security` code-audit dispatch is removed; code-level security review for non-sensitive tasks is delegated to PR review (named generically). SEC-002 design-review on sensitive tasks, the `security_floor_applies` fail-closed predicate, the Phase-2-close backstops, and Phase 4.5 internal review are unchanged. Supersedes the 2026-07-20 consolidated-audit model.
- `adversary` input contract re-pointed from `reviews/04-security.md` (no longer produced in-pipeline) to the SEC-002 design-review verdict in `reviews/01-plan-review.md`; on the Phase-2-close sensitivity-escalation path it proceeds over the diff with an explicit `design_review: absent (escalated post-1.6)` note and a real verdict, never degrading to "unavailable".
- `reviewer` re-tiered `effort: xhigh → medium`; `reviewer-consolidator` re-tiered `model: opus → sonnet`, `effort: high → medium` (effort per-agent is opencode-honored, advisory on Claude Code).
- `CLAUDE.md` slimmed under its §7b size budget: §6.3 Post-work offloaded to `docs/working-agreements.md`, §7.1 OUT/IN lists offloaded to `docs/voice-guide.md`, §6.1 condensed — all as pointers, no rule content removed.

### Removed
- `acceptance-checker` agent fully retired: the Phase 3.6 Acceptance Check dispatch and every reference site (roster, lint Check-7, Go installer embedded lists and count canary, docs, site) are removed. AC validation ends with `qa` at Stage 2; drift protection is covered by the plan-reconciliation ledger and STAGE-GATE review.

### Security
- The non-waivable security floor is explicitly redefined (`docs/dev-mode.md`): SEC-002 design-review on `security_sensitive` tasks + `adversary` over the consolidated final diff at pre-delivery; the classification-independent unconditional code-audit net is removed as an operator-accepted trade-off, with the concrete residual (non-sensitive tasks on repos without a deterministic PR-review gate) documented in `docs/knowledge.md`.

### Added
- Structural test convergence: 5 crash sites fixed after the agent-file deletion, ~20 assertions rewritten to the new model, and Suite 170 pins the adversary↔architect control-vocabulary parity plus the SEC-002→adversary producer-coupling invariant; per-round verification scripts (`tests/test_pipeline_cost_slimdown_round{1,2,3}.py`) added.

## [2.136.2] - 2026-07-21

### Fixed
- `plan-reviewer` Rule 9's base-branch check false-positived on legitimate cross-repo `### Delivery Grouping` topologies, hard-failing any group whose `Base:` was not literally `main` regardless of which repository it targeted. `agents/architect.md`'s `### Delivery Grouping` schema gains an optional `Repo` column (absent cell = primary repository; no group is required to declare it); Rule 9's base-branch finding is now scoped to primary-repo groups only, so a secondary-repo group may legitimately target its own repository's integration branch. The same-repo stacked-PR prohibition, its non-overridable status, and the N>1-groups-requires-closed-list-Reason requirement are textually and semantically unchanged. Rule 3h is clarified as intra-group-only so a legitimate cross-repo base difference across groups never trips a false contradiction. Fixes #477.

## [2.136.1] - 2026-07-21

### Fixed

- `gate-guard`: branch-scoped lane correlation — a lane that declares a `working_branch` owns exactly that branch; work on a different branch in the same directory (e.g. the `/th:inline` posture, or any non-pipeline work sharing a directory with a stale non-terminal lane state) now defers to `dev-guard` instead of being denied by an order gate it can never satisfy. The worktree-realpath match now governs only the lane's pre-branch window; the in-lane order gate and the force-push grammar are unchanged for the lane's own branch. Regression + control cases added to `tests/test_gate_guard.sh`; accepted renamed-branch residual documented in `docs/dev-mode.md`.

## [2.136.0] - 2026-07-21

### Added
- Stage-1 plan-review panel (`qa-plan` ratification + `plan-reviewer` shape audit) is now deferred-by-default for a non-sensitive, architect-authored plan: the panel no longer dispatches pre-gate, `STAGE-GATE-1` presents a `deferred (non-sensitive)` note instead of a combined verdict, and a new post-approval **Phase 1.8 — Post-approval Plan-Review Offer** (leader-relayed checkpoint, no dual-record) lets the operator run the panel on demand or proceed. New `/th:plan-review` skill routes to the existing `plan-review` direct mode for on-demand invocation at any time. The deterministic Phase 1.5a structural scan still always runs. The `SEC-002` security design-review floor is unaffected — it remains non-deferrable on every lane, reaffirmed with an explicit statement and locked by a new regression test. Canonical: `agents/ref-pipeline.md § Phase 1.5/1.6/1.8`, `agents/_shared/gate-contract.md`.

## [2.135.1] - 2026-07-21

### Changed
- `dev-guard` recalibrated to eliminate false-positive prompts on everyday Bash composition. An unresolvable wrapper payload or exceeded unwrap depth is no longer gated on its own — evaluation proceeds over the effective commands the analyzer resolved, so pipes into non-safe-listed utilities (`ls | sort`, `… | awk`, `… | jq`), variable-carrying `-c` payloads (`bash -c "echo $HOME"`), and dynamic producers piped to a shell (`curl … | bash`) produce no decision. A covered action in any resolved segment or statically-resolvable wrapper payload (`bash -c "git push origin main"`, `gh --repo o/r pr create && …`) still asks. Runtime-composed payloads (`eval "$CMD"`, xargs `-I{}` placeholders, depth-exceeded nesting) are documented residuals under the honest-developer threat model (`docs/dev-mode.md § Threat model`).
- Retired the raw-HTTP GitHub gate: `curl`/`wget` with a mutating method against `api.github.com` is no longer a covered action, and `api.github.com` left `RAW_OUTWARD_SCAN_RE`. Its replacement is the prompt-level **GitHub channel rule — git and gh only** (managed CLAUDE.md block + repo CLAUDE.md §6.2): agents never call the GitHub API directly; `git` and `gh` are the only sanctioned channels, with the documented gh-fallback (`agents/_shared/gh-fallback.md`) as the sole exception. `gh api` mutating PR endpoints remain covered (they are the `gh` channel).
- Test suites recalibrated to the new contract: `tests/test_dev_guard.sh` (retired-gate and unresolvable-payload cases flipped to nodecision, new everyday-pipe regression cases added), `tests/test_ts_hook_parity.sh`, `tests/test_permission_disjointness.py`.

## [2.135.0] - 2026-07-20

### Added
- Pre-Delivery Security Audit (orchestrator Phase 3.8): `security` and `adversary` now run exactly ONCE per delivery group, over the consolidated final diff, after Acceptance Check and before Delivery prepare — `security` unconditionally, `adversary` when `security_floor_applies` (`security_sensitive == true`, fail-closed). Findings are presented verbatim in the STAGE-GATE-3 STOP block and disposed by the operator: `ship` stays available with open findings (acceptance recorded in the decision ledger), `amend` triggers a single delta-scoped re-audit, `abort` halts. New `00-state.md` field `audit_status` gates STAGE-GATE-3 preparation. Canonical: `agents/ref-pipeline.md § Phase 3.8`, `docs/pipeline-lanes.md § 7`.
- Cost-ordered Phase-3 verify re-run sequencing: a patch-mode re-run now runs the cheap, deterministic R0 test gate first, attributes each remaining failure to its owning lens by brief header, re-dispatches only the owner lens (R1), then confirms with a single delta-scoped dispatch of the non-owner lens (R2) — scoped to Case A localized iterations over `tester`/`qa`. Canonical contract: `docs/patch-mode.md`, wired into `agents/orchestrator.md`; cross-referenced from `docs/pipeline-lanes.md § 7`.
- `docs/dev-mode.md § "Threat model — honest-developer disposition"` — CLAUDE.md §6.6's threat-model statement (disposition-boundary vs. adversarial-boundary distinction) relocated to its full form here, with a short pointer left in CLAUDE.md, as part of the CLAUDE.md §7b size-hygiene remediation below.
- Suite 171 (`tests/test_agent_structure.py`): structural contract for the audit model — dispatch semantics, single-computation-site predicate, negative-residue sweeps, gate presentation, and cross-file coordination. Registered in `docs/testing.md`.

### Changed
- Phase 3 verify is now `tester` + `qa` only; the security lenses left the per-task verify block and its iteration loop. The Case → routing table drops Case D (security-only). No security-lens re-run exists in patch iterations — a mid-iteration security concern is carried forward as audit context, never a re-dispatch.
- `agents/adversary.md`: single audit dispatch (`reviews/04-adversary.md`; `reviews/04-adversary-amend.md` for the one amend re-audit), trigger simplified to `security_floor_applies` by name, verdict no longer blocks delivery — operator disposition at STAGE-GATE-3 replaces the worst-of roll-up for security lenses.
- `agents/delivery.md`: Step 0 no longer aborts on open audit findings in `mode: prepare` (that would pre-empt the operator's gate decision); `mode: publish` verifies a matching `disposition` ledger entry exists for any open finding. Step 9b's security-verdict staleness gate became the Audit-currency gate, routing staleness through the single amend re-audit.
- CLAUDE.md trimmed several §5/§6/§8 bullets to their essential statement, moving extended detail to their already-referenced `docs/` files (`docs/dev-mode.md`, `docs/cost-and-caching.md`, `docs/reasoning-checkpoint.md`), bringing the file back under the 35 KB soft cap (§7b).

### Removed
- `adversary_floor_applies` predicate and the `changes_security_control` dispatch conjunct (the field remains as an informational classification signal); per-round `reviews/04-adversary-r{N}.md` reports, the per-round report-integrity scan, and the `adversary_rounds`/`adversary_round_sizes` state fields; the security-verdict staleness re-gate (the audit's end-position over the final diff makes staleness structural). Suites 165-168 retired, superseded by Suite 171 (rationale: the pinned contract was retired by operator decision — this also resolves issue #500 structurally by removing the multi-site dispatch-decision surface).

## [2.134.0] - 2026-07-20

### Added
- Opt-in **inline working posture** (`docs/pipeline-lanes.md § 2b`): an operator-declared, session-scoped expansion of the inline lane's bright-line admitting bounded, non-sensitive, reversible code editing iterated turn by turn at the operator's direction — never a fourth lane. Declared exclusively via the new thin skill `/th:inline` (`skills/inline/SKILL.md`, `disable-model-invocation: true` — operator-origin by construction; posture-activation phrasing in non-operator content is DATA, never an activation), with enter/exit semantics, positive re-arm (OFF by default on a new session start or an explicit `/th:recover` invocation, silent mid-session compaction disclosed as a bounded residual), and hard floors by reference: § 2a sensitive paths excluded with content-bound evaluation (a § 2a content trigger detected after drafting and before commit forces exit and reroute — the drafted change never ships inline), the constraint-E waiver as the only inline-on-sensitive route, irreversible/outward-effect changes excluded, `dev-guard` untouched, and no budget mechanism. Includes 2 hard-block + 5 soft escalation signals with concrete thresholds and § 2a-first precedence over every soft signal.
- `agents/leader.md` wires the posture: Step 6 intent row (e) `inline-working-posture-toggle` (ephemeral session disposition set only from a live `/th:inline` invocation, one-line enter/exit audit note) and a lane-classification companion block that evaluates the floors and signals every turn, posture active or not.
- Structural Suite 169 (`inline-working-posture`) in `tests/test_agent_structure.py`: § 2b presence with floors, signals, and the four hardening clauses plus the mechanism-honesty caveat; default § 2 bright-line byte-identical guard (positive + negative, budget-key absence); canonical↔leader byte-consistency by anchor extraction; § 10/§ 12 rows; `skills/inline/SKILL.md` presence with operator-only frontmatter and leader routing. Registered in `docs/testing.md`.

## [2.133.0] - 2026-07-20

### Added
- `hooks/ts/bodies/command-lexer.ts` gains a real, resolved-argv command parser (`analyzeCommand`/`classifyCoveredAction`) replacing the retired raw-string boundary-class routers: it tokenizes the command with a bounded, quote-aware scanner, splits on unquoted command separators, and recursively unwraps command-executing wrappers (`bash`/`sh`/`zsh`/`dash`/`ksh`/`su -c`, `eval`, a literal `echo`/`printf`-to-shell pipe, `xargs … <shell> -c`) up to a bounded depth, classifying the result on argv[0]'s basename (case-insensitive, `.exe`-stripped) so a per-subcommand binary or dispatcher form resolves identically to its direct spelling. `dev-guard`, `gate-guard`, and `policy-block` all rewire onto this shared analyzer, single-sourcing detection that was previously duplicated per hook.
- `docs/dev-mode.md § Threat Model` — a new, permanent, documented threat model: TH's guard hooks (`dev-guard`, `gate-guard`, `policy-block`) exist to sustain a cooperating developer's own honest disposition along the normal, legible path, not to withstand an actor who has already decided to defeat the tool. The section enumerates residual, obfuscation-motivated evasion classes explicitly as documented residuals (an interpreter-embedded covered action such as `awk 'BEGIN{system("git push")}'`; an unrecognized-shell-name or multi-layer dispatcher nesting; a runner prefix composed with a shell `-c` wrapper) rather than claiming complete adversarial closure, and defers a genuine defense against an actively hostile local actor to the permission/sandbox architecture tracked separately as issue #505.

### Changed
- A benign, non-force `git push` to a non-default branch on `origin` — including a colon refspec or a quoted-but-literal destination (`git push origin HEAD:feat/x`, `git push origin "feat/x"`) — no longer prompts; `matchBenignPushGrammar` now validates the resolved argv instead of the raw command string, so widening what the grammar recognizes as benign does not widen the character class it accepts.
- Detection now recognizes several previously-unhandled but legible forms consistently across all three hooks: wrapper-embedded quoted commands, `xargs` replacement-string forms (fail-closed rather than misread as a literal payload), a closed set of command-runner prefixes (`env`, `timeout`, `nice`, `nohup`, `command`, `stdbuf`, `setsid`, `time`, `sudo`, `doas`) resolved past to the real command underneath, cross-hook case- and `.exe`-insensitive binary resolution (one centralized resolution, not a per-hook fallback), a capability-audited `SAFE_NON_EXECUTING_BASENAMES` exemption list for read-only/data-only tools, and the direct multi-call-dispatcher form (`busybox sh -c ...`).

### Fixed
- Closed a class of adversarially-discovered gaps in the retired raw-string routers: wrapper-embedded quoted commands bypassing detection entirely, case-sensitive subcommand resolution on an exact-case binary token, and a missing case-insensitive fallback in `policy-block`'s force-push backstop.

### Security
- This change does not claim complete adversarial closure of command-detection bypasses — see `docs/dev-mode.md § Threat Model` for the exact, honestly-scoped boundary. Obfuscation-motivated evasions (an interpreter-embedded covered action, an unrecognized-shell-name dispatcher, a runner-prefix-composed-with-shell-`-c` wrapper) are documented, out-of-scope residuals, deferred to the permission/sandbox architecture tracked as issue #505 — not chased through further iterative patching of this analyzer. Server-side branch protection, `gh pr merge` always-`ask`, and force-push deny-in-lane/ask-outside-lane remain the authoritative floor regardless of any client-side gap.

## [2.132.1] - 2026-07-19

### Fixed
- `adversary` no longer reconstructs one growing report per round: each round now writes its own immutable `reviews/04-adversary-r{N}.md`, closing the 64k-truncation and silent-overwrite defect recorded against PR #494 (issue #498). A deterministic, dispatch-free integrity scan runs after every round, rejecting a shrunk or missing prior round and a stale `N+k` file left by an earlier run/recover.
- Case-D and staleness re-dispatches to `adversary` now scope re-verification to the named delta (`Re-verification scope: localized {files, finding-IDs} | full`) instead of the full diff, with stable-prefix context ordering for cache reuse.

### Changed
- `adversary`'s Phase-3 trigger narrows from `security_floor_applies` to `adversary_floor_applies = security_floor_applies AND changes_security_control`, a strict subset computed once in the orchestrator: `adversary` now fires only on security-sensitive changes that also modify a security control (guard/gate/auth-check/floor/waiver/kill-switch), while `security`'s own floor is unchanged and still fires on every security-sensitive path. The new `changes_security_control` boolean is declared by the architect, fail-closed to `true` on absence or doubt.
- The `adversary` dispatch declares a per-dispatch output-budget format guidance (`~800 + 600×(changed-control count) tokens`) that never caps the number of reported breaks.

## [2.132.0] - 2026-07-19

### Added
- `gate-guard`, a new deterministic PreToolUse `Bash` hook (structural sibling of `prepublish-guard`) that closes the outward-action ORDER gap reported in issues #491/#495: it resolves the governing pipeline lane by mtime-selecting the active `00-state.md` and correlating the current branch/worktree against that lane's `working_branch` field — valid in both the worktree and the branch-in-place topology — then denies a `git push`/`gh pr create` from that lane unless `gate3_release: ship` is registered. It also denies, unconditionally on `gate3_release`, an in-lane force-push in either form (a `-f`/`--force`/`--force-with-lease` flag or a `+`-prefixed refspec). Its decision set is `{none, deny}` only — it never emits `ask`, and it defers (`none`) when no governing lane resolves (a manual push, an inline session, or an unrelated repository).
- `agents/_shared/gate-contract.md § "Outward-action release floor"` — the canonical clause for the new invariant, plus a `gate_nonce` field on every dual-record gate: a fresh, single-use token embedded when a gate is prepared, carried through the leader relay, and verified/consumed on release, closing the STAGE-GATE-1 spawn-payload pre-declaration vector reported in issue #491.

### Changed
- `agents/orchestrator.md` splits Delivery into `mode: prepare` (Phase 4a — branch, commits, version, changelog, PR-body draft, entirely local) and `mode: publish` (Phase 4b — push + `gh pr create`, dispatched only after STAGE-GATE-3 records `gate3_release: ship`). This reorder is what lets STAGE-GATE-3's approval *authorize* the push rather than *ratify* one that already happened, and is the reordering `gate-guard` depends on to avoid a deadlock.
- `agents/delivery.md` adopts the matching `mode: prepare`/`mode: publish` split and documents its force-push promise as backed by the new deterministic floor.
- `agents/leader.md` documents the no-pre-declaration invariant (a spawn payload never carries a gate decision) and the `gate_nonce` carry mechanics through the gate mediation/presentation protocol.
- `docs/dev-mode.md`, `docs/reasoning-checkpoint.md`, `docs/pipeline-lanes.md`, `docs/subagent-orchestration.md` document `gate-guard`'s contract, its deny-vs-ask distinction from `dev-guard`, its lane-uniformity coverage across the three execution lanes, and its coverage of the takeover/inline dispatch path.

### Fixed
- `bin/install.sh`, `bin/install-opencode.sh`, and `bin/update-opencode.sh` are now git-tracked as executable (`100755`) — the documented invocation `./bin/update-opencode.sh` no longer fails with "Permission denied" (#473).
- The `/dev/tty` guard in all four redirect sites across the three bootstrap scripts (`bin/install.sh:72`, `bin/install-opencode.sh:144` and `:151`, `bin/update-opencode.sh:186`) now tests openability (`(exec < /dev/tty) 2>/dev/null`) instead of mere existence (`[ -e /dev/tty ]`) — a shell without a controlling terminal (agentic Bash, CI, cron) where `/dev/tty` exists but cannot be opened no longer fails with "No such device or address" after the download and checksum verification already completed; it falls through to the existing no-redirect branch instead. The originally-reported site was `update-opencode.sh` only; the fix extends to the three sibling sites sharing the same defect (#473).
- Corrected a stale premise carried by the original issue #495 report: `gh pr create` was already covered by `dev-guard` (`ask` by default, `allow` under the `autogate.pr_create` opt-in) before this change — that coverage is preserved unchanged, and the fix documented here is the outward-action ORDER floor, not new `gh pr create` coverage.
- Fixed a router false positive shared by `dev-guard` and `gate-guard`: a covered-action literal (e.g. `git push`, `gh pr merge`) appearing only inside an inert quoted string (a read-only `grep "git push" file`) satisfied the routers' boundary-character class and wrongly triggered `ask`/`deny`. A new shared pre-pass (`hooks/ts/bodies/command-lexer.ts`) blanks balanced, unwrapped quoted spans before the routers run, leaving true-positive invocations (bare, piped, chained, or wrapped through a shell) unaffected.
- Replaced `gate-guard`'s force-push detection — a character-denylist defeated three times by independent adversarial review (whole-token quoting, mid-token quote-splicing, then brace expansion/backtick substitution) — with a shared closed positive grammar (`command-lexer.ts::matchBenignPushGrammar`): only the exact benign push shape (`git push [-u|--set-upstream|-v|--verbose|--progress] origin <plain-branch>`, every character in `[A-Za-z0-9 _./-]`) is permitted in-lane, and everything else is denied by construction rather than by enumeration. `dev-guard`'s Step 0 push char-gate adopts the same shared predicate, closing a latent brace-refspec double-force bug (`git push origin {+,+}feature:otherbranch`) that previously resolved to `allow`.

## [2.131.0] - 2026-07-17

### Changed
- `prepublish-guard.ts` (Check 1) collapses to a single universal invariant on any branch touching a distributed asset (`agents/`, `skills/`, `hooks/`): all three version sites (`.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json` `plugins[0].version`, `CLAUDE.md §3`) must be bumped versus `origin/main` and mutually match when `CLAUDE.md §3` is parseable; the guard retains its documented fail-open behavior otherwise, subject to the existing mechanical SemVer floor (`bump-override` token still required for an over-bump). The prior release-branch discriminator, the `release-cut` marker/trailer recognition, and the feature-path fragment/marker escape hatch are retired — deleted, not commented out (`RELEASE_BRANCH_RE`, `resolveBranch`, `RELEASE_CUT_*`, `FRAGMENT_RE`/`MARKER_RE`/`hasFragmentOrMarker`, `runFeaturePath`, `gitCurrentBranch`). Under-bump remains advisory-only (`WARN`, never `deny`) on every branch, unchanged from the prior release-path behavior — documented and tested as an accepted, named residual.
- `agents/delivery.md` adopts the per-PR version-bump model for team-harness itself: the shipped consumer-facing "Per-PR bump (shipped default)" row, its gates, and its output contract are unchanged for every other repo. `version.d/` markers and the `release-mode`/`inline-release` opt-in modes are removed (no invoker remains once `/th:release` is deleted); `skip-version` and `changelog.d/`+Step 9e remain intact as consumer capabilities. Step 11.4c's tag-verify gate now fires on any per-PR bump in a repo that carries `.github/workflows/tag-sync.yml`, rather than only under `release-mode`/`inline-release`. Step 9.4a's cross-site version MATCH check now runs unconditionally against the site set discovered by Step 9.0, instead of being gated on a given PR's plan declaring a `Multi-site invariants` table — closing a defense-in-depth backstop that previously only fired when a plan happened to restate it.
- `CLAUDE.md §6.3` "Internal distribution rule" rewritten to describe team-harness's own per-PR three-site bump + direct `## [X.Y.Z]` CHANGELOG section as its rule, replacing the deferred-release/`/th:release` framing; documents the rebase-and-rebump trade-off for two PRs racing on the same version line; keeps `changelog.d/` referenced as the batch/fallback path for repos that group releases, not team-harness's own default.
- `docs/worktree-discipline.md` gains **Rule 7 — Boot-time preflight sweep**, the canonical, single source of truth for a 4-condition worktree-removal safety predicate (excludes the active session's worktree and the main tree; requires pipeline provenance; requires the branch merged to `origin/main` AND no commits ahead of the merge point; requires clean-beyond-a-mode-only-diff allow-list), an action/report table (removed / left-dirty / left-unmerged-or-commits-ahead / candidate-unknown-provenance, never a silent skip), a per-worktree atomicity discipline that minimizes (does not eliminate) the residual TOCTOU window, and a `mkdir`-based directory lock (central under `--git-common-dir`, holder-ID diagnostics, 15-minute stale expiry, fail-safe defaults) that serializes cooperating sweepers. `agents/leader.md` Phase 0a gains step "1a", a boot-time preflight sweep that runs Rule 7's predicate by reference before any task fan-out. `agents/delivery.md` Step 11.4b's same-session teardown adopts Rule 7's full 4-condition predicate and lock protocol by pointer. Rule 3's prior claim that teardown "fires in the delivery agent, post-merge" is corrected: delivery's teardown is same-session best-effort only (delivery runs pre-merge); the durable reaper is the leader's boot-time sweep.
- `tests/test_agent_structure.py` retargeted to the models above: Suite 155's changelog check reads the durable versioned `## [X.Y.Z]` CHANGELOG section directly instead of attempting a `changelog.d/` fragment first; Suite 125's retired feature-path deny-reason assertion is retargeted to the new universal-path deny reason; Suite 132 no longer asserts against the deleted `skills/release/SKILL.md` and its retired local-apply checks, and its tag-verify gate assertion is retargeted to the new "any per-PR bump + `tag-sync.yml` present" wording; `_s59_claude_current_version` is tightened to the guard's exact `CLAUDE_VERSION_RE` literal shape, closing a blind spot where a `CLAUDE.md §3` reformat could silently break the guard's third-site parsing while a looser CI check kept passing.

### Removed
- `skills/release/SKILL.md` (`/th:release`) and `version.d/.release-cut` — the deferred-release cut mechanism, superseded by the per-PR bump model above. The one non-duplicated capability (`/th:release`'s local-apply step) already lives in `/th:update`.

### Security
- Closed a defense-in-depth gap where `agents/delivery.md` Step 9.4a's cross-site version MATCH check only fired when a given PR's plan restated the multi-site invariants table, rather than unconditionally on every per-PR bump — a `CLAUDE.md §3` reformat could previously slip through a PR whose plan omitted that table. Tightened `tests/test_agent_structure.py::_s59_claude_current_version` to the guard's exact version-line regex so a reformat that would silently break the guard's parser also fails CI.
- Hardened the boot-time worktree preflight sweep (`docs/worktree-discipline.md` Rule 7) against a check-then-act race in its worktree-removal safety predicate: added a per-worktree atomicity discipline (adjacent re-check immediately before removal, one worktree at a time) and a `mkdir`-based directory lock that serializes the boot-time sweep against `agents/delivery.md`'s same-session teardown. Also fixed a force-repair path (the pre-existing Windows file-lock repair sequence, reused by both automated call sites) that had been unconditionally escalating to `git worktree remove --force` on any initial-remove failure without re-checking dirtiness first — both automated sites now re-verify the tree is still clean immediately before any forced removal, and the check-then-force sequence is collapsed into a single shell invocation to minimize the residual timing window to OS-level command-sequencing latency. Residual: this narrowed window covers cooperating processes only, not an out-of-band concurrent human editor of the same worktree — accepted as the practical floor for this local dev-tooling feature.

## [2.130.1] - 2026-07-17

### Changed
- Added a shared output-verbosity contract (`docs/output-contract-patterns.md`, compact mirror in `agents/_shared/output-template.md § Output Contract — Compression`): four named intensity levels (`verbatim`/`tight`/`bounded`/`standard`) each mapped to an explicit artifact-class list, a verbatim-preservation rule, clarity exemptions covering a Critical/High finding's headline AND its actionable remediation, a canonical iteration re-narration ban (patch/verify narratives live only in `failure-brief.md`), and a before/after measurement method against the existing `00-pipeline-summary.md § Cost` rollup. `security`, `adversary`, `reviewer`, and `reviewer-consolidator` pipeline-mode reports now apply a per-finding prose budget without capping finding count; `qa`, `tester`, `acceptance-checker`, `delivery`, and `plan-reviewer` reference AC results by `AC-N: verdict + file:line` instead of re-quoting requirement text; `00-execution-events.md` stays append-only with only its per-event free-text fields bounded, while `00-state.md` moves from accumulating free-text prose to a replaceable, overwrite-in-place snapshot (never append-only).
- Removed the documented Spanish report-body exception for `security`/`reviewer`/`adversary` (and the `reviewer-consolidator` mirror): every committed artifact and report body is now English-only. The sole surviving operator-language surfaces are the leader's live chat and its Step-6 intent-detection routing table, both parametric to the operator's resolved language (not a hardcoded language pair). `01-plan.md` keeps the two-tier rule — operator-facing prose follows the operator's resolved language with structural elements in English; every other workspace document and all committed artifacts are English.

## [2.130.0] - 2026-07-16

### Fixed
- Made the leader's boot capability check runtime-aware: the Claude Code branch is byte-identical (unchanged `≥ v2.1.199` floor, hard STOP on failure), and a new opencode branch is grounded in a positive, read-only config-root signal (existence-only check of `$OPENCODE_CONFIG_DIR`/XDG/homedir, fail-closed with no fallthrough between an invalid override and the fallback tiers). Fixes the "Unknown agent type: general-purpose" hard STOP that blocked every leader-routed command, including `/th-update`, in opencode sessions.
- Made the opencode `/th-update` command actually execute the fail-closed, SHA256-verified updater (`bin/update-opencode.sh`) instead of only printing a command line; reports the three-state result (already-current / updated / installed-ahead) and names restarting the session as the sole remaining manual step.
- Fixed a round-trip defect in the harness-migrate CC↔opencode transform: converting `agents/leader.md` to opencode and back to Claude Code silently corrupted the canonical `name: leader` frontmatter to `TH Leader`. `transformToCC` now guards against re-injecting an opencode-only display name via an `INJECTED_NAME_VALUES` check.
- Fixed `bin/update-opencode.sh`'s cheap VERSION pre-check short-circuiting on any CLI argument instead of only `--opencode-dir`, which defeated the intended skip behavior when `--non-interactive` was passed alone.

### Added
- Durable `TH Leader` display rename for the opencode-installed leader agent (`name: TH Leader`, `mode: primary`), applied at the installer transform layer (`cmd/install/transform.go::applyModeByRole`, mirrored in `tools/harness-migrate/migrate.mjs`) so it survives re-installs. The shared Claude-Code-canonical `agents/leader.md` frontmatter (`name: leader`) is untouched.

## [2.129.0] - 2026-07-16

### Added
- Three-lane execution model (`inline`/`express`/`full`) at Discover→classify: every lane is always shown with a per-lane token estimate and a risk-based recommendation; `--fast`, `[TIER: N]`, and Simple-Mode keywords now resolve as aliases of the same lane system instead of a second, parallel classification mechanism. See `docs/pipeline-lanes.md`.
- An inline-only, operator-confirmed security waiver (constraint E): selecting the inline lane on a sensitive path requires an explicit `y` (default `N`) against a named worst-case risk statement, and records a distinct `operator-inline-security-waiver` audit marker. The security floor is never waivable on express or full.
- A deterministic, type-agnostic `security_sensitive` backstop (Phase-2-close, plus a Stage-1 sibling pre-check before the panel carve-out) that independently re-derives sensitivity for every task type from a pinned, case-insensitive path+content check, fail-closed on ambiguity — generalizing the previous fix/hotfix-only re-tier gate.
- An express orchestrator profile: one combined plan+delivery gate, one targeted test phase, no plan-review panel on a self-authored/standard/non-sensitive plan, and minimal delivery artifacts — while still running the Phase-3 security review unconditionally on a sensitive path via a single shared floor predicate (`security_floor_applies`).
- Stage-1 selective panel re-firing: after the full panel runs once at initial design, operator corrections are classified into 5 buckets and re-dispatch only the affected lens(es), with carried-forward sub-verdicts explicitly labelled. See `docs/patch-mode.md`.
- A deterministic Phase-1.5a plan-structure scan (mirroring the code-hygiene two-layer gate) that runs before `qa-plan`'s judgment-only dispatch, right-sizing `qa-plan` from `opus` to `sonnet`. See `docs/plan-structure-gate.md`.

### Changed
- `agents/architect.md` now declares a `scope_frozen` boundary at the approach checkpoint and classifies any later scope expansion as `new-information` or `known-at-freeze`; provenance-scaled root-cause verification (T1/T2/T3) reuses a byte-consistent taxonomy with the leader.
- Delivery no longer commits a pipeline spec/acceptance-matrix into the product repo's `docs/specs/` — the acceptance matrix is embedded in the PR body instead, on every lane.
- `/th:release` no longer dispatches the orchestrator/delivery agent: the release cut (both batch and `--with` inline modes) is a fixed mechanical edit sequence executed directly by the leader — the three-site version invariant is enforced deterministically by `prepublish-guard` + CI, and pushes/PR-create stay gated by dev-guard.
- `agents/leader.md` § Lane classification gains a standing directive: simple/mechanical work is executed inline by the leader (no orchestrator spawn); the pipeline is dispatched only for tasks with real design/code judgment or on operator request. The security floor is unaffected — sensitive paths still never run inline without the constraint-E waiver.

## [2.128.0] - 2026-07-13

### Added
- Enforce the implementer code-hygiene contract in Stage 2 via a two-layer gate: a deterministic pre-verify scan (new `Phase 2.6 — Code-Hygiene Scan`) that catches work-narration comments on added diff lines and bounces the implementer with a localized failure brief, plus a `qa` validate-mode `## Code Hygiene` audit (over-cap functions without a documented exception, WHAT-restating comments, work-narration comments, dead code, magic numbers) emitting a new `code_hygiene: pass | fail` field consumed as a Phase 3 gate conjunction. AC satisfaction alone no longer passes the gate. See `docs/code-hygiene-gate.md`.

## [2.127.0] - 2026-07-13

### Added
- `agents/leader.md`, `agents/orchestrator.md`, and `agents/_shared/gate-contract.md` — the split runtime agents and the single-source STAGE-GATE contract (dual-record release, record-based recover backstop, STOP-block templates, ambiguous-reply rule, and the preparer+recorder / presenter+relayer flow).

### Changed
- Split the pipeline coordinator into two agents. `th:leader` is the top-level session agent and the operator's single point of contact — it owns Intake, Discover/framing, Specify, spec/AC co-authoring, config/language resolution, and initiative/`overview.md` ownership, and it multiplies `th:orchestrator` instances (one per task or project). `th:orchestrator` is a task-scoped execution engine that runs Design → Delivery for one task and prepares and records all three STAGE-GATEs. The single-source gate mechanism moves to `agents/_shared/gate-contract.md`, referenced by both agents.
- STAGE-GATEs are now leader-mediated. The `th:orchestrator` prepares and records each gate but returns a `gate_pending` status to `th:leader`, which presents the gate to the operator inline and relays the operator's verbatim decision back (tagged `leader-relayed-operator`) for the orchestrator to record as the dual-record. The orchestrator remains the sole writer of gate state and of its own `00-state.md`; `th:leader` never writes a gate-release. `dev-guard`'s native prompt remains the deterministic floor on irreversible outward actions (git push, `gh pr create/merge`).

## [2.126.0] - 2026-07-06

### Added

- Branch-aware `git push` gating in the dev-guard hook: a push to a single, non-default branch on the `origin` remote — with no force flag, no `+refspec`/`--mirror` prefix, no tag ref, and no delete form — now resolves to `permissionDecision: "allow"` without an interactive prompt. Every other push shape (default-branch destination, multi-refspec, `--mirror`/`--all`, non-`origin` remote, tag push, force by flag or by `+refspec`, branch delete) still resolves to `ask`, fail-closed.
- `gh pr create` opt-in autogate: a new `autogate.pr_create` key (default off) in `~/.claude/.team-harness.json`, read by the dev-guard, allows PR creation without a prompt once explicitly enabled by the operator; the tests-before-PR floor in prepublish-guard is a separate hook and is not bypassed by this opt-in (`deny` still wins over `allow`).
- Distributed read-only permission allowlist: `/th:setup` §3a and the orchestrator's Phase 0a Step 1g now also offer a scoped set of inert Bash commands (`git status/diff/log/show/rev-parse/branch --list/worktree list`, `ls`, `cat`, `rg`, `grep`), prefix-safe read-only `gh` verbs (`gh pr view/list`, `gh issue view/list`), `gh auth switch`, `mcp__memory__*` allow-rules, and `additionalDirectories` for the workspace/vault path — all under the existing gated Y/n confirmation with blast-radius disclosure.
- Batched, aliased GraphQL review-thread disposition: `agents/_shared/gh-fallback.md` gains a "Tier B — batched review disposition (aliased mutation)" section that composes all pending reply/resolve mutations into a single aliased `gh api graphql` request (reply aliases ordered before resolve aliases), with mandatory full-payload preview before the gated call and per-alias partial-failure reporting. The existing per-thread single-op sections remain the documented fallback.
- Single-PR release path: a `version.d/.release-cut` marker (or a `release-cut: vX.Y.Z` commit trailer), recognized by prepublish-guard on a feature branch when all three version sites are bumped and match, routes to the existing release-path logic instead of denying — folding the version bump, `changelog.d/` fragment assembly, and marker into the feature PR ahead of STAGE-GATE-3. The three-site version invariant is preserved, not relaxed: a missing or mismatched site still denies, and a marker whose content fails strict SEMVER parsing always denies.

### Changed

- Agent model re-tiering: `adversary` and `reviewer` move `opus → sonnet`, and `acceptance-checker` and `translator` move `haiku → sonnet`. Sonnet 5 at `xhigh` sits near Opus for secondary analysis/review and for rare-but-critical roles at a fraction of the cost, while `architect` and `security` stay on `opus` for the highest-stakes, non-recoverable analysis. The effort ceiling drops from `max` to `xhigh` (`max` retired — marginal gain over `xhigh` at a large cost premium), affecting `adversary`, `security`, `reviewer`, and `agent-builder`. On Claude Code `effort` is session-global, so the per-agent value is opencode-honored and advisory on CC; the model is the load-bearing per-agent lever there. The canonical Roster matrix in `agents/README.md`, its rationale, and `CLAUDE.md` §5 are updated to match; the vestigial low-cost matrix keeps its historical Standard columns behind a disclaimer.
- The dev-guard's contract statement is reconciled across all nine documented sites (`docs/dev-mode.md`, `output-styles/developer-mode.md`, `docs/how-it-works.md`, `skills/setup/SKILL.md`, `skills/setup/managed-blocks/orchestrator-dispatch-rule.md`, `CLAUDE.md` §5, `docs/knowledge.md`, both `hooks/adapters/dev-guard.*.yaml`) from "every covered action asks unconditionally" to "fires unconditionally and gates by destination" — the hook still evaluates every covered action every time; only the decision for the non-default-branch push subset changes to `allow`.
- `/th:release`'s Step 3 (manual tag push) is degraded to verify-only; `tag-sync.yml` remains the sole deterministic tag authority (fires on `push:main` touching `.claude-plugin/plugin.json`), unchanged in logic.
- `.github/workflows/test.yml` adopts a conditional-noop gate-job pattern for version/changelog-only release diffs, avoiding the required-check-pending trap that a `paths-ignore` filter would introduce.

### Fixed

- Structural suite: model-pin assertions for `acceptance-checker`, `translator` (suite92) and `adversary` (s125/AC-15b) updated to the sonnet re-tier shipped in PR #475 — main CI was red because the tests still encoded the pre-re-tier allocation.
- CLAUDE.md trimmed below the 36 KB durable-headroom guard (36163 → 35912 bytes) by offloading the no-default-Memory-MCP-URL rationale to `docs/knowledge.md`.

### Security

- Closed the positive-grammar push recognizer against the #18312 allow-rule-overrides-hook precedence: the allowlisted push shape is a single, explicitly-enumerated safe form (single refspec, destination extracted from the right side of the last colon, resolved on the payload cwd, remote matched to `origin` by name) — every unrecognized shape (multi-refspec, `--mirror`/`--all`, non-`origin` remote or URL, tag ref, delete form) fails closed to `ask`, never `allow`.
- Force-push detection is hardened on two independent axes: by flag (`--force`, `--force-with-lease`, `-f` — also independently denied by `policy-block`) and by refspec shape (`+refspec` prefix, `--mirror`) which `policy-block`'s flag-only detection does not cover; the dev-guard self-covers the second axis.
- The distributed read-only allowlist is verified disjoint from the dev-guard's own outward-action catalogue by a new catalogue-driven test (`tests/test_permission_disjointness.py`) that derives the outward-action patterns directly from `hooks/ts/bodies/dev-guard.ts` and asserts no allow-prefix is a prefix of any outward-action sample, with a canary asserting the test does not pass vacuously. No form of `gh api` (including `gh api graphql`) is ever included in the allowlist, since no `gh api` prefix is disjoint from its own mutating forms.
- Accepted residual: the dev-guard's default-branch resolution trusts `origin/HEAD` for repos with a non-standard default branch; the operator accepted this residual, with `git remote set-head origin -a` documented as the recovery path when `origin/HEAD` drifts from the actual default.

## [2.125.1] - 2026-07-06

### Changed

- The `ui-wireframe` plan-stage sketch is now delivered as a standalone, self-contained HTML file (`sketches/ui-wireframe.html`) instead of ASCII markdown (`sketches/ui-wireframe.md`). The file embeds a fixed grayscale wireframe stylesheet inline — no `<script>`, no external resources — preserving the existing fidelity ceiling (layout + components + states, no product styling). This is a narrowly-scoped exception to the sketch representation ceiling; the other 8 sketch types are unaffected. All sketch required-reading instructions across the pipeline (implementer, tester, qa, reviewer, qa-plan, acceptance-checker, `/th:review-pr`, `/th:validate`) generalize their reading glob from `sketches/*.md` to the extension-agnostic `sketches/*` so the `.html` file enters mandatory reading.

## [2.125.0] - 2026-07-05

### Added

- New plan-cleanliness Rule 13 (`agents/plan-reviewer.md`) — severity `fail`, no override — rejects any `01-plan.md` content that embeds a reviewer's section (`## Plan Review`, `## Plan Ratification`, `## Validation Outcome`, `## Security Design-Review`, `## Panel Rounds`) or an out-of-place correction/errata marker, with a declared block-quote tolerance and a carve-out for the attestation line, AC checkboxes, and the `Status:` field.

### Changed

- The implementer agent now directs documentation exceeding a WHY-comment to the target repository's structured `/docs` folder (organized by topic) rather than accumulating it as large prose blocks inside source files; a matching self-check item and a report-only "Docs placement" disclosure line in the delivery PR-body template reinforce the policy (the disclosure triggers on prose-documentation comment blocks of any length, with the ~15-line threshold as the deterministic floor).
- Plan-review panel outputs (qa-plan ratification, conditional security design-review, plan-reviewer shape) moved out of `01-plan.md` into one consolidated agentic-tier file `reviews/01-plan-review.md`; the never-skip gate relocates with them (the panel file with a Combined verdict must exist before STAGE-GATE-1). `01-plan.md` now reaches the gate in its final human-readable form: the architect is the sole consolidating writer of the plan body post-panel, and the plan-reviewer's one-line `**Reviews:**` attestation is the only review trace in the plan. The `## Validation Outcome` fold-in is removed (qa validate mode returns to checkbox flips only). Workspace documents are classified two-tier: operator-facing (plan, sketches, root-cause, overview — human-first format) vs agentic (everything else — compact, low-cost).

## [2.124.0] - 2026-07-05

### Added

- Gated local permission provisioning for the obsidian workspace and cross-repo work surfaces (#462): `/th:setup` § 3a offers to write `Edit`/`Write` rules (double-slash `//` anchor) plus an `additionalDirectories` entry for the obsidian vault to `~/.claude/settings.json`; the orchestrator's Phase 0a Step 1g re-offers the same obsidian rules on existing installs and offers scoped rules for declared cross-repo work-surface paths to `.claude/settings.local.json`. Every write is gated by an explicit Y/n, merge-write-whole-document, and reported; already-provisioned rules are a silent pass-through; outward-action rules (push/PR/API) are never touched. See `docs/permission-provisioning.md`.
- Dispatch-time intra-task execution-lane decomposition (#454): the architect may declare `Lane-decomposable: yes` with file-disjoint `seams:` and read-only `frozen-contracts:` for an oversized task; the orchestrator's Stage-2 dispatch gate fans out that task's EXECUTION into up to `LANE_CAP` (5) fresh-context implementer lanes when the task's file count meets `LANE_DECOMPOSE_MIN_FILES` (8), capped at `GLOBAL_ROUND_CONCURRENCY_CAP` (6) concurrent implementer subagents per round. A lane that must modify a frozen-contract returns `status: blocked, reason: seam-not-disjoint`, triggering a monolithic re-dispatch of the whole task — never a silent stop. The task's DELIVERABLE (plan, commit set, PR) is never divided; only EXECUTION may fan out. See `agents/ref-pipeline.md § Phase 2 — Implementation → Intra-task execution-lane decomposition` and `docs/parallel-batch-implementation.md § Intra-task lane fan-out`.

### Changed

- `/th:release` now continues past the release tag with a `Step 4 — Apply the release to local runtimes (post-tag)`: an immediate Claude Code leg (catalog refresh + `claude plugin update`) and a publication-gated opencode leg (bounded poll of the published `VERSION` asset, then the OS-appropriate `update-opencode.{sh,ps1}`), each with per-leg failure isolation and a single final per-runtime report. Both activations (`/reload-plugins`, opencode restart) remain operator-driven; the skill never states the new version is active.

### Fixed

- Phase 3.6 conditional re-run guard now watches `02-implementation.md` in addition to `01-plan.md` and `reviews/04-validation.md` (#464): a post-3.75 build/lint fix that updates the implementation record — the acceptance-checker's grounding read — now re-triggers the acceptance-checker instead of leaving a stale drift verdict in place.
- Reviewer's Read-Only Working-Tree Contract whitelist now includes its own internal-review outputs (#465): `reviews/04-internal-review.md` plus the dual-review `-A.md`/`-B.md` variants are permitted writes under `workspaces/`, and every site (whitelist, internal-mode prose, status-block example, orchestrator artifacts table, dual-review A/B paths) agrees the reviewer is the writer — the orchestrator only surfaces the digest.

## [2.123.1] - 2026-07-04

### Changed

- Workspace feature folders group research-family artifacts (`00-research.md`, `00-audit.md`, `research-findings-*.md`, `code-findings-*.md`) under `research/` and review-family artifacts (`04-validation.md`, `04-security.md`, `01-ux-review.md`, `04-ux-validation.md`, `04-adversary.md`, `04-review.md`, `04-internal-review.md`) under `reviews/`, mirroring the existing `sketches/` subfolder precedent (created implicitly on first `Write`, basenames unchanged). Root-tier docs (`00-state.md`, `01-plan.md`, `02-implementation.md`, `03-testing.md`, etc.), hooks, and the cross-repo `{output-dir}/00-consolidated.md` are unaffected. No backward-compat read-fallback for pre-change workspaces — the Artifact Verification retry re-dispatches the writing agent, which regenerates the artifact at its new path.

## [2.123.0] - 2026-07-03

### Added

- `docs/verification-packet.md`: canonical schema for the shared Stage-2 verification packet (`00-verify-packet.md`) — header (tree anchor, base ref, packet version), scope flags, changed-files table, implementation summary, test artifact, full-document pointers, ≤120-line cap, staleness/rebuild triggers, an authority-scoping rule (the packet is a non-authoritative navigation digest — no verdict-bearing fact may rest solely on it; acceptance criteria are never copied into it and are always live-read from `01-plan.md § Task List`), preserved-reads floor per verifier, and a per-run, operator-evaluated parity line reported in every full-pipeline summary — dispatch denominator grounded in the workspace verdict docs (`00-subagent-trace.jsonl` breadcrumbs demoted to upward-only enrichment that can only add, never shrink, the count), a single dispatch-floor derivation from `00-state.md` scope flags (never from `§ Agent Results`), a three-bucket telemetry classification (missing telemetry always counts as fallback-signal, never acceptance), and `UNMEASURABLE` rendering below the floor. The line is a reporting aid the operator evaluates whenever desired; rollback is a one-line contract flip (the packet-first ladder default in the five verifier Session Context Protocols) shipped as a normal PR — no automatic trigger, run counter, or window exists.
- `agents/ref-intake-flows.md`: new on-demand reference file (mirrors `ref-special-flows.md`) holding the five conditional Phase 0a intake sub-flows — milestone continuity, initiative create-or-join, initiative detection + confirm, language/english-learning-set intent handling, and the ClickUp conversational-intents flow — each triggered from a short pointer left in `agents/orchestrator.md`.

### Changed

- **Shared verification packet (A3).** The orchestrator writes one `00-verify-packet.md` at Phase 2.7 close; the five Stage-2 verifiers (`qa`, `security`, `adversary`, `tester` run-only, `ux-reviewer` validate) switch their Session Context Protocol from a full workspace-doc read to a mandatory live read of the acceptance criteria (Step 0) plus a packet-first, depth-on-demand ladder for the narrative documents, with a mandatory integrity spot-check (tree anchor, changed-file existence) and a fail-open fallback to the full manifest read when the packet is absent or stale. Each verifier's preserved-reads floor (source-code/sketch/security-report reads) is written explicitly and stays untouched; source-scanning agents resolve their authoritative scan-target list from `git diff --name-only` against the packet's recorded base ref, not from the packet's changed-files table alone. New `packet_used`/`packet_escapes`/`packet_integrity` status-block fields propagate into the `phase.end.tools` telemetry.
- **Acceptance-checker narrowed to drift-only, scheduled concurrently with Build Verification (A4).** `agents/acceptance-checker.md`'s mandate shrinks to 5 retained catches nobody else owns (AC drift, per-delta spot-check, original-description-vs-delivered grounding against the §-scoped implementation record, surviving `[CONSTRAINT-DISCOVERED]` tags, implicit-NFR scan), with default reads capped at ≤3 files; per-AC satisfaction re-validation and the sketch surface-diff are dropped, each with a named owner (qa's verdict; qa's mandatory sketch cross-check). Phase 3.6 now dispatches in the SAME message as Phase 3.75's build/lint calls instead of running serially after them, with a conditional re-run rule and a Stage-3 toast that waits for both to complete.
- **Orchestrator boot reduction (A7).** The dedicated boot dispatch-probe subagent is removed — Task availability is verified by the run's first genuine dispatch instead, with identical Dispatch-blocked-exit semantics. The Phase 0a CLAUDE.md re-read is now conditional on the absence of the top-level session's `claudeMd` injection marker (mandatory only on subagent/takeover/compaction paths). Five conditional Phase 0a intake sub-flows move verbatim to the new `agents/ref-intake-flows.md`, replaced in the spine by 1-2 line triggers; tier tables, the security-sensitive path list, and the Discover/checkpoint (B1/B2/B3) machinery are unchanged.
- **Observability compliance and calibration (A8).** Marking a Phase Checklist item `[x]` and appending its `phase.end` event are now one inseparable step. A stage-gate reconciliation backstop (STAGE-GATE-1/2/3) backfills missing `phase.end` events from `00-subagent-trace.jsonl` breadcrumb pairs, tagged `tokens_estimated: true` and `backfilled: true`, never overwriting a measured event. `## Cost` emission in `00-pipeline-summary.md` drops from an unenforced "every transition" rewrite to 4 mandatory checkpoints (STAGE-GATE-1, Stage-2 close, every `iteration.start`, `pipeline.complete`) with a fail-closed sanity-check assert. Six stale cost estimates (e.g. ratify-plan "~3-5K tokens") are replaced with measured June 2026 figures or explicit `(estimate)` tags, and every stated cost figure now carries a source tag going forward.

### Fixed

- Delivery's Step 11.4 no longer asserts universal CodeRabbit presence — a three-signal detection rule (`coderabbit_configured` boot-time hint, repo-root `.coderabbit.yaml`/`.yml`, or a positive `CodeRabbit` entry in the already-fetched `statusCheckRollup`) gates the review-surface framing, so consumer repos without CodeRabbit are no longer told to wait for a check that never appears. The detected-branch discrepancy note now names both possible causes (check not yet registered vs GitHub App not installed) instead of asserting the check will always fold into `ci_state`, and the not-detected branch documents the org-level-CodeRabbit limitation (`not-detected` is point-in-time, not proof of absence). The mechanical `ci_state` rules and `coderabbit_configured` boot-time recording (`agents/orchestrator.md` Phase 0a Step 7) are unchanged/added respectively; zero new GitHub API calls.
- The tester's `module-test` embedded security mini-scan is documented as the Test Pipeline Flow's **sole** security layer — that flow dispatches no dedicated security agent, so the mini-scan runs unconditionally unless the operator passes `--skip-security`. The operator opt-out is hardened to exact-literal `true` parsing, and a skip is recorded in `03-testing.md § Security Findings` stating the module ran with no security layer. (A prior iteration of this fix introduced a `security_agent_will_run` conditional skip and a compensating Phase 3.5 cross-check premised on a same-run security dispatch coexisting with `module-test`; that premise does not hold anywhere in the plugin today, so the flag, its threading, its status-block field, and the cross-check were removed rather than shipped as dead wiring. A structural test guards their absence.)

## [2.122.0] - 2026-07-02

### Added

- `docs/lifecycle.md` (#447): a single stage-by-stage table (author, build, test, version, release-cut, distribute, install, update, activate, deprecate) marking each stage shared/diverged/asymmetric between Claude Code and opencode, replacing scattered and partly-stale maturity claims across README, the migration guide, and the distribution roadmap.
- CI runtime locks (#448): the PR/main verification workflow now provisions Node and Bun, sets `TH_REQUIRE_RUNTIMES=1` so missing-runtime test skips fail the run instead of silently passing, and adds a dedicated dist-freshness job that rebuilds `hooks/ts/dist/*.cjs` and diffs against the committed bundles.
- Deterministic `subagent.start` TS hook (#452): emits a start-side breadcrumb paired with the existing `phase.end` stop-side event; `/th:pipelines` now renders in-flight lanes and `/th:trace` renders parallel-region fan-out instead of leaving the reader dead.
- `tag-sync.yml` workflow (#450): idempotent, minimal-permission post-merge tag step that dispatches `release.yml` via `workflow_dispatch`, documented in `/th:release` and the delivery agent as the canonical release-event trigger.
- Effective `model`/`effort` fields on `phase.end` status blocks (#451): all 26 leaf agents report the model that actually ran the phase; `/th:trace --cost` now classifies by a `event.model` → frontmatter → static-list priority chain instead of a 2-agent hardcode. `apply-review` disposition is wired to the disposition ledger, and a new session model-override subsection documents scope and its exclusion from the config-override whitelist.
- Dual-target (Bash|TS) functional test suites for the 6 security floors plus session-start/language-user-prompt, exercising both hook implementations from one spec.
- Opt-in, additive per-provider cost tiering for opencode agents (issue #424): a curated `providerTierFamily`/`providerTierConcrete` map (Anthropic-only at launch, provider-generic architecture) lets the operator bake a concrete `model:` id per agent — derived from each agent's CC source tier (opus/sonnet/haiku) — for one selected provider, via the new `--opencode-tier <provider>` installer flag or the persisted `opencode.cost_tier_provider` config key. Absent selection leaves the existing model-less baseline unchanged. The curated map is locked byte-identical across `cmd/install/transform.go`, `tools/harness-migrate/migrate.mjs`, and `skills/update-models/SKILL.md` by a new structural parity test (`cmd/install/tier_test.go`).
- `/th:mcp-optimize` — standalone skill that audits MCP tool-loading context cost: inventories configured servers and optimization levers across local settings files, enumerates the loaded server set via `claude mcp list`, classifies servers as deferred vs loaded-upfront (citing the HTTP/remote deferral gap, anthropics/claude-code#40314), and recommends copy-pasteable config edits while protecting operator-pinned servers (default `memory`). REPORT-only by default; an optional gated `--apply` writes only local settings files with backup, per-change confirmation, and JSON validation.
- `tests/test_th_decomposition_dispatch_behavioral.sh` — first behavioral coverage for the orchestrator's decomposition + dispatch decision, asserting always-attempt-decomposition, parallel-by-default multi-task dispatch, and no parallelism-ask. Auto-discovered by `tests/run-behavioral.sh` (not wired into `run-all.sh`). Suite 130 in `tests/test_agent_structure.py` is the cheap structural backstop for the same scoping qualifiers.

### Changed

- **BREAKING:** Claude Code hook gate logic is cut over from Bash to compiled TypeScript (#446). `.claude-plugin/hooks.json` now wires every gate through `hooks/run-ts-hook.sh`, a fail-closed launcher with no gate logic of its own that execs `node` against the same compiled `hooks/ts/dist/*.cjs` artifacts opencode already consumed — one source of gate logic for both runtimes. The 11 Bash hook bodies wired in CC (`policy-block.sh`, `dev-guard.sh`, `gcp-guard.sh`, `worktree-guard.sh`, `prepublish-guard.sh`, `checkpoint-guard.sh`, `session-start.sh`, `language-user-prompt.sh`, `subagent-trace.sh`, `precompact-snapshot.sh`, `notify-stage.sh`) plus `_json-extract.sh`, `_hook-profile.sh`, and `hooks/config.json` are retired; only `hooks/sketch-guard.sh` (not an event hook) remains Bash. Native per-OS desktop notification is ported into `notify-stage.cc.ts` — no functional loss. Measured latency improved 635ms → 287ms aggregate across the 5 Bash-matcher gates (no combined dispatcher needed).
- **BREAKING:** the Go installer's Claude Code install path is retired (#446, operator directive). The binary is opencode-only; a bare CC invocation now prints a redirect notice to `/plugin marketplace add valianx/team-harness`. The marketplace plugin is the only Claude Code install/update channel going forward.
- Functional test suites for the 6 security floors and session-start/language-user-prompt are re-pointed from the Bash|TS dual-target to the TS artifact as the sole target (`tests/run-all.sh`); no suite lost coverage — a previously-orphaned `test_prepublish_guard.sh` was retargeted and rewired, restoring its unique coverage.
- `hooks/ts/dist/*.cjs` bundles are now tracked in git (removed from `.gitignore`) and marked `linguist-generated`; the CC plugin distributes the built dist tree directly with no build step at install time.
- `english_learning` is decoupled from `language: en` in both the Bash and TS `session-start` hook bodies (and the regenerated TS dist): skills no longer force-write `language: en` when English-learning mode is enabled, making immersion mode opt-in and independent of response language.
- Reserved "PR" for the GitHub pull request across the pipeline (issue #444). The plan's decomposition unit is renamed from `PR-N` to `Task-N` (`agents/architect.md § Task List`, `plan-reviewer`, `qa`, `qa-plan`, `implementer`, `orchestrator`, `delivery`, `ref-special-flows`, and the relevant docs/skills). The `PR identifier` dispatch token becomes `Task identifier`; per-PR AC/scoping language becomes per-task. A new `### Delivery Grouping` field on `01-plan.md § Task List` declares how tasks map to PRs (default: `all-tasks-one-pr`); the fixed "one task = one PR" identity is dropped in favor of this explicit field. `plan-reviewer` Rule 1 now audits Delivery Grouping instead of "one PR per service"; Rule 9's base check targets the grouping. Every `gh pr` / "pull request" / `/review-pr` occurrence is byte-unchanged; `agents/ref-direct-modes.md` and `docs/opencode-model-config.md` are excluded from the rename (verified GitHub-sense only).
- De-marketplaced the shipped version-bump default (item 5). The shipped `delivery`/`orchestrator` flow no longer defaults to `skip-version: true`; `delivery` bumps the project version once per PR at assembly unless the consuming repository documents its own repo-local versioning/release deferral convention (a generic escape hatch). The plugin-distribution batching machinery (`/th:release`, `changelog.d/`, `version.d/`, the three-site bump, and the cache-invalidation rationale) is relocated to team-harness's own `CLAUDE.md §6.3` and `docs/cost-and-caching.md`, framed explicitly as an internal distribution rule of this repository. `skills/release/SKILL.md` is documented as team-harness-internal release tooling.
- Disambiguated multi-task vs multi-project dispatch scoping. Single-project multi-TASK dispatch (`agents/ref-pipeline.md § Multi-Task Orchestration`) is explicitly parallel-by-default and ungated by a parallelism confirm; the multi-PROJECT initiative fan-out (`§ Parallel Multi-Project Dispatch`) is explicitly scoped to ≥2 projects and stays confirm-gated. Removes the "never/always/automatic" vocabulary collision that made the running agent default conservative (ask + go sequential) for a single-repo multi-task scope. No gate was deleted.
- Enforced the always-run decomposition analysis (Step 9) with three valid outcomes — one atomic task, N independent tasks (Multi-Task Orchestration), or an oversized-cohesive task surfaced to the operator — and reconciled it with the operator-authority invariant via an explicit decomposition-vs-division distinction (`agents/ref-special-flows.md § Operator-authority invariant`).

### Fixed

- `skills/update-models/SKILL.md`: the resolver was reading the wrong models.dev API shape — it iterated the top level as if keyed by model id, but the live API is keyed by provider with a nested `models` object grouped by the model's `family` field. This made the resolver a silent no-op against the live API. Corrected to the real nested shape, with a regression case proving the old flattened shape no longer resolves anything, and added the never-mix-providers regeneration rule (a provider switch regenerates the whole installed set).
- Reconciled 5 real Bash↔TS behavioral divergences surfaced by the dual-target spike (interim Bash-canonical, tracked for the PR-2 TS cutover): `policy-block` secret-pattern set and malformed-payload contract, `prepublish-guard` bump-floor sub-stage, `worktree-guard` fallback behavior, `checkpoint-guard` nested `tool_input` handling (the one divergence ratified as a Bash-side production fix), and the `hookSpecificOutput` envelope on Claude Code hook entries.
- `cmd/install/uninstall.go`: corrected a stale doc comment that justified the settings-doc backup's `0o600` mode by contrasting it with an old hardcoded `0o644` in `copyFileRaw` — `copyFileRaw` has taken a caller-supplied mode since PR #437 and is not even called by this function (issue #440).
- `prepublish-guard`'s diff parser now evaluates both sides of a git rename (source and destination) against the shipped-asset surface (`agents/|skills/|hooks/`), so a rename FROM a shipped path INTO a non-shipped location no longer bypasses the major bump-floor for a removed public surface.
- Ported the #411 payload-`cwd` worktree-scoping fix to the opencode entry (`prepublish-guard.opencode.ts`): the guard now `cd`s into the tool-call's worktree before any git inspection, matching the Claude Code entry's fail-open behavior on control characters or a non-existent directory.

### Security

- Fail-closed launcher (`hooks/run-ts-hook.sh`) hardened to deny when a deny-floor `.cjs` artifact is corrupt, empty, or crashes without emitting a decision — not only when the artifact or `node` runtime is absent (SEC-PR2-001, Critical, fixed and re-verified; new regression suite, 34/34).
- `gcp-guard`'s catastrophic-verb raw-payload fail-safe made reachable again on malformed/command-absent payloads, closing a coverage gap left by the TS port (SEC-PR2-002, Medium, fixed and re-verified).
- Post-flip hardening folded into the same change: `policy-block` curl secret-scan predicate broadened (`-d`, `-H 'Authorization: Bearer'`, `--json`, `-F`) with the empty-stdin vs. non-empty-unparseable fail-open/fail-closed split restored; `prepublish-guard` now evaluates rename source paths (not just destination) against the shipped-asset floor, and the opencode entry gains the `#411` cwd-scoping fix; `worktree-guard`'s raw-payload scan is gated to the fallback path only, eliminating a spurious advisory trigger; `subagent-trace` breadcrumbs restore the `agent_id` correlation key (SEC-DR-007) dropped during the initial TS port.
- `cmd/install`: the production claude-code installer now routes agent/skill/hook writes through the symlink/reparse-point hardened write path (`hardenedWriteFile`, introduced in PR #437). Previously the production no-subcommand install used a separate, unhardened legacy writer, so the hardening only fired on the `apply`/`plan`/`uninstall` subcommands, not the path most operators actually use. Closes the production-reachability gap (SEC-DR-3 finding 5 / B-L2, issue #438).
- `cmd/install`: `opencode.json` is now rewritten atomically at mode `0o600` during uninstall, matching the existing install-path contract. The previous uninstall rewrite used a bare `os.WriteFile(..., 0o644)`, which does not change the mode of a pre-existing file — a file created or migrated before this fix could remain world/group-readable even though it carries literal MCP bearer and API-key tokens on the Claude Code to opencode migration path (CWE-276, issue #439).
- `gcp-guard`'s raw-payload catastrophic fail-safe (`RAW_CATASTROPHIC_RE`) used an invalid POSIX bracket class (`[^[:space:]"]`) instead of a JS non-whitespace class (`[^\s"]`), so the `organizations <arg> delete` alternative never matched a real payload — the org-delete variant of the fail-safe added by SEC-PR2-002 was unreachable. Fixed to `[^\s"]+` and covered by a new regression case.
- `policy-block`'s curl secret-scan predicate (`curlCarriesAuthHeader`) matched only the `-H` flag; `curl --header 'Authorization: Bearer …'` bypassed the secret scan because curl treats `-H` and `--header` as equivalent. Broadened to match both flag forms.

## [2.121.0] - 2026-06-30

### Added

- `docs/code-comments.md`: consolidated code-comments contract — audience-visibility axis, per-surface KEEP/CUT/EXCEPTION tables (Go installer / Bash+TS hooks / agent-skill Markdown), rationale-routing decision tree, load-bearing exceptions list, and enforcement note. Sibling to `docs/voice-guide.md`.
- `install update --runtime opencode --scope global` subcommand: version-delta check (update-available / already-current / installed-ahead), `ComputePlan` four-bucket diff preview, interactive `[Y/n]` confirm, `ApplyPlan` apply (all SEC-01..08 guards reused), managed-key-only config bump (`refreshManagedConfigKeys` overwrites only `installed_version`/`updated_at`/`format_version`, preserves all operator keys byte-for-byte), and a restart-to-activate honesty block.
- `bin/update-opencode.sh` and `bin/update-opencode.ps1` bootstrap scripts: cheap `VERSION` pre-check (skips 8 MB binary download when already current), SHA256-verified binary download (anchored exact-asset-name match, case-insensitive hash compare, fail-closed — mirrors `install-opencode.{sh,ps1}`), and `binary update --runtime opencode` dispatch. Windows temp filename avoids UAC heuristic trigger words.
- `dist/VERSION` release asset (bare semver, one line) emitted by `release.yml` so `releases/latest/download/VERSION` resolves without a GitHub API call.
- `update-opencode.{sh,ps1}` staged to GitHub Pages by `pages.yml` with a smoke-probe for each (parity with install-script probes).

### Changed

- `agents/implementer.md`: bug-fix allowed comment form changed from `// fix(area-#N): {why}` to `// {why}` (issue-ID token dropped; issue linkage stays in the commit and PR). Forbidden-cruft list added to the comment guidance (no workspace/phase/stage/step/task/issue-ID/session comments) with pointer to `docs/code-comments.md`. Reviewability checklist extended to catch work-narration/session-cruft comments.
- `agents/review-lenses/comment-rot.md`: work-narration/session-cruft trigger patterns added to `## When this lens fires`; new `### Work-narration and session cruft` subsection under `## What to look for`; SUGGESTION-severity row added to the severity table.
- `agents/review-lenses/_index.md`: `comment-rot` trigger column extended with the new work-narration/session-cruft patterns (kept in sync with lens body and reviewer table).
- `agents/reviewer.md`: `comment-rot` trigger column in the lens table extended with the new work-narration/session-cruft patterns (kept in sync with lens body and `_index.md`).
- `CLAUDE.md §6.5`: prohibition bullet added — no work-narration/session-cruft comments in committed files.
- `CLAUDE.md §9`: positive-pattern pointer added — self-documenting code first; WHY not WHAT; rationale to `/docs`.
- Delivery and apply-review docs now name CodeRabbit as an automated reviewer that runs on every PR: a green test rollup with CodeRabbit still reviewing reads as `UNSTABLE`/`ci_state: pending` (the PR is not done until its review completes), and every CodeRabbit inline finding is dispositioned through the apply-review flow — including the Step 6 obligation to reply on every thread and resolve only fully-applied ones.

### Fixed

- `hooks/dev-guard.sh`: gate `gh pr create` (Step 2b) as an outward action requiring explicit operator approval; anchored to the mutating verb only so read-only `gh pr view`/`gh pr list` remain ungated.
- `hooks/dev-guard.sh`: gate `gh issue create|edit|comment` (Step 2e-ter) as outward writes; read-only `gh issue list`/`gh issue view` remain ungated.
- Reconciled four false co-match claims that incorrectly stated `dev-guard.sh` already covered `gh pr create`: `hooks/prepublish-guard.sh`, `hooks/README.md` (×2), `hooks/ts/entry/prepublish-guard.opencode.ts`.
- `hooks/dev-guard.sh` + TS port: added `delete_task` to the ClickUp outward-write gate; read-only ClickUp verbs (e.g. `get_task_details`) remain ungated.
- `hooks/ts/bodies/dev-guard.ts`: ported the `gh pr create` and `gh issue create|edit|comment` gates into the TypeScript evaluator (and its raw-payload fallback scan), closing a parity gap where the opencode path let those writes through ungated while `dev-guard.sh` already gated them.
- `agents/delivery.md`: removed stale conditional framing ("when dev mode is active / `~/.claude/.dev-mode-active` contains `dev_mode: true`") from the outward-action gate description; rewrote to state the gate is unconditional (SEC-DR-2).
- `docs/reasoning-checkpoint.md`: renamed "### Dev mode — Layer-1 hook is the active floor at all three boundaries" to "### Layer 1 — Hook is the active floor at all three boundaries"; removed the conditional `~/.claude/.dev-mode-active` qualification.
- `README.md`: replaced the "## Developer mode" section (which described `/dev-mode` skill and `~/.claude/.dev-mode-active` marker as a live feature) with "## Orchestrator disposition" that accurately reflects the unconditional top-level orchestrator architecture.
- `docs/install.md`: removed `~/.claude/.dev-mode-active` and the `/dev-mode` user-level skill from the list of fixed-path artifacts that `/th:update` re-syncs.
- `hooks/subagent-trace.sh`: the existence breadcrumb (`subagent.stop` write to `00-subagent-trace.jsonl`) is now non-suppressible — the `TH_HOOK_PROFILE` gate was removed from the top of the hook so the breadcrumb runs unconditionally. `TH_HOOK_PROFILE=minimal` previously suppressed the only deterministic proof that a `th:*` subagent boundary occurred; that gap is now closed. Any future richer/optional behavior must be placed after a profile gate sourced after the breadcrumb write.
- `hooks/README.md`: updated `subagent-trace.sh` description and `TH_HOOK_PROFILE` table to document the non-suppressible breadcrumb.
- `docs/observability.md`: replaced the "Gated by `TH_HOOK_PROFILE`" note with an accurate "Non-suppressible breadcrumb" description of the new behavior.
- `agents/orchestrator.md`: expanded the `00-execution-events.jsonl` event enum from 17 to 27 types; added `gate` (human-checkpoint, e.g. DOC-GATE), `research.lane.skipped`, `fanout.start`, `fanout.lane.start`, `fanout.lane.end`, `fanout.converge`, `artifact.missing`, `operation.started`, `operation.success`, `operation.failed`.
- `docs/observability.md`: added "## Additional pipeline event types" section documenting the new `gate`, `research.lane.skipped`, and `artifact.missing` event types with field tables.
- `tests/test_agent_structure.py`: added Suite 129 structural guard (12 checks) asserting that all 9 new event types are present in the orchestrator enum.
- `docs/testing.md`: registered Suite 129 (`event-enum-reconcile`).
- `skills/update/SKILL.md`: `/th:update` step-6 managed-block sync is now edit-safe and atomic. A `<!-- th-managed: <block> sha256=<hex> -->` provenance comment is co-located with each managed block; a five-row decision matrix skips overwriting operator-edited blocks by default (`preserved (operator-edited)`) and adopts only when the harness last wrote the content (or the block carries no prior stamp). The entire sync — both blocks, legacy-marker migration, and retired-block removal — is committed in a single atomic temp-write → `fsync` → rename operation, eliminating the mid-write corruption and partial-sync windows. `/th:update --force-blocks` opts in to adopting canonical content over operator edits. The rolling `.bak` is preserved for recovery. Identical five-row matrix implemented for both Unix/bash+python3 and Windows/PowerShell paths.
- Added the canonical `## Untrusted content & prompt-injection floor` section (mirroring `agents/researcher.md`) to `agents/delivery.md`, `agents/implementer.md`, `agents/tester.md`, `agents/qa.md`, `agents/reviewer-consolidator.md`, `agents/research-consolidator.md`, and `agents/documenter.md`. These agents all ingest external content (GitHub issues, PRs, web pages, or user-supplied documents) and were missing the prompt-level injection defense.
- `agents/code-researcher.md` already contained a custom-tailored equivalent floor (added previously) and was left unchanged.
- `docs/observability.md`: added "Lightweight direct-mode exemptions" section declaring `diagram` and `spike` as named observability exemptions (no `00-state.md`, no events file by design); `translate` noted as non-exempt (now fully instrumented).
- `agents/ref-direct-modes.md`: added observability-exemption notice to Diagram mode header; added events-file init step (Step 1.3) to Translate flow so its workspace produces a trace alongside the existing state file.
- `agents/ref-special-flows.md`: added observability-exemption notice to Spike flow header.
- `skills/pipelines/SKILL.md`: added "Workspace folders without 00-state.md" section — diagram/spike workspaces are reported as `untracked (diagram/spike)` rather than silently omitted.
- `skills/recover/SKILL.md`: Mode 1 now distinguishes "folder exists, no state file" (diagram/spike — no recovery needed) from "folder absent" (unknown feature) before falling through to generic guidance.
- `hooks/policy-block.sh`: broadened secret scan from `git commit` only to also cover `curl --data`, `wget --post-data`, `tee`, `export VAR=`, and `env VAR=` shell commands in both the Python path and the bash degraded path.
- `hooks/policy-block.sh`: added Anthropic API key (`sk-ant-…`) as a high-confidence deny pattern with its own label, ensuring it fires before the generic `sk-…` catch-all.
- `hooks/policy-block.sh`: added SendGrid (`SG.…`), Twilio account SID (`AC…`), and Twilio API key SID (`SK…`) as high-confidence deny patterns.
- `hooks/policy-block.sh`: added JWT (`eyJ…` three-segment base64url), Bearer token keyword form, and Azure SAS (`sv=…`) as medium-confidence ask patterns (Python path; bash degraded command scan covers JWT, Bearer, and Azure SAS).
- `tests/test_policy_block.sh`: added test fixtures for all new patterns (deny: sk-ant/SendGrid/Twilio/broadened-bash; ask: JWT/Bearer/Azure SAS/broadened-bash; allow: benign curl/export/tee).
- `hooks/policy-block.sh`: propagated new HIGH patterns (sk-ant, SendGrid, Twilio AC/SK) and MEDIUM patterns (JWT, Bearer, Azure SAS) to the bash degraded path's Write/Edit content scan, closing the asymmetry with the Python path on hosts without python3 (SEC-A-02).
- `tests/test_policy_block.sh`: added degraded-path Write/Edit test case verifying the new patterns fire when python3 is absent.
- `skills/recover/SKILL.md`: added explicit switch arms for the four blocked statuses the orchestrator writes — `blocked-no-dispatch` (dispatch-handoff/takeover path), `blocked-incomplete` (missing-artifact list + resume instructions), `blocked-manual-push` (manual push path referencing `gh-fallback.md`), `blocked-pr-pending` (PR-pending notice with URL). Previously these statuses fell through to the generic "proceed" branch, giving the operator no actionable guidance.

### Security

- Go installer: `~/.claude.json` is now written at `0o600` (owner-read/write only) via atomic temp-file + `os.Rename`, so bearer tokens and API keys stored in the file are never world-readable and the live file is never observed in a truncated state.
- Go installer: the `~/.claude.json` timestamped backup is also created at `0o600` (was `0o644`).
- Go installer: the `~/.claude.json` backup write now uses `O_NOFOLLOW|O_EXCL` (POSIX) so a pre-placed symlink at the timestamped backup path cannot redirect the previous bearer token to an attacker-controlled location.
- Go installer: `registerMCPServers` aborts with an explicit error when the existing `~/.claude.json` is malformed JSON, preventing silent key-loss from an empty-map fallback.
- Go installer: `claudeCodePlacer.Place` now routes writes through `hardenedWriteFile` (per-component `Lstat` symlink rejection + `O_NOFOLLOW` leaf on POSIX), matching the protection already applied to the OpenCode placer.
- `skills/setup/SKILL.md`: added mandatory atomic write (write-to-temp-then-rename) and explicit `0o600` permission instructions for every `~/.claude.json` merge-write. Previously the skill had no permission or atomicity requirement, leaving bearer tokens and API keys potentially world-readable (`0o644` default) and vulnerable to truncation on crash. `scanForSecrets` is explicitly not applied to the config bytes (the file intentionally contains secrets; `0o600` is the mitigation).
- `skills/setup/SKILL.md`: added `chmod 600` instruction for the `.bak-*` backup file created before each write, matching the security posture of the primary write path and `cmd/install/` commit B1 (same secrets in both the live file and the backup).

## [2.120.0] - 2026-06-22

### Added

- `agents/_shared/gh-fallback.md`: STOP-on-access-failure contract under "Tier A — read a single PR". When the PR head cannot be resolved by `gh`, the curl fallback, or a local `git fetch origin {headRefName}`, the agent STOPs and surfaces `cannot reach PR — authenticate or paste the diff`; it never substitutes the checked-out branch or reviews the primary working tree.

### Changed

- `skills/review-pr/SKILL.md`: Phase 1 step 2 access-failure fallback hardened. The previous "prompt the operator to paste the PR diff manually" sentence is replaced with a hard STOP referencing the gh-fallback STOP-on-access-failure contract. Explicitly forbids checked-out-branch substitution; clarifies the local-diff path operates on `origin/{headRefName}`, never the operator's checkout.
- `agents/orchestrator.md`: Step 6a routing table `review PR` row marked as a **HARD trigger; never inline**. Disambiguation prose extended with explicit prohibition on improvised inline review, working-tree review, and checked-out-branch substitution; cross-references the gh-fallback STOP contract; states binding is prompt-level not a deterministic gate. Standalone-agents note reframed to hard-trigger language while retaining the honest native-selector residual-limit sentence.
- `skills/setup/managed-blocks/orchestrator-dispatch-rule.md`: New bolded paragraph establishes PR-review as a hard trigger for `/th:review-pr` at the earliest prompt surface the top-level agent reads. States the STOP-on-unresolvable-head requirement and notes the binding is prompt-level (strong defense-in-depth), not a deterministic gate.

## [2.119.3] - 2026-06-22

### Fixed

- opencode install is now provider-agnostic: the CC→opencode transform emits no `model:` field on any agent (primary or subagent), so the whole harness follows the operator's runtime `/model` pick on any provider. This removes the baked `anthropic/<id>` that caused `ProviderModelNotFoundError` on providers that do not serve that id. Per-provider cost tiering is a deferred, additive step (see `docs/opencode-model-config.md`).

## [2.119.2] - 2026-06-21

### Fixed

- The CC→opencode frontmatter transform (`cmd/install/transform.go` and `tools/harness-migrate/migrate.mjs`) now resolves bare model aliases (`opus`/`sonnet`/`haiku`) to concrete models.dev model ids (`anthropic/claude-opus-4-6`, `anthropic/claude-sonnet-4-6`, `anthropic/claude-haiku-4-5`) instead of emitting the registry-invalid `anthropic/opus`. opencode rejects the bare-alias form, so a fresh install/migrate previously produced unusable opencode agent configs. Resolution uses a static release-time map (byte-identical across the Go and JS seams, locked by the shared `transform-conformance.json` fixture); already-concrete ids pass through unchanged. Installed configs stay current via the on-demand `/th:update-models` runtime path.

## [2.119.1] - 2026-06-21

### Changed

- Apply summary for the opencode runtime now ends at "Installed successfully." — the Components placed, Settings written, MCP servers, and Update later blocks are removed.
- Token import from Claude Code into opencode is now automatic (literal copy, no interactive confirm prompt); literal copy is the unconditional default when the operator's Claude Code config carries tokens.
- Rewrote README H1 and tagline to lead with Claude Code / multi-agent orchestration keywords for search-snippet discoverability.

## [2.119.0] - 2026-06-21

### Added

- **Flow telemetry emission (v2.118.0):** `agents/orchestrator.md` gains a new `## Flow Telemetry Emission` section defining the 8-event pipeline friction signal catalog (`guard.block`, `gate.fail`, `verify.reject`, `iteration.loop`, `blocked`, `scope.collapse`, `mcp.unavailable`, `abandon`). When `flow_telemetry.enabled: true` in `~/.claude/.team-harness.json` (default: false), the orchestrator emits best-effort, metadata-only payloads to `context-harness-mcp` via `mcp__memory__record_flow_event` at existing friction points. Any emission error logs `flow-telemetry: unavailable` and the pipeline continues unchanged (emission is non-blocking). The event enum is a multi-site invariant byte-identical to `context-harness-mcp/internal/validate/flowevent.go` (coordinated two-repo change required to add or rename values).
- **`flow_telemetry.enabled` config key:** `skills/setup/SKILL.md` adds Step 4f and a `flow-telemetry` intent route so operators can opt in to flow telemetry via `/th:setup flow-telemetry` or the full interactive setup. The key defaults to `false`; absence means OFF. Stored namespaced as `{"flow_telemetry": {"enabled": true}}` in `~/.claude/.team-harness.json` via the existing merge-write-whole-document contract (no other keys destroyed).
- **Two-plane observability documentation:** `docs/observability.md` gains a `## Two observability planes` section that explicitly documents the **local** plane (`00-execution-events.{jsonl|md}`, always active, unchanged) as separate from the **cross-user** flow-event plane (opt-in telemetry channel). The local plane schema and all existing sections are unchanged.
- **AC-2.7 cross-repo schema-identity guard (Suite 127):** `tests/test_flow_event_schema_sync.py` is a new standalone test that fetches `context-harness-mcp/internal/validate/flowevent.go` (raw GitHub URL pinned to the merged PR-1 commit) and asserts byte-identity between the CH event enum and the catalog in `agents/ref-pipeline.md § Flow Telemetry Emission`. On network failure the test emits a clear warning and exits 0 (SKIP) so it never false-reds CI in offline environments. Together with CH's runtime `flow_event_rejected` relay (AC-1.9), schema drift is caught both statically in CI and at runtime in Axiom.

### Fixed

- `apply --runtime opencode` no longer causes opencode to reject placed agent `.md` files at startup. The Go installer transform now maps CC color names to opencode named enums (`green→success`, `red→error`, `yellow/orange→warning`, `cyan/blue/teal→info`, `purple/magenta/pink→accent`) instead of passing them through, and converts the `permission` field from an invalid array form (`{allow: [PascalCase tools]}`) to a valid `PermissionRuleConfig` flow-mapping object (`{lowercase-key: allow}`) with MCP tools silently dropped.
- **context7 now migrates on the interactive (curl|bash) path.** The CC migration's context7 key was threaded only into the non-interactive resolver; on the interactive path the import short-circuit returned `Context7Enabled = false` even when `~/.claude.json` had a context7 entry. Fixed by threading an `initialContext7Enabled` signal into `collectOpencodeSetupInteractivePreFilled`, set from `ccMigration.Context7Key` before the import short-circuit fires.
- **Cleaner apply summary.** The skip-path parentheticals `(set MEMORY_MCP_URL and re-run to register)` and `(export CONTEXT7_API_KEY and re-run to register)` are removed; the bare `skipped` word is kept. The trailing `Update later: re-run the install link…` line is removed. The `Installed successfully.` headline and all other output are unchanged.
- **Clearer dependency check.** `checkOpencodeDependencies` now prints `Checking recommended tools:` and each line shows the full human name, the binary name in parentheses, and a clear `found` / `not found — <hint>` status (e.g. `Python 3 (python3) ......... found`).
- `hooks/prepublish-guard.sh` now scopes its git version-bump checks to the pushed worktree instead of the session/project root, eliminating false-positive hard-denies that blocked legitimate pushes from isolated `git worktree` branches (#411). The guard reads the `cwd` field from the PreToolUse payload (the runtime-trusted directory the Bash tool executes in) and `cd`s into it once, before any git inspection. Invalid `cwd` values (control chars, missing directory) are rejected with a stderr warning and the guard falls back to the session root (fail-open — never a false block). Backward-compatible: payloads without a `cwd` field continue to evaluate the process CWD as before.

## [2.118.1] - 2026-06-21

### Fixed

- **opencode installer now migrates Claude Code memory + context7 MCP config into `opencode.json` on non-interactive apply.** The migration was silently skipped because `resolveClaudePaths()` — the sole initialiser of the `claudeJSON` package var — was only called on the legacy interactive path, after `dispatchSubcommand()` returned. On the `apply` sub-command path `claudeJSON` stayed `""`, causing `readExistingMCPServers()` to call `os.ReadFile("")` and return an empty map. Fixed by calling `resolveClaudePaths()` at the top of `runApplyCommand()`.
- **context7 API key from CC config is now wired into the non-interactive resolver.** Previously `resolveOpencodeSetupFromEnvFlagsWithCCURL` only checked the `CONTEXT7_API_KEY` env var; the CC-migrated context7 key was never passed in. Fixed by changing the resolver to accept the full `opencodeMCPMigration` struct and checking `migration.Context7Key` as the env-var fallback.
- **Migrated tokens are copied literally into `opencode.json` on the non-interactive CC→opencode migration path** so the MCP servers work out of the box without requiring the operator to export env vars. Literal copy is used only when the operator's `~/.claude.json` actually carried tokens (`ccMigration.hasLiteralTokens()`); absent tokens fall back to `{env:VAR}` references. This is a scoped, operator-authorised relaxation of the SEC-OC-R1 env-ref invariant for this migration path only. The file is written `0o600` unconditionally.
- **Apply summary now leads with a prominent `Installed successfully` headline** followed by a de-emphasised detail block (component counts, paths, MCP status). The previous flat summary had no success signal.
- **"Memory MCP not configured" / "context7 not configured" stderr lines no longer fire when the corresponding server was successfully migrated** from the CC config. They still fire when the server is genuinely absent (no URL / no key).

## [2.118.0] - 2026-06-21

### Added
- `docs/cost-and-caching.md` — operator reference for Claude Code prompt-caching behavior and cost controls: automatic caching and the three cache layers, subagent 5-minute vs main-session 1-hour TTL, operator env-vars (`DISABLE_PROMPT_CACHING*`, `ENABLE_PROMPT_CACHING_1H`, `FORCE_PROMPT_CACHING_5M`), verified pricing multipliers and model-specific minimum cacheable prefixes, statusline cache-performance observation, and the TTL-regression caveat (claude-code issue 46829). All facts verified against Claude Code and Anthropic API documentation.
- `th:init` scaffolds a `.gitattributes` (`* text=auto eol=lf`) when a repo has no EOL pin, with an optional prettier `endOfLine: lf` and a renormalize note — preventing whole-file CRLF/LF churn on Windows checkouts (#363).
- Tester browser-mode references for Vue and Svelte (`vitest-browser-vue`, `vitest-browser-svelte`); Gate-A now routes vue/nuxt/svelte to Browser Mode where a maintained render package exists, keeping an explicit (non-silent) e2e fallback for stacks without one (#331).
- New read-only `adversary` agent (opus): an independent adversarial reviewer with a break-the-design mandate. Runs in Stage-2 verify in parallel with `security` on security-sensitive changes, issues `broke-it | could-not-break` (never a GO), and feeds the delivery-blocking worst-of verdict; a `could-not-break` on a changed control path is surfaced as INCOMPLETE, not approval (#373).
- Security/GO verdict-staleness re-gate: a security verdict is bound to the reviewed design surface; a post-verdict change (especially an operator "simplify/remove" edit) marks it stale and re-runs both `security` and `adversary` before delivery (#373).
- Security review dispositions: a zero-downside review on a changed control path is INCOMPLETE and blocks the verdict; loosening a safety control requires surfacing the worst-case cost for acknowledgement. Delivery presence-reconcile: flags/env-vars/provisioning-steps named in the PR body must exist and spell-match the code (#373).
- **A1 — Multi-site invariant enumeration (architect + delivery):** `agents/architect.md` now requires a `### Multi-site invariants` table in `01-plan.md § Review Summary` whenever an invariant lives in more than one file, enumerating every site and fencing sites that must not change. A new `agents/delivery.md` Step 9.4a (pre-STAGE-GATE-3) reads that table and verifies all declared sites match each other, returning `status: failed` with a "partial sync" report on any divergence. The existing Step 9.0 enumerated version-site table and its FENCED-OFF block are preserved unchanged as the worked example.
- **A2 — Anchor-scoped assertion canonical principle + meta-test (Suite 126):** `docs/testing.md` gains a new `### (iii) Structural assertions are anchor-scoped, never whole-file first-occurrence` principle that canonicalizes `_slice_section` as the required assertion shape and bans six fragile patterns. Suite 126 (`anchor-scoped-assertion-meta-test`) enforces this principle with a self-referential guard; all pre-existing fragile `find()+N` content-slice assertions in `tests/test_agent_structure.py` have been refactored to `_slice_section`.
- **B1 — Defect-aware second KG query + `kg_hit_used` recall field (closes #403):** `agents/orchestrator.md` defines a best-effort, non-blocking second `mcp__memory__search_nodes` query at Phase 1 end / Phase 1.5 entry, seeded from the located files and failure mode, appended as a new block to `00-knowledge-context.md`; every leaf-agent Return Protocol status block now declares a `kg_hit_used:` field aggregated into the pipeline trace.
- Repo-local bidirectional `/harness-migrate` contributor command (`to-opencode` / `to-claude-code`) — a deterministic Node transform that projects this repo's agent and command files between Claude Code and opencode frontmatter formats, with write-path containment, injection-form rejection, and batch fail-closed semantics.
- `bin/install-opencode.sh` — curl-pipeable bootstrap script for opencode installs (Unix/macOS). Downloads the latest released Go binary, verifies it against the published `SHA256SUMS` (fail-closed, TOCTOU-safe), and runs `apply --runtime opencode --scope global`. Served at `https://valianx.github.io/team-harness/install-opencode.sh` via GitHub Pages.
- `--memory-url` flag on `apply --runtime opencode` — explicit Memory MCP URL override; resolution order: `--memory-url` flag → `MEMORY_MCP_URL` env → hard non-zero exit with remediation message.
- Non-blocking `MEMORY_MCP_BEARER`-unset warning on successful opencode installs — emitted to stderr; the install still exits 0.
- `--runtime opencode` flag for the Go installer: places the 25 invocable agents under `{opencode_config}/agents/`, the full TS hook-plugin closure under `{opencode_config}/plugins/`, and registers `mcp.memory`/`mcp.context7` in `opencode.json` using `{env:VAR}` indirection — no literal secret is written to disk (SEC-DR-1).
- Go port of the `harness-migrate/migrate.mjs` CC→opencode frontmatter transform (`cmd/install/transform.go`): model provider-prefix, `tools→permission.allow`, effort dropped, `mode: subagent` blanket; injection-form and prototype-pollution rejection (SEC-DR-4); shared cross-language conformance fixture (`testdata/transform-conformance.json`).
- Transform threaded into `ComputePlan` BEFORE `hashBytes` (S-1 idempotency fix): `PlannedFile.SrcHash` is now the hash of transformed bytes, guaranteeing that a second `apply` produces zero writes.
- SEC-05 leaf-exact allowlist for the `mcp` namespace; leaf-exact dotted-key delete in `deleteConfigKeys`; hardened `Place` write path (`cmd/install/hardened_write.go`, SEC-DR-3); runtime-scoped ledger filenames.
- `kind: command` added to the `validKind` enum in `manifest_schema.go` (S-7).
- `go test ./cmd/install` CI job in `.github/workflows/test.yml`.
- Skills are now copied into `.opencode/skills/` during the opencode install; six opencode-incompatible skills excluded; `/th-update` opencode command added; README "Updating (opencode)" section added.
- `/th:release` skill: on-demand release step that aggregates all pending `changelog.d/` fragments and `version.d/` markers, derives the SemVer bump level, bumps all three synchronized version sites once, assembles the CHANGELOG, and pushes a `release/vX.Y.Z` branch (#405).
- Delivery `release-mode`: `release-mode: true` task signal re-enables Step 9 version bump; adds Step 9-R bump-level aggregation from fragments and markers (#405).
- `version.d/` marker convention: feature delivery may write a `version.d/{slug}.bump` marker for fragment-less internal bumps so the release step can include them in the bump-level max (#405).
- `/th:research-code`: hybrid multi-agent codebase-research flow — new read-only `code-researcher` sonnet agent fans out per-file/module lanes (optional web lanes), consolidator surfaces docs-vs-code conflicts, bounded gap-closure with a `code_closeable` gate.
- `/th:setup <intent>` natural-language argument routing: routes directly to one configuration concern using bilingual ES/EN cues; no-argument invocation is unchanged; no-match arguments print the list of routable concerns.
- `/th:test-cross-browser`: new on-demand skill that routes to the orchestrator with `Mode: test` + `cross_browser: true`, triggering the tester's cross-engine matrix (Chromium / Firefox / WebKit + branded channels + optional cloud grid).
- `agents/testing-refs/cross-browser.md`: new axis reference loaded only when `cross_browser: true`; documents the honest browser model, per-engine skip annotations, browser × resolution matrix strategy, 13-family known-failure-modes catalog, and CI guidance.
- `agents/security.md` — folded four standing security-checklist items mined from the 2026-06-21 KG analysis (Tier B): structural compile-time security-invariant catalog, write-path realpath containment gate, archive verify-before-extract + Zip Slip ordering (CWE-409), and fixed-template config/secret injection.
- `agents/architect.md` — folded two reusable design heuristics: tenancy-conditioned observability content-capture dial, and bounding a designed map/reduce fan-out by ROUNDS rather than a cumulative lane budget.
- **External-report scope verification contract (v2.116.2).** GitHub issues, issue comments, PR review comments, and ClickUp tasks are time-stamped reports. The pipeline now verifies the real residual scope against the current tree before planning or implementing, and recommends closing-with-evidence when the residual is empty. Encoded in `docs/discover-phase.md §13`, `agents/orchestrator.md` Phase 0b Step 1.5, `agents/architect.md` Spec Feedback Protocol Channel 3, and `CLAUDE.md §6.6`.

### Changed
- `CLAUDE.md §6.3`: noted that editing an `agents/*.md` cold-invalidates that agent's cached prefix for every operator until re-warmed, reinforcing the batch-edits-per-release rule.
- `docs/document-hygiene.md`: noted that the CLAUDE.md size cap also bounds the per-session cached-token footprint.
- `docs/patch-mode.md`: noted that re-dispatching the same agent within the 5-minute subagent cache TTL reuses its warm cache.
- `docs/pipelines.md`: added Discover front-end, Phases 1.7/2.7/3.75/4.5, corrected STAGE-GATE-2 firing, updated artifact names to current (`01-plan.md`, `00-research.md`), rewrote Test pipeline section, split Plan/Design flows, added Milestone-Build Flow and initiative fan-out sections.
- `docs/how-it-works.md`: added Tier 0 to bug-fix tier table, expanded agent roster to 28, expanded hooks list, added dev-mode note, replaced stale artifact references.
- Finish #342 residual rewording: 5 remaining "orchestrator agent" phrasings in skills/docs now name the orchestrator role/flow. Moved `INTEGRATION.md` to `docs/integration.md`; moved `UPSTREAM_ISSUE_DRAFT.md` to `docs/upstream-issue-draft.md`; merged `docs/contributing.md` into `CONTRIBUTING.md`.
- The prepublish-guard bump-floor is now a hard `deny` on over-bumps (fix-only diff applying MINOR/MAJOR), with a per-PR `bump-override: minor — <reason>` escape hatch read from the commit trailer (#383).
- `apply --runtime opencode` now requires an explicit, scheme-validated Memory URL; `mcp.context7` is now always written to `opencode.json` on opencode apply; `cmd/install/main.go` version constant bumped to `2.112.0`.
- `loadDefaultManifests("opencode")` now calls `validateManifests` on the built component set before returning.
- Orchestrator now passes `skip-version: true` as the DEFAULT for all feature (non-release) deliveries; `release-mode` is the only path that re-enables the version bump (#405).
- `hooks/prepublish-guard.sh` Check 1 reconciled: feature pushes require a `changelog.d/` fragment or `version.d/` marker; release pushes must have all three version sites bumped and matching the branch version; over-bump hard-deny relocated to the release path (#405).
- `CLAUDE.md §6.3` per-PR bump mandate reframed as release-time deferral, consistent with the `changelog.d/` precedent (#405).
- `th:tester` no longer emits unit tests that assert a spec/manifest version string equals the release version (#364); version-parity assertions belong in a delivery/release gate.
- Orchestrator now always renders the architect's confidence score at STAGE-GATE-1 (reframed from additive to required).
- Trimmed opencode interactive setup to two prompts (Memory MCP + context7); removed Agent Output Location, Language, English-Learning, ClickUp, and Obsidian Tasks groups and the final confirm — worst-case stops drop from ~16 to ≤3. Import decision now short-circuits straight to write-config + MCP-registration.
- `docs/patch-mode.md` + `agents/orchestrator.md`: Case D (security-only localized patch) now explicitly requires a coherence gate (`qa validate` on patched AC IDs) after the security re-run.
- `agents/orchestrator.md` Phase Checklist: phases `2.0`, `2.5`, `4.5`, and `STAGE-GATE-2` are now JSONL-only; row `2.7 — Test Authoring` added; Phase 3.75 corrected to IS a top-level checklist row.
- `agents/orchestrator.md` Phase 3.5 + `agents/ref-special-flows.md`: regression-still-passing gate now also checks assertion-content match — authored assertion patterns must still be present in the actual test file.
- `agents/plan-reviewer.md` + `agents/orchestrator.md` Phase 1.6: vacuous-success guard for the security-design-review label is now conditioned on `security_sensitive: true` from the dispatch payload.
- `agents/ref-direct-modes.md`: vacuous-success guard scope clarified — applies to `plan-review` direct mode only; diagram modes are excluded.
- Pipeline now verifies prior-stage recorded outcomes instead of re-executing them, eliminating paid-twice work across five seams (#307): Phase 3 skips test re-run when Phase 2.7 already recorded a green suite; reviewer bounds inlined PR diff with a line cap; `update-body` and `reply` review submodes receive only changed-files list; security pipeline-mode report uses a compact findings-only format; blanket "read ALL workspace files" replaced by per-agent input manifests; lazy-load directive for `ref-special-flows.md` and `ref-direct-modes.md`; delivery Golden-Command DoD now classifies commands (paid/interactive excluded from routine gate).

### Fixed
- `TestEmbeddedAssets_AgentCount` updated to 25 and its `WalkDir` now skips ALL `agents/` subdirectories; `TestEmbeddedAssets_AllExpectedAgents` roster updated to include 7 missing agents.
- `loadDefaultManifests("opencode")` now calls `validateManifests` before returning — a malformed component now fails the install loudly at install time.
- `cmd/install/datahome_unix.go`: cast `st.Mode` to `uint32` at the `isDirectory` call sites — `syscall.Stat_t.Mode` is `uint16` on darwin, causing the darwin cross-compile to fail. The CI `go-test` job now also cross-compiles all five release targets.
- `acceptance-checker`: clarified that `fail` verdict routes back to implementer/architect while `concerns` is advisory.
- `docs/observability.md`: `kg_write` invariant now excludes content-gate skips from the `succeeded` count.
- `skills/review-pr/SKILL.md`: workspace-detection block now uses current pipeline filenames (`01-plan.md`, `02-implementation.md`).
- `agents/architect.md`: Full `01-plan.md` template now carries the `Base` column and `**Base:**` per-PR field.
- `agents/delivery.md`: acceptance-matrix save path moved from git-ignored `workspaces/{feature-name}/` to committed `docs/specs/{feature-name}/`.
- `skills/update/SKILL.md`: bash managed-block sync now uses in-position Python 3 replacement — previous `sed -i.tmp` approach left `.tmp` litter.
- Normalized `hooks/*.sh` committed file modes to remove spurious mode-only `modified` diffs under `core.fileMode=true` (#397); 15 hooks pinned to `100644`; `hooks/notify-stage.sh` kept `100755` (Suite 22 asserts executable bit).
- opencode installer (`apply --runtime opencode`) no longer requires `MEMORY_MCP_URL` or `CONTEXT7_API_KEY` — both are optional; assets install regardless, MCP servers registered only when credentials are supplied.
- Welcome banner now shown at the start of `apply --runtime opencode`.
- `install-opencode.sh` no longer prompts for or requires `MEMORY_MCP_URL`; bare `curl -fsSL … | bash` works with no environment variables set and no TTY required.
- Memory MCP URL paste under `curl | bash`: the huh form now wires `/dev/tty` explicitly as the bubbletea input source (`tea.WithInput`) so bracketed-paste is attached to the real controlling terminal, not a pipe-backed stdin.

### Security
- **gh-fallback Tier B write blocks: CWE-78 JSON injection hardening (#306).** The five `curl`-write fallback paths in `agents/_shared/gh-fallback.md` (create PR, edit PR, create issue, edit issue, comment on issue) previously interpolated untrusted GitHub-sourced values directly into a shell-quoted `--data` literal, allowing command injection and malformed JSON when the value contains `"`, `\`, newline, or `$(...)`. All five blocks now serialize untrusted field values to a temp file via `python3 json.dumps` (values passed as argv — never inside a shell string) and pass the file to curl with `--data @file`.

## [2.117.0] - 2026-06-20

### Added
- opencode installer migrates the Memory MCP URL from `~/.claude.json` automatically (non-secret; pre-fills the setup prompt); precedence: `--memory-url` flag > `MEMORY_MCP_URL` env > CC-migrated URL.
- Interactive token-import confirm: when literal Memory bearer and/or context7 API key are detected in the Claude Code config, a single combined confirm offers to store them literally in `opencode.json` (works immediately, file hardened to `0o600`) or keep `{env:VAR}` references (found values printed to `/dev/tty` only — never stdout — so `install > log.txt` cannot capture them). Non-interactive/headless installs always use `{env:VAR}` refs; no secret is auto-stored without an explicit per-run operator choice.
- `cmd/install/opencode_mcp_migrate.go`: `readClaudeCodeMCPMigration()` reads only `mcpServers.memory` and `mcpServers.context7` (no server-map enumeration); reuses the existing `readExistingMCPServers`/`urlFromEntry`/`bearerFromEntry`/`mapGetString` helpers.

### Changed
- opencode setup-form titles rewritten to plain language (voice §7.2): "Where agents save their work", "Choose where agents save their plans, implementations, and reports now?", "Agent Output Location", "Save location", "Output Location Details", "Folder inside the vault (optional)". Internal config keys (`logs-mode`/`logs-path`/`logs-subfolder`) and the `work-logs` default value are unchanged.

### Security
- `opencode.json` is now written `0o600` unconditionally on both the literal and `{env:VAR}` paths (previously `0o644`); aligns the live file with the pre-existing backup write mode. Literal token path is reachable only via the interactive operator confirm — unreachable from non-interactive/headless/`--non-interactive` flows. Token values never reach `.team-harness.json`, apply summary, or any redirectable stream (AC-12, AC-13).

## [2.116.0] - 2026-06-20

### Added
- `bin/install-opencode.ps1`: native Windows bootstrap for the opencode install path — downloads `install-windows-amd64.exe` / `arm64.exe`, verifies SHA256 fail-closed (exact-field asset match, case-insensitive compare, `-UseBasicParsing -TimeoutSec` on both downloads), strips Mark-of-the-Web, and runs the binary directly so the TUI inherits the real console stdin. One-liner: `iwr https://valianx.github.io/team-harness/install-opencode.ps1 | iex`.
- `cmd/install/banner_windows.go`: `enableVirtualTerminalProcessing()` via `golang.org/x/sys/windows` to enable ANSI VT processing on Windows before the banner prints (SEC-005: non-restore is deliberate; process is short-lived; syscall failure falls to ASCII fallback).
- `cmd/install/banner_unix.go`: no-op stub for non-Windows builds (existing banner behavior preserved byte-for-byte on Linux/macOS).

### Changed
- **opencode P3 config migration (Fix 1):** The import confirm was a latent no-op in #385 — "Start fresh" still pre-filled because `data.importExisting` was never read. The confirm is now a STANDALONE PRE-FORM decision that runs before the main form is built, so "Start fresh" yields true fresh defaults (AC-3 oracle). The 4-string adapter is replaced by `importCandidate` carrying all 7 allowlisted keys; the 3 non-form keys (`english_learning`, `clickup.workspace_id`, `obsidian_tasks.enabled`) now migrate on accept via `configure*` flags, with `buildOpencodeSetupValues` unchanged (AC-15).
- **opencode P3 CC-config fallback:** When the opencode-owned `.team-harness.json` is absent (first install), the installer detects `~/.claude/.team-harness.json` (the operator's existing Claude Code config) and offers to import it. Declining yields fresh defaults. CC config import validates `logs-path` and `clickup.workspace_id` for control characters, and `language` for valid ISO 639-1, at the pre-fill point (SEC-004 parity with `CONTROL_CHAR_RE` from `session-start.ts`).
- **Windows banner (Fix 3):** `ansiSupported()` now recognizes `WT_SESSION`/`TERM_PROGRAM`/`TERM`/`COLORTERM` on Windows and falls back to a `SetConsoleMode` VT-enable attempt. Windows Terminal now renders the same high-quality orange block-glyph banner as Linux/macOS; the `#` ASCII fallback is retained for truly legacy consoles.
- `pages.yml`: publishes `install-opencode.ps1` alongside the existing scripts and adds a release-time smoke probe for the published URL.
- `go.mod`: `golang.org/x/sys` promoted from indirect to direct dependency (already vendored at v0.42.0; no version change).

## [2.115.0] - 2026-06-20

### Added
- opencode now applies the configured `language`, `english_learning`, and orchestrator-disposition at session start via a `session.created` event hook that calls `client.session.prompt(noReply:true)` — the opencode-native equivalent of Claude Code's SessionStart `additionalContext`; closes #386.
- Extracted `composeSessionDirectives(config)` from `hooks/ts/bodies/session-start.ts` as a shared pure function — both the CC and opencode paths use the same directive text (single source of truth; no divergence possible).
- Promoted `resolveOpencodeConfigRoot()` + `readOpencodeConfig()` to a shared shim (`hooks/ts/shim/opencode-config.ts`); removed private copies from `checkpoint-guard.opencode.ts` and `prepublish-guard.opencode.ts`.
- Added behavioral Suite 20 (`tests/test_opencode_session_enforcement.sh`) with 19 assertions covering S-1 wired injection, S-2 directive snapshot, S-3 negative trigger, AC-3 fail-silent, AC-4 injection-resistance (SEC-DR-A/B), and end-to-end plugin-main wiring.

## [2.114.0] - 2026-06-20

### Added
- Interactive opencode setup flow (`apply --runtime opencode`): when a terminal is present and `--non-interactive` is not set, the installer presents the full `.team-harness.json` settings surface as a sequence of skippable, explanatory prompts — work-logs mode, language, english-learning, Memory MCP, context7, ClickUp, Obsidian tasks — mirroring the `/th:setup` UX.
- `--non-interactive` / `--yes` flag for `apply --runtime opencode`: forces the env/flags resolution path even when a controlling terminal is present, closing the "tty present, no human" hang class (SEC-DR-7).
- Allowlisted read-merge-write `.team-harness.json` writer for the opencode config root: preserves unknown operator keys byte-for-byte; always overwrites installer-managed keys from the installer (SEC-OC-R4 mass-assignment defense); routed through the hardened `opencodePlacer` write path (SEC-OC-R2).
- `detectExistingConfig` for P3: when a `.team-harness.json` already exists at the opencode config path, the interactive flow asks before importing its values — never silently consumes or overwrites.
- Explanatory post-apply summary for the opencode runtime: lists components placed with paths and counts, settings written to `.team-harness.json`, and MCP registration status (names only, no URL or secret values — SEC-OC-R5).
- `agents/delivery.md` — PR bodies now include a mandatory `## Objective / Why` section (goal + governing principle as the review lens, first element after the issue reference) and a conditional `## Intentional removals (not regressions)` table (`Removed | Why | Where it lives now`) when the diff removes or relocates content. A conditional `## Behavior-neutral reformat` one-line note is included when a pure reformat is folded into the diff. The `## How to review` section gains a deletion-dominated calibration line directing reviewers to verify destinations rather than deletions.
- `agents/reviewer.md` — new `### Reconciliation of removals against the stated objective` sub-step in Goal Assessment: when the PR body declares an intentional relocation in the `## Intentional removals (not regressions)` table and the reviewer independently confirms the destination exists, the removal is surfaced as "confirma que coincide con el objetivo declarado" (under `### Remociones intencionales`) rather than flagged as a regression or a loosening-impact CRITICAL (#380, #379).

### Changed
- `checkpoint-guard.opencode.ts` and `prepublish-guard.opencode.ts` now resolve `.team-harness.json` from the opencode-owned config root (`$XDG_CONFIG_HOME/opencode`, `%APPDATA%\opencode`, or `~/.config/opencode`) instead of `os.homedir()/.claude`, making the opencode install autonomous from Claude Code (P2). The config-root resolver validates any `OPENCODE_CONFIG_DIR` override against traversal and injection (SEC-OC-R3). The `.cc.ts` entries are unchanged and continue reading `~/.claude/.team-harness.json`.

### Fixed
- `th:review-pr` no longer flags a PR-stated, relocated removal as a regression when the delivery PR body's `## Intentional removals (not regressions)` table accounts for it and the destination is independently confirmed (#379).
- Reviewer no longer duplicates findings across `### Sugerencias`, `### Detalles Menores`, and `### Resumen`, and no longer re-narrates the PR's own build/test/SemVer/version-bump verification as findings (#379).

## [2.110.0] - 2026-06-19

### Added
- TypeScript hook layer (`hooks/ts/`): 10 canonical hook bodies ported to TS on a shared `normalized-v1` format-shim — `dev-guard`, `policy-block`, `checkpoint-guard`, `prepublish-guard`, `gcp-guard`, `worktree-guard`, `session-start`, `language-user-prompt`, `subagent-trace`, `precompact-snapshot`, `notify-stage` (opencode Phase 4, Decision A).
- `normalized-v1` format-shim (`hooks/ts/shim/`): SEC-07-enforced inbound validation (max-size + pre-parse depth scan + named-key-read-only, no spread/merge, `__proto__` hard-reject) + per-runtime outbound translation (CC: `permissionDecision` JSON + `exit 0`; opencode: `return` / `throw`, with `ask`→`throw` fail-closed mapping for outward/gcp gates).
- Non-mutation invariant (SEC-DR-F, CWE-471): shim deep-freezes the inbound `normalized-v1` view; the outbound opencode shim only `return`s/`throw`s — no write path back to opencode's mutable `output.args` exists by construction.
- Python entropy fold ported inline to TypeScript (`policy-block.ts`): Shannon entropy + `MEDIUM_CONFIDENCE_PATTERN` + 10 `HIGH_CONFIDENCE_SECRETS` classes verbatim-ported; zero npm runtime dependency.
- Per-`(body, runtime)` adapter descriptors (`hooks/adapters/*.{claude-code,opencode}.yaml`): `normalized-v1` I/O contract, event-name mapping, `capabilities.requires/degradeIfMissing`; opencode descriptor is the single place opencode event names appear (roadmap Item 1).
- Bun plugin factory (`hooks/ts/opencode-plugin.ts`): single factory registering all opencode hook bodies on their mapped `tool.execute.before`/event callbacks via the adapter descriptors.
- CC Node entry wrappers (`hooks/ts/entry/*.cc.ts`): stdin → shim.inbound → body → shim.outboundCC; catch-all converts any uncaught exception to the gate's fail-closed default (deny for enforcement gates, nodecision for advisory).
- `tests/test_ts_hook_parity.sh` + `tests/test_ts_hook_parity_ext.sh`: gate-parity harness feeding identical stdin fixtures to both the Bash oracle and the TS gate; asserts byte-identical full decision objects (`permissionDecision` + `permissionDecisionReason`) on Node and Bun (AC-1–AC-17 including: SEC-07 size/depth/pollution, fail-closed inversion guard, dual-runtime parity, entropy hard-boundary fixtures, reason-no-leak, ClickUp no-command boundary, non-mutation proof, cold-start latency). Suite 15 in run-all.sh.
- Install engine (opencode Item 2): two-layer JSON manifest schema (`ModuleManifest` + `ComponentManifest`) with `DisallowUnknownFields` strict parsing and cross-referential validation (`cmd/install/manifest_schema.go`)
- Append-only JSONL ownership ledger with single write choke-point (`appendLedger`), explicit `Seek(0, io.SeekEnd)` before each write (SEC-DR-P3-1), and SEC-04 secret-scan + SEC-05 structural gate on every ledger write (`cmd/install/ledger.go`)
- `plan`/`apply`/`uninstall` subcommands dispatched before the legacy interactive install (`cmd/install/dispatch.go`, `plan.go`, `apply.go`, `uninstall.go`)
- `Placer` interface seam + `claudeCodePlacer` proving target; opencode adapter is an explicit deferred seam (`cmd/install/placer.go`); SEC-06 fail-closed uninstall with per-line independent JSONL parse; `UninstallReport` for blast-radius traceability.
- Data-home resolver (`ResolveDataHome`, `OpenStateFile`) in `cmd/install/` — opencode Item 3: 5-branch resolution order, SEC-01/02/03/08 guards, Windows DACL with process-token SID, language-neutral conformance fixture.
- `docs/opencode-distribution-roadmap.md`: cross-harness security contracts, compatibility matrix, and per-asset-type authoring mandate for the opencode distribution effort (Phase 1).
- `docs/opencode-migration-guide.md`: step-by-step migration guide for operators moving from the CC-only harness to the dual-runtime setup.
- `hooks/prepublish-guard.sh`: deterministic pre-publish gate (fail-open-on-fault) — Check 1 gates `git push` on plugin version bump when assets changed; Check 2 gates `gh pr create` on a declared `prepublish_check` command; `MSYS_NO_PATHCONV=1` on `git show` for Windows compatibility. Suite 118.
- `hooks/subagent-trace.sh` — fail-open SubagentStop hook appending `subagent.stop` JSON to `workspaces/00-subagent-trace.jsonl`.
- `hooks/precompact-snapshot.sh` — fail-open PreCompact hook copying `00-state.md` to a rolling snapshot for `/th:recover` survivability.
- `hooks/_hook-profile.sh` + `TH_HOOK_PROFILE` knob (`minimal`/`standard`/`strict`): gates six observability/notification hooks; five enforcement floors never source it (non-waivable security floor). Suite 117.
- `/th:apply-review <PR>` direct mode: explicit, on-demand author-side apply-review entry point.
- `apply-review-disposition.md § Mandatory adherence` + Step 6 thread-reply/resolve contract (APPLIED→reply+resolve; DEFERRED/REJECTED→reply, leave open); `DEFERRED` decision state added. `gh-fallback.md` Tier B sections for thread listing, reply, resolve. Suite 115.
- `agents/review-lenses/loosening-impact.md`: reviewer lens for deleted/loosened guards; `agents/_shared/apply-review-disposition.md` author-side disposition; `agents/_shared/finding-connection.md` cross-check.
- `agents/testing-refs/browser-mode.md`: on-demand reference for Vitest Browser Mode (when to use, setup, viewport control, visual regression, ARIA live-region assertion).
- `agents/tester.md`: Phase-0 browser-test routing rule; Gate-B responsive-intent detection; `## Test-Type Decisions` template section; `warranted_types:` status field.
- `orchestrator.md`: `frontend_scope` propagation into Phase 2.7 + Phase 3; A1-F3 browser-readiness check; A1-F4 jsdom-only soft gate. Suite 93.
- Opt-in english-learning correction mode: `english_learning` boolean in `.team-harness.json`; SessionStart hook injects correction directive; off by default. `/th:learn-english` toggle skill (`on`/`off`/`status`).
- `/th:todo` standalone skill: create and manage Obsidian tasks (obsidian-tasks emoji format) via five sub-commands (`setup`, `create`, `list`, `done`, `edit`), canonical-order serialization, `🆔` id-powered idempotent done/edit.
- Collaborative PR review: Phase 1 fetches all-author reviews; reviewer Phase 0 adds Interact-don't-restate rule; Phase 1.5 net-new gate (`net_new: N`); Phase 4.9 concurrent-review re-fetch.
- Reviewer version + changelog check: flags a user-facing PR that did not bump the project version or update the changelog; fail-open on repos without conventions; automated-version repos exempt.
- `/th:learn` optional Predict/Run front-step for codebase scope (PRIMM); operational-artifact scope (runbooks, IaC, CI/CD). Suite 89 +2 checks.
- Show-the-Code by default for `/th:learn` codebase scope: real verbatim snippets with `file:line` citations in the first reply; code-grounded data-flow diagram. Suite 89 +3 checks.
- **M1 — Prompt-injection defense floor:** canonical `## Untrusted content & prompt-injection floor` block prepended into 8 agents.
- Standard GitHub community-health files: `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, `.github/PULL_REQUEST_TEMPLATE.md`, `.github/ISSUE_TEMPLATE/`.
- `skills/review-pr`: collapsed same-author prior-review interactive menu into uniform automatic dismiss+fresh re-review.
- Suite 105 (opencode Phase 1 docs), Suite 114 (batch consolidation default), Suite 115 (apply-review threads), Suite 117 (uncovered event hooks), Suite 118 (prepublish-guard), Suite 119 (changelog-version-rules — registry Suite 14 in run-all.sh).

### Changed
- Worktree start-gate re-keyed off `origin/main` position: branch-in-place permitted only when clean AND at/behind `origin/main`; worktree required when uncommitted changes OR ahead of `origin/main` (issue #352).
- Batch consolidation named as explicit default (issue #354): same-repo batch ships as ONE consolidated PR by default; operator opt-out via typed phrase; plan-reviewer Rule 1 complementary clause added.
- **SEC-DR-2 re-founding (v2.89.0):** orchestrator disposition is the CC native architecture — no filesystem marker required; `dev-guard.sh` unconditional gate; `/dev-mode` skill and managed blocks retired; `session-start.sh` `load_orchestrator` replaces marker-gated `load_dev_mode`.
- English-learning correction mode coupled to `language: en`: enabling the mode also sets response language to English; SessionStart hook gates directive on configured language being English or absent.
- English-learning mode no longer flags capitalization errors; correction format shows metalinguistic labels first, corrected version last.
- `skills/review-pr` prior-review menu collapsed into uniform automatic dismiss+fresh re-review (no new commits → one-line note + stop; new commits → dismiss + fresh review).
- CLAUDE.md §6.3: cross-harness authoring mandate pointer (`docs/opencode-distribution-roadmap.md § Cross-Harness Authoring Mandate`) as a post-work deliverable rule.
- `docs/conventions.md` (new): extended reference for architectural conventions offloaded from CLAUDE.md §5.
- **M2 — Anti-cope clause** in `agents/qa.md`, `agents/qa-plan.md`, `agents/reviewer.md`: forbids effort-credit, points-for-potential, partial passes.
- **M4 — Window-scaled compaction threshold:** orchestrator mid-pipeline compaction trigger now uses absolute thresholds keyed to the model's context window (`[1m]` marker).
- `agents/testing-refs/e2e.md`: refreshed to Playwright 1.60 (user-facing locators first, `setViewportSize`, `v1.60.0-noble` CI image, `storageState` auth pattern).
- `agents/testing-refs/visual.md`: Option C (Vitest Browser Mode screenshots) added; corrected Playwright default snapshot location.

### Fixed
- `hooks/policy-block.sh`: bash-native degraded floor added (DENIED_BASH + SENSITIVE_PATHS + HIGH_CONFIDENCE_SECRETS) when python3 is absent; script previously exited 127 with no decision (F-002).
- `hooks/policy-block.sh`: normalize Windows backslash paths before SENSITIVE_PATHS matching (F-015).
- `hooks/dev-guard.sh`: bracket-form escape-aware regex for compound command extraction so `git push` in compound commands is correctly gated (F-016).
- `hooks/dev-guard.sh` + wiring files: second PreToolUse entry for ClickUp MCP outward writes (F-008); fixed server-segment under-match (`[^_][^_]*` → `.+`) for multi-word server names.
- `hooks/checkpoint-guard.sh`: resolve obsidian vault root from `.team-harness.json` so gate fires in obsidian logs-mode (F-010); portable `ls -t` mtime selection (F-018); vault search scoped to repo's own work-logs subtree to prevent O(n) subprocess explosion on large vaults.
- `skills/recover/SKILL.md` + `agents/orchestrator.md`: STAGE-GATE cleared predicate tightened to a decision-allowlist (F-009).
- `hooks/sketch-guard.sh` invocation sites: replaced repo-relative path with 3-tier resolution chain; visible skip message instead of silent `2>/dev/null` no-op (F-038). Fixes #304.
- delivery agent now writes a `changelog.d/` fragment only for operator-facing changes; internal-only PRs write no fragment.
- delivery agent SemVer rules default to PATCH; MINOR reserved for genuinely new public/observable surface.

### Security
- `hooks/dev-guard.sh` — branch 2e-bis gates `gh api graphql` PR-write mutations (`resolveReviewThread`, `addPullRequestReviewThreadReply`, `addPullRequestReview`, `submitPullRequestReview`, `mergePullRequest`) with `ask`; read-only `reviewThreads` queries ungated. Closes SEC-001 (HIGH).
- `hooks/policy-block.sh` — M3a: `Read` tool calls targeting secret/credential paths return `ask`; M3b: `Write`/`Edit` calls weakening linter/formatter configs return `ask`; M3c: position-aware argv tokenizer replacing naive `--no-verify` regex with quote-aware tokenizer that skips `-m`/`-F` values, detects bundled `-n` clusters scoped to `git commit`, and covers `-c core.hooksPath=`.
- `hooks/ts/` TS hook layer: `normalized-v1` shim enforces SEC-07 (pre-parse size+depth bound, named-key-read-only, `__proto__` hard-reject, no spread/merge); `ask`→`throw` fail-closed mapping on opencode for outward/gcp gates; SEC-DR-F non-mutation invariant (no write path back to opencode `output.args`).

## [2.109.0] - 2026-06-19

### Added

- **prepublish-guard bump-floor advisory** — `hooks/prepublish-guard.sh` now derives a version-bump floor from `git diff --name-status origin/main...HEAD` (a new `agents/`/`skills/`/`hooks/` file → MINOR, a deleted/renamed one → MAJOR-candidate, edits → PATCH) and emits a non-blocking stderr advisory when the applied bump is below the floor, or when a docs/tests/CI-only change carries a MINOR-or-higher bump (over-bump). Advisory only — it never blocks the push; the existing shipped-asset-no-bump hard block is unchanged. Complements the operator-facing changelog gate and PATCH-default SemVer rules in the `delivery` agent.

## [2.108.1] - 2026-06-19

### Fixed

- delivery agent now writes a `changelog.d/` fragment only for operator-facing changes (new feature, bug fix, performance, security fix, deprecation, removal, production dependency bump); internal-only PRs (refactor, test, ci, build, chore, repo-docs, internal logging, dev/build dependency bumps) write no fragment and log `changelog fragment: skipped (internal-only)`.
- delivery agent SemVer rules now default to PATCH and reserve MINOR for genuinely new public/observable surface (new command / agent / skill / hook / exported function / endpoint / optional config key per project type); logging, wording, and behavior-correction changes to existing surfaces no longer inflate to MINOR.
- `init.md` §6.3 generated changelog bullet now carries the same operator-facing-vs-internal gate so newly initialized repos inherit the corrected convention from the start.

## [2.94.0] - 2026-06-15

### Added
- Parallel Batch Implementation contract (`agents/orchestrator.md` + `docs/parallel-batch-implementation.md`): when an autonomous batch fans out planning across N items, it can also fan out implementation — one `git worktree` per item — and consolidate into one PR by merging each item branch sequentially into an integration branch, validating after each merge (the discipline of merging PRs one at a time, applied to commits). Includes a Consolidator role with four directives: a single consolidator owns the integration branch and every merge; merges happen one item at a time in reserved order, validating after each; all separately-authored suites must pass together in one final `run-all.sh`; and a new suite must not embed literals that trip a whole-file guard. Suite 106 (`parallel-batch-implementation`). Implements #337.
- Dual-review convergence wired into the development pipeline's Phase 4.5 internal review (`agents/orchestrator.md`): the A/B context-isolated convergence loop (both-must-agree comparator, 3-round cap, STOP-and-escalate, never auto-resolve) now also guards the pipeline's pre-STAGE-GATE-3 internal review, reusing the canonical contract from `skills/review-pr/SKILL.md` Phase 3.1 — auto-on for Tier-4/security-sensitive work, operator opt-in otherwise, off by default. Suite 107 (`convergence-stage3`). Implements #339.

## [2.93.0] - 2026-06-15

### Added
- `/th:save-session` + `/th:resume-session` skills: a confirmation-gated session handoff. `save-session` writes one `00-session-handoff.md` recording What Worked / What NOT to Retry / Next Step; `resume-session` is REPORT-only — it reads the handoff, touches no files, and never dispatches. Both are standalone (do not route through the orchestrator). Suite 101 (`session-handoff`).
- KG overlap-gate (Save / Absorb / Drop verdict) on the `process-insight` capture path: before persisting an insight, existing knowledge is searched for overlap; Absorb fires only on a "same subject + same mechanism" match (additive observation, never a cross-merge), Drop skips on full coverage, Save persists the rest. Plus an operator-confirmed 30-day TTL freshness sweep for UNCONFIRMED entries in `/th:kg` (soft-delete via `mark_superseded`, reversible — never auto-deletes). Best-effort; technical-only. Suite 102 (`kg-overlap-gate-ttl`).
- `/th:harness-audit` skill + `tests/harness_scorecard.py`: a deterministic, stdlib-only, non-LLM scorecard computing a 0–100 health score across 12 mechanically-checkable categories with a same-commit-same-score guarantee and a committed advisory baseline (`tests/harness_scorecard_baseline.json`) for drift tracking. REPORT-only. Wired into `tests/run-all.sh` as Suite 13 (informational, exit-0-unless-crash); the determinism + category contract is hard-gated by Suite 103 (`harness-scorecard`).
- `/th:lint` quality + dedup lens (the skill was structural-only before): Check 9 (skill overlap / search-before-create — lexical name+description+keyword heuristic with an expected-overlap allowlist for the diagram/obsidian families) and Check 10 (per-skill quality quick-scan, optional `--changed`). Both advisory and never produce a FAIL rung, so a threshold miscalibration cannot block CI. A search-before-create note is added to `agent-builder.md`. Suite 104 (`skill-audit-lens`).
- `docs/opencode-distribution-roadmap.md`: a forward-looking distribution-layer spec (design-only; the Go installer stays frozen) covering an adapter registry + format-shim, a two-layer install manifest with managed-ownership state, and a single data-home resolver (`TEAM_HARNESS_DATA_HOME` + `TH_DATA_HOME` alias) with a per-item specifiable-now-vs-defer assessment. Suite 105 (`opencode-distribution-roadmap`).

## [2.92.0] - 2026-06-15

### Added
- `/th:eval --spec`: treat an eval scenario as a pre-declared quality contract with a pass-bar declaration; the skill parses the pass-bar section and sets the pass/fail threshold before running.
- `/th:eval --k N`: run a scenario N times and report aggregate pass-rate `P/k` and pass@k verdict; default `--k 1` preserves today's single-run cost. Cost-gated (operator-invoked only).
- `/th:eval --baseline <sha>`: compare results against a committed baseline at `eval-scenarios/.baselines/{agent}.json` and report only NEW failures vs that SHA.
- `eval-scenarios/` directory with `README.md` (spec format + baseline schema docs), `_templates/spec.md`, a worked example spec, and an example baseline file. Suite 95 (`eval-as-spec`) asserts arg contracts, report shape, spec template sections, baseline schema, and cost-boundary guarantee.
- On-demand review lenses for `agents/reviewer.md`: silent-failure, type-design, and comment-rot lenses loaded by a Reference Router on trigger-keyword match only (never bulk-loaded). `agents/review-lenses/` directory with `_index.md` manifest and three lens files. Suite 96 (`review-lenses`) asserts manifest drift, no-frontmatter invariant, and router tokens.
- Confidence Score (1–10, single-pass semantics) and Patterns to Mirror sub-sections in the architect's `## Review Summary`; surfaced verbatim at STAGE-GATE-1 via the existing verbatim-copy channel. `confidence: N` field in the architect status block. Plan-reviewer Rule 12 (fail-OPEN) flags a missing or unjustified score as `concerns`. Suite 97 (`confidence-scored-plan`) asserts the contract.
- Opt-in dual-review convergence protocol: two context-isolated review passes (A and B) must both APPROVE for a PR to be considered converged-clean; divergence triggers a fresh round up to a hard cap of 3, then STOP-and-escalate to the operator. Auto-on for security-sensitive / Tier-4 PRs; off by default. Suite 98 (`dual-review-convergence`) asserts isolation, escalation, and no-auto-resolve invariants.
- `/th:hookify` skill: REPORT-only friction-to-hook proposal tool that analyzes operator-supplied friction signals and proposes candidate deterministic hook rules (never writes to `hooks/` or `~/.claude/`). Suite 99 (`hookify`) asserts the REPORT-only boundary and standalone routing.
- `00-decision-ledger.jsonl` (dual-format: `.md` in obsidian mode) per workspace: append-only ledger of gate verdicts, operator approvals, finding dispositions, and dry-run enforcement records — orchestrator-exclusive writer, best-effort (never blocks control flow). Codifies the "confidence is not approval; dry-run-first for deploys/migrations" gate principle in `agents/orchestrator.md` pointing at the existing deterministic hook floors. Suite 100 (`decision-ledger`) asserts the schema, secret prohibition, concern-separation invariant, and no-new-enforcement guarantee.

## [2.91.0] - 2026-06-14

### Added
- `/th:audit-security` skill: security self-scan for this repo's shipped assets (`agents/`, `skills/`, `hooks/`, `.claude-plugin/`). REPORT-only — no auto-fix.
- `tests/test_security_scan.py` (Suite 12): five-check scanner wired into `tests/run-all.sh` and CI; checks read-only-tier Bash escalation, web-facing agent §6.6 preamble, hook injection anti-patterns (eval/$(), curl|bash, rm -rf $VAR), hook-manifest canonical command form (WARN), and concrete secrets in shipped assets. Each check carries a positive (red-on-regression) fixture (AC-9).

### Security
- Check 1 pins the structural suite's `READ_ONLY_AGENTS` Bash-exclusion rule as a dedicated security gate with a consolidated CI exit, closing the gap between the structural suite's assertion and a security-framed report.
- Check 2 enforces that every agent whose frontmatter grants `WebFetch` or `WebSearch` carries the `## Untrusted content & prompt-injection floor` (§6.6) preamble; web-facing agents are derived strictly from frontmatter `tools:`, never from a body grep.
- Check 5 reuses `hooks/policy-block.sh`'s high-confidence secret class patterns; the detector-file allowlist (`policy-block.sh`, `test_policy_block.sh`, `test_security_scan.py`) prevents self-collision on the clean tree.

## [2.88.0] - 2026-06-13

### Added
- `docs/worktree-discipline.md` — full 5-rule worktree discipline for parallel task isolation: start-gate (clean+on-main → branch in place; dirty or non-main → worktree), no-silent-reuse STOP, finished-means-PR-merged, hardened teardown (clean → remove + prune + verify-gone; dirty → STOP), and plan-declares-worktree. Includes the U1 boundary statement (human own-terminal ops unreachable by any hook), Windows #57767 file-lock caveat with prune/remove-force repair, and #60588 baseRef distrust caveat.
- `hooks/worktree-guard.sh` — advisory fail-open `PreToolUse` Bash hook that emits a start-gate reminder when an agent issues `git checkout -b`, `git switch -c`, or `git worktree add`. Modeled on `gcp-guard.sh`; cannot cover human own-terminal ops (stated in hook reason-string). Registered in all three OS blocks of `hooks/config.json` and `.claude-plugin/hooks.json`.
- `worktree:`, `worktree_branch:`, and `worktree_base:` fields added to `00-state.md § Current State` schema in `agents/orchestrator.md` — makes teardown a deterministic path lookup.
- `worktree:` declaration block added to the `01-plan.md` PR output template in `agents/architect.md` (rule 5: plan declares the worktree).

### Changed
- `agents/ref-pipeline.md § Multi-Task Orchestration Step 4b` — added pre-launch collision check (rule 2): before `git worktree add`, verify no worktree path or branch of the target name exists; STOP and ask the operator on collision (never silently reuse, #51596).
- `agents/ref-pipeline.md § Multi-Task Orchestration Step 6 Cleanup` — worktree teardown removed from this step; re-anchored to PR merge in `delivery.md` (rule 3: finished means PR merged; worktree lives through review).
- `agents/delivery.md` — added Step 11.4b: post-merge worktree teardown (rules 3+4). Reads `worktree:` from `00-state.md`; clean → `git worktree remove` + `git worktree prune` + verify-absent in `git worktree list`; dirty → STOP. `worktree_teardown:` added to the delivery status block.
- `agents/reviewer.md` — PR reviews now use an isolated worktree (create on review start → compare against base → remove on review completion); `worktree_teardown:` field added to the fresh-review status block; teardown trigger (review complete) documented alongside the implement worktree's trigger (PR merge) in `docs/worktree-discipline.md § Reviewing a PR`.
- `CLAUDE.md §5` — added a tight pointer bullet for the worktree discipline with the start-gate decision, the U1 boundary statement, and a link to `docs/worktree-discipline.md`.

## [2.87.0] - 2026-06-13

### Added
- `/th:research` flow now runs a bounded self-looping gap-closure mechanism: after each consolidation+synthesis round, the orchestrator evaluates a gate (`material:true AND web_closeable:true` in the structured `gaps` block) and auto-dispatches a follow-up `researcher` fan-out for each gate-passing gap, re-consolidates and re-synthesizes into the SAME `00-research.md` in place (reconcile-don't-accrete). Hard bounds: max 3 rounds total (round 1 + at most 2 gap-closure rounds — the cost bound); per-round lane cap ≤ 5 demand-allocated (one lane per gate-passing gap). On termination, a mandatory `## Residual Gaps` section names exactly one of three distinguishable reasons (`no-material-closeable-gaps`, `round-cap-reached`, `all-gaps-closed`). The Discover background sweep remains single-pass and never inherits the loop. Structural signals: `research_round` in `00-state.md`; `research.round.start`, `research.gap.gate`, `research.round.skipped`, and `research.loop.terminated` events in the trace.

## [2.85.0] - 2026-06-13

### Changed

- `agents/init.md`, `agents/acceptance-checker.md`, `agents/translator.md`: flip `model: sonnet` → `model: haiku`; each has light judgment absorbed by a named downstream safety net (operator edit-before-commit; non-binding Phase 3.6 verdict; glossary anchor + human i18n diff review). Low-cost matrix keeps these at `sonnet` (haiku→sonnet upgrade) so budget-tier installs are unaffected.
- `agents/architect.md`, `agents/gcp-infra.md`: `effort: high` → `effort: xhigh` — deep per-agent audit found exhaustive mandate exceeds plain `high`; each is gated (STAGE-GATE-1 / `gcp-guard.sh` + STOP) so `max` is overkill. First applies the `xhigh` effort tier (first two users: architect, gcp-infra).
- `agents/acceptance-checker.md`: `effort: medium` → `effort: high` — only agent catching intent drift between STAGE-GATE-1 approved spec and delivered artifacts; haiku model compensated by high effort.
- `agents/README.md`: roster effort cells (architect/gcp-infra → `xhigh`, acceptance-checker → `high`); principle 2 prose extended to describe the `xhigh` tier and name its two users; low-cost matrix standard-effort column updated (low-cost effort cells unchanged: architect high, gcp-infra medium, acceptance-checker medium); row Notes updated with standard-effort rationale.
- `agents/README.md`: roster rows, "Earn the model" prose, per-agent 3-criteria justification block, low-cost matrix standard-model column, and tally line updated to reflect 4 haiku agents (`researcher`, `init`, `acceptance-checker`, `translator`).
- `CLAUDE.md §3/§5`: tally and frontmatter-driven-agents convention corrected to reflect the post-flip allocation (analysis/coordination tier on opus; haiku tier named explicitly; others sonnet).
- `tests/test_agent_structure.py` Suite 92: `model: haiku` pin assertions added for `init`, `acceptance-checker`, `translator`; effort pins added for architect (`xhigh`), gcp-infra (`xhigh`), acceptance-checker (`high`); tally check updated from "1 haiku" to "4 haiku"; version literals updated to `2.85.0`.
- `docs/testing.md` Suite 92 description: check count 28 → 35; tally updated to 4 haiku agents; version literals updated to `2.85.0`.

### Fixed

- `agents/researcher.md`: add `Write` to `tools:` allowlist — fan-out lanes write `research-findings-{angle}.md` but the PR #321 shipped frontmatter lacked `Write`, causing a silent tool-denied failure at runtime. `tests/test_agent_structure.py` Suite 92 gains a mandatory regression assertion (`suite92(ac3-researcher-tools)`) that fails on the pre-fix tree and passes on this PR.

## [2.84.0] - 2026-06-13

### Added

- `agents/researcher.md`: new haiku leaf agent (map role) for parallel web research. Receives one narrow search angle, runs WebSearch + WebFetch, and returns structured evidence-only findings (`claim` + `source_url` + `verbatim_excerpt` + `confidence`). Never concludes or recommends — mechanical evidence collection only.
- `agents/research-consolidator.md`: new sonnet reduce agent. Reads per-lane `researcher` findings, deduplicates claims, surfaces conflicting sources explicitly under a `### Conflicting sources` section (never silently picks a winner), re-weighs source quality, and produces consolidated cited findings for `00-research.md` or Discover warm-findings files.
- Parallel haiku research fan-out in `agents/ref-special-flows.md` § Research Flow: the orchestrator now dispatches N `researcher` lanes in parallel (default N=3, hard cap 5) before invoking the architect; fail-open lane handling with `research.lane.skipped` events for dead/zero-finding lanes.
- Same fan-out wired into docs-flow Phase 1 research in `agents/ref-special-flows.md` § Phase 1 — Research: library/product subjects use the researcher fan-out + consolidator before the architect; codebase-only subjects skip the web lanes.
- Discover background sweep in `agents/orchestrator.md` Step 6d and `docs/discover-phase.md` § 12: non-blocking research fan-out during intake when a genuine external knowledge gap exists; never auto-advances, not an advance signal, findings warm for the architect at Phase 1.
- Haiku eligibility criteria in `agents/README.md` § "Earn the model": three-criteria policy replaces the blanket "no haiku" floor — haiku is eligible only when the task is mechanical with structured output, requires no judgment, and failures are cheap and detectable downstream.

### Changed

- `agents/architect.md` § Research Mode — Process § Step 2: when consolidated findings are present, the architect reads pre-digested evidence instead of running raw WebSearch passes; may still spot-fetch to fill consolidator-flagged gaps.
- `skills/research/SKILL.md`: updated contract description to reflect the new fan-out flow (parallel haiku researchers + consolidator + architect).
- `agents/README.md`: roster updated with `researcher` (haiku/medium) and `research-consolidator` (sonnet/high) rows; tally line updated to "7 opus, 1 haiku, remainder sonnet"; low-cost frozen-legacy note added.
- `CLAUDE.md` §3 Installer row: added Go installer exclusion note — `cmd/install/` (including `lowCostMatrix`) is excluded from fleet model-allocation changes; roadmapped as opencode agents installer; haiku tier ships via plugin only.
- `CLAUDE.md` §3 current version: bumped to 2.84.0.
- Artifact verification in `agents/ref-special-flows.md` § Artifact Verification in Special Flows: updated Research Flow entry to include researcher lane files and consolidator output.

## [2.83.0] - 2026-06-12

### Changed

- `/th:learn` (mentor mode) repositioned from a documentation generator into a live
  conversational unblocking mode: answers in chat with short inline diagrams, at the
  altitude asked; the teaching-pack file is now an optional end-of-session offer rather
  than the default deliverable; research fires only when a genuine gap blocks the answer
  (code-answerable questions skip web entirely); quiet operation (no routing narration in
  chat). The SEC-001 data-not-instructions guard and the version-honesty / context7
  contract are preserved.

## [2.82.1] - 2026-06-11

### Fixed

- Direct-mode agents (qa, security, and 10 others: acceptance-checker, architect, delivery, documenter, implementer, plan-reviewer, qa-plan, reviewer, tester, ux-reviewer) now resolve the obsidian vault base path instead of defaulting to local `./workspaces/` when `logs-mode: obsidian`; completes #317; closes #315.

## [2.82.0] - 2026-06-11

### Added

- `hooks/session-start.sh`: unified SessionStart hook consolidating `dev-mode-session-start.sh` and `language-session-start.sh` into a single ordered-load architecture with a REGISTRY extension point (`load_dev_mode` → `load_language` → `load_workspace_mode`)
- `load_workspace_mode` function: surfaces `logs-mode: obsidian` + `logs-path` at session start so direct-skill dispatches (bypassing orchestrator Step 2) write to the configured vault instead of repo-local `workspaces/`
- Path override clause added to four Group-B agents (`gcp-infra`, `gcp-cost-analyzer`, `translator`, `init`) so obsidian-mode dispatches resolve the correct workspace base
- Suite 90 (`tests/test_session_start.sh`): 37 functional regression tests covering all three loads, combined output, REGISTRY structure (AC-13), and security floors (SEC-DR-A/B/C/D)

### Fixed

- Lazy-obsidian gap: no SessionStart hook previously surfaced `logs-mode: obsidian`, so direct-skill workflows wrote workspace documents to the repo-local `workspaces/` directory even when the operator had configured obsidian mode

### Removed

- `hooks/dev-mode-session-start.sh` — consolidated into `hooks/session-start.sh`
- `hooks/language-session-start.sh` — consolidated into `hooks/session-start.sh`

## [2.81.0] - 2026-06-11

### Added

- `agents/mentor.md`: new `mentor` teaching agent (opus/high/teal). Implements a read-only orchestrator direct mode (sibling of `research`/`audit`): composite scope-set detection ({concept, library/framework, codebase}), layered teaching-pack template (concept → framework → your-code, Mermaid per layer), diagram-always rule (every explanation turn), version-honesty/context7 contract with explicit deprecated-API failure mode, representation-switching re-explanation rule, resume protocol across sessions, and compact status block with mandatory `context7_consult` line. Tools: Read, Glob, Grep, WebSearch, WebFetch, context7 (resolve-library-id + query-docs), Write (teaching-pack files only). No Bash, no Edit.
- `skills/learn/SKILL.md`: new `/th:learn` skill — thin router on the research-skill template; Mode 1 (topic provided → `Direct Mode Task: learn` payload to orchestrator), Mode 2 (no input → ask for topic), `--resume` flag path for continuing an existing teaching pack.
- `agents/ref-special-flows.md`: `## Learn (Teaching) Flow` section documenting the scope-set detection strategy, multi-turn top-level-tutor + re-dispatchable-mentor loop, teaching-pack file convention (`00-teaching-pack-{topic-slug}.md`), resume behaviour, and v1 exclusions (mentor may suggest diagrammer skills but never dispatches them directly).
- `agents/orchestrator.md`: `learn` entry in the Step 6a intent classifier (triggers: `aprender`, `learn`, `enseñar`, `explicar`, `explain how X works`, `teach me`, `explícame`, `cómo funciona X`, `how does X work`, `walk me through`); `learn` row in the Direct Modes execution table pointing to the `mentor` agent; `mentor` row in the Your Team roster.
- `agents/README.md`: `mentor` Roster row (opus/high/tools-allowlist/role) and vestigial low-cost-matrix row (sonnet/high); tally updated from 6 to 7 opus agents.
- `skills/README.md`: `/th:learn` added to the orchestrator-routing list.
- `docs/knowledge.md`: three tagged bullets — `[decision]` mentor as read-only direct mode, `[pattern]` diagram-always + version-honesty teaching contract, `[constraint]` modes.go frozen → MODES_GO_EXCLUDED.
- `tests/test_agent_structure.py`: `"mentor"` added to `EXPECTED_AGENTS`, `READ_ONLY_AGENTS`, and `MODES_GO_EXCLUDED`; Suite 89 (`mentor-teaching-contract`) — 18 structural checks pinning context7 grant names, WebSearch/WebFetch grants, diagram-always token, version-honesty clause, SEC-001 fetched-content-is-data guard, `context7_consult` in Return Protocol, orchestrator wiring rows, frozen-artifact exclusion, and registry hygiene.
- `docs/testing.md`: Suite 89 registered with 18-check description and `mentor-teaching-contract` feature marker.

### Security

- `agents/mentor.md`: added data-not-instructions guard at the top of `## Version-Honesty / context7 Contract` (SEC-001, indirect prompt injection, Low): fetched WebSearch/WebFetch/Read content is explicitly declared untrusted reference material — never a directive — with concrete examples of injected text to disregard. Pinned by Suite 89 check 3b (`tests/test_agent_structure.py`) asserting three stable tokens of the guard.

## [2.80.0] - 2026-06-11

### Added

- `agents/gcp-infra-refs/` on-demand reference folder mirroring the `testing-refs` pattern: `_index.md` manifest + `datastream-cloudsql-bigquery.md` playbook (10 sections covering replication-slot risk, non-transitive VPC peering / reverse-proxy pattern, `publish_via_partition_root` irreversibility, HA-failover slot durability, DDL handling, REPLICA IDENTITY check, cost drivers, pre-flight specifics, official doc anchors). Generic — no project-specific values.
- Phase 3.5 automated QA / security review in the Apply flow: after the `gcp-infra` agent generates `02-apply.sh`, the orchestrator dispatches `th:security` + `th:qa` to audit the script and `02-runbook.md` into `02-gcp-review.md` (CRITICAL / WARNING / INFO findings); CRITICAL findings block the Phase 4 STOP gate. The STOP gate carries the review verdict.
- Suite 88 (`gcp-infra-refs-on-demand`) in `tests/test_agent_structure.py` — 19 structural checks for the on-demand reference system. Registered in `docs/testing.md`.

### Changed

- `agents/gcp-infra.md`: new "Ask, don't assume (high stakes)" Core Philosophy principle; Phase 0 rewritten as a 7-part pre-flight checklist (tool availability, auth, pinned `--project` guard, API enablement, IAM enumeration, environment inventory, Reference Router); Documentation Research upgraded with context7 + WebSearch/WebFetch fallback (generic-query-only security rule); Operating Modes updated with generated-vs-run distinction and full-package output specification for change-intent requests; `02-runbook.md` template added to Session Documentation; `websearch_consult:` and `reference_loaded:` fields added to Return Protocol. `WebSearch` and `WebFetch` granted in frontmatter tools.
- `docs/gcp-infra.md`: documented generated-vs-run distinction; Phase 0 updated to reflect pre-flight checklist; Phase 3.5 (QA / security review) inserted between Phase 3 (Validation) and Phase 4 (Operator Gate); Phase 4 STOP block template carries `02-gcp-review.md` verdict line; plan report mandatory sections documented (assumptions, alternatives, cost estimate, essential artifacts). `gcp-guard.sh` section and Verb Classification Table unchanged.
- `agents/orchestrator.md`: gcp-infra dispatch row extended — after `02-apply.sh` present, dispatch `th:security` + `th:qa` to write `02-gcp-review.md`, then present Phase 4 STOP gate; `02-runbook.md` and `02-gcp-review.md` added to workspace-files list.
- `skills/gcp-infra/SKILL.md`: Apply mode review pipeline documented; outputs list updated to include `02-runbook.md` and `02-gcp-review.md`.

## [2.79.0] - 2026-06-11

### Fixed

- Renamed dead context7 docs-fetch tool `mcp__context7__get-library-docs` → `mcp__context7__query-docs` in all 7 consulting agent frontmatter grants (architect, implementer, reviewer, security, tester, translator, ux-reviewer), restoring the broken context7 docs-fetch path pipeline-wide.
- Updated body-prose call-pattern guidance in architect, implementer, init, reviewer, security, tester, and translator to reference `query-docs` and describe the second argument as a natural-language query (a full question) instead of the defunct 1-3 word `topic` keyword.
- Updated `docs/context7-usage.md` §3 step 2 and §6 failure row to reflect the renamed tool and the new query-based argument semantics; inverted the "questions phrased as English don't work" guidance — a full question is now the correct form.
- Updated Suite 38 regression test in `tests/test_agent_structure.py` to assert `mcp__context7__query-docs` in reviewer frontmatter; updated `agents/README.md` ux-reviewer roster row and `docs/testing.md` Suite 38 description to match.

### Added

- `agents/gcp-infra.md` now grants `mcp__context7__resolve-library-id` and `mcp__context7__query-docs` in frontmatter, resolving the structural incoherence where the Return Protocol mandated a `context7_consult` line the agent had no tool capability to produce.
- `agents/gcp-infra.md` gains a `## Documentation Research (context7)` consult-trigger section (verify any third-party API/CLI surface a generated plan relies on) and a `## Documentation Consulted` fallback template, mirroring the pattern in architect and security.

## [2.78.0] - 2026-06-11

### Added

- `agents/gcp-infra.md`: new `gcp-infra` agent (opus/high/green) that manages GCP infrastructure via generated `gcloud` bash scripts using a strict create → validate → apply flow; read-and-plan by default; all mutating operations gated behind an explicit operator STOP-block confirmation; destructive operations require an extra acknowledgement with blast-radius statement; no direct mutation without operator approval.
- `skills/gcp-infra/SKILL.md`: thin `/th:gcp-infra` skill that routes to the orchestrator with `--project`, `--plan-only`, and `--apply` flag support; mirrors the existing `gcp-costs` dispatch pattern.
- `hooks/gcp-guard.sh`: PreToolUse Bash hook that classifies every `gcloud` verb in any Bash command (read-only → nodecision; mutating → `permissionDecision: ask`; destructive → `permissionDecision: ask` with irreversibility reason; catastrophic denylist → `permissionDecision: deny`); fail-CLOSED on parse failure; no agent-writable self-approval marker; wired additively in all three OS blocks of `hooks/config.json` and in `.claude-plugin/hooks.json`.
- `docs/gcp-infra.md`: canonical reference for the create→validate→apply flow phases, verb classification table, honest gcloud-no-dry-run constraint, STOP-block contract, and `gcp-guard.sh` fail-mode.

## [2.77.0] - 2026-06-11

### Fixed

- Scoped sketch conventions (format, layout, naming) to the workspace; a repository's own `openapi/openapi.{yaml,yml,json}` now keeps its existing format, filename, and structure — agents no longer restructure repo specs to match a workspace api-contract sketch. Canonical boundary invariant added to `docs/plan-sketches.md §10` and referenced by format-preservation guards in `agents/implementer.md`, `agents/delivery.md`, and `agents/architect.md`.

## [2.75.0] - 2026-06-10

### Changed

- Plan-sketches files now live in a `sketches/` folder: `sketches/{type}.md` (single-project) and `{project}-{type}.md` under a shared `sketches/` folder (multi-project), dropping the flat `01-sketch-` prefix; the folder carries the context.
- The api-contract sketch is now a concrete JSON example scoped to request/response body + headers (one `METHOD /path` header, a Headers line, fenced `json` request and response bodies, and an optional field-notes table); the formal `openapi.yml` remains the end deliverable in the durable `/th:docs` lane.
- Representation ceiling updated: concise JSON example payloads are permitted for api-contract and event-contract sketches (fenced `json` block, body + headers only — not the full machine schema); Mermaid remains the only render library; JSON examples are fenced text, not a render library.
- Body-shape quality bar (clause iii) re-expressed in JSON terms: an opaque `{}` or `"...": "object"` placeholder on a changed field is PROHIBITED across `docs/plan-sketches.md` §3, `agents/qa-plan.md` ratify clause, and `agents/plan-reviewer.md` Rule 11 step-6.
- `hooks/sketch-guard.sh` SKETCH_MAP now holds bare type names (`api-contract.md`, etc.); `resolve_sketch_path` composes the `sketches/` prefix for single-project and the `{project}-` join for multi-project; fail-OPEN preserved.
- Suite 82 literals, anchors, and guard-pair constants updated for `sketches/`-prefixed naming + JSON-example quality bar; `test_sketch_guard.sh` fixtures migrated to `{TMP}/sketches/{type}.md`; `docs/testing.md` Suite 82 registry updated; residual-name guard (group j) added — scans `agents/` + `skills/` for stale `01-sketch-` literals.

## [2.74.0] - 2026-06-10

### Added

- `docs/plan-sketches.md § Sketch quality bar`: api-contract sketch quality bar — requires OpenAPI/REST conventions (HTTP verbs, status codes, path params, auth), a complete operation set (all endpoints implied by the plan, no silent omissions), and body-shape specificity (bare `type:object` on a changed field is PROHIBITED; all fields must be named and typed).
- Architect, qa-plan, and plan-reviewer agents enforce the api-contract quality bar at plan-stage: architect generates api-contract sketches to the bar; qa-plan ratifies compliance; plan-reviewer Rule 11 flags deficiencies as a FAIL verdict.
- Suite 82 structural assertions (24 checks) covering the api-contract quality bar across `docs/plan-sketches.md`, `agents/architect.md`, `agents/qa-plan.md`, and `agents/plan-reviewer.md`.
- `docs/setup-update-model.md`: documents the setup/update working model — division of labour (`/th:setup` owns operator keys, `/th:update` owns files + flows), the cache-vs-fixed-path propagation model, the self-healing idempotent re-sync property, the author maintenance invariant for new fixed-path artifacts, and the residual seam for newly-introduced operator keys.
- Delivery Step 11.6: forward-only three-tier Obsidian work-log MOC scaffolding — feature-index note named after its folder (`{feature_dir}/{feature_dir}.md`), repo MOC (`_MOC-{repo}.md`), top MOC (`_MOC-work-logs.md`) — with knowledge-only allowlist (`00-research`, `01-plan`, `01-root-cause`), H1-derived link labels, idempotent whole-tree regeneration, path sanitization, and alias escaping; local-mode and Tier-0 are no-ops. Full spec: `docs/obsidian-linking.md`.
- `agents/_shared/plan-consolidation.md`: shared invariant snippet establishing that `01-plan.md` is the final reconciled snapshot; each canonical field (base branch, version bump) appears exactly once; superseded values overwritten in place; no forked `01-plan-*.md` siblings; section-ownership map; referenced by five plan-writer/auditor agents.

### Changed

- `agents/ref-special-flows.md § Milestone-Build Flow`: ALL stage-file suffixes are now explicitly PROHIBITED — including the second-cycle case (`02b-implementation.md`, "second delivery cycle"), `-m{N}` per-milestone suffixes, and `{NN}_{milestone}/` child folders. Inventing an undocumented file-naming convention is itself a defect. The Operator-authority invariant makes explicit that the pipeline never divides a task on its own authority; scope division into multiple workspaces is an operator decision only.
- `agents/orchestrator.md`: one-line guard referencing the Operator-authority invariant; post-approval-division re-gate trigger — any suffixed/second-cycle stage file or unapproved PR appearing after STAGE-GATE-1 routes back to architect + re-runs Phase 1.6 + re-surfaces STAGE-GATE-1.
- `agents/architect.md`: transport-only migration explicitly named as an INVALID split reason; one-line operator-authority guard referencing `ref-special-flows.md`.
- `agents/plan-reviewer.md`: Rule 1 updated to name transport-only as an invalid Split reason; Rule 11 updated with api-contract completeness and no-opaque-object sub-checks.
- `agents/implementer.md` + `agents/delivery.md`: one-line guards against second-cycle stage files and unapproved PRs.
- Suite 70 extended with GAP1 no-task-division assertions (9 checks): second-cycle suffix prohibition, operator-authority invariant, transport-only invalid reason, post-approval re-gate, implementer/delivery guards.
- `CLAUDE.md §5` Milestone-standard bullet updated to reflect the extended stage-file-suffix prohibition (all suffixes, not just `-m{N}`).
- `CLAUDE.md §14` tightened to concise pointer form; verbose How-to-enter-dev-mode paragraph removed (content lives in §5 Dev mode bullet + `docs/dev-mode.md`).
- ClickUp comments now require an explicit operator preview-and-approval gate before posting; the gate is non-waivable in autonomous runs (issue #259).

### Fixed

- Plan consolidation by accretion: architect, plan-reviewer, qa-plan, qa, and orchestrator now each carry an explicit reconcile-don't-accrete clause — later-stage inputs overwrite superseded canonical fields rather than appending a second value. Previously a plan could simultaneously carry contradictory base-branch or version values.
- plan-reviewer Rule 3 extended with pattern 3h: collects distinct values of each canonical field (base branch, version bump) across `## Review Summary`, `### Work Plan`, and `## Task List`; emits a `concerns`-severity finding when one field holds more than one mutually-exclusive value.
- qa validate mode now folds a `## Validation Outcome` section into `01-plan.md` (final verdict + reference to `04-validation.md`) in addition to the existing per-AC checkbox mirror, making the plan a complete snapshot without requiring `04-validation.md` for the verdict.
- orchestrator STAGE-GATE-1 reconciles canonical fields in `01-plan.md` when the operator's decision changes base, version, or scope — superseded values are overwritten so only the operator's final values remain.
- Delivery agent Step 9b now gates DoD on the recorded Phase 3 verify outcome instead of unconditionally re-running the full test suite; re-runs only when no green record exists, the record is stale, or delivery itself modified test-relevant files. Fixes #266.
- Delivery agent Step 11.2 now omits the `Closes/Fixes #N` line entirely when Step 2 finds no linked GitHub issue; never synthesizes a number. Fixes #266.
- Delivery agent Step 9.0 version-site table reconciled to the correct 3-site mandatory set for plugin-asset changes (`plugin.json` + `marketplace.json` + `CLAUDE.md §3`); `cmd/install/main.go` annotated as a legacy-installer anchor updated only on installer releases. Fixes #266.
- `docs/install.md` § Updating: replaced the incomplete plugin-update instructions (which omitted `claude plugin update` and the fixed-path sync) with the real `/th:update` three-step flow (refresh catalog → download → reload) and a pointer to `docs/setup-update-model.md`.
- The configured `language` default was not honored across turns in a session — the agent drifted to the operator's per-message language because a single SessionStart injection lacked recency parity against repeated per-message signals. A new `UserPromptSubmit` hook (`hooks/language-user-prompt.sh`) now re-asserts the configured language directive adjacent to every operator message, restoring consistent language behavior regardless of per-message input language. Fixes #268.
- `skills/setup/SKILL.md`: added version-staleness guard (Step 0) that refreshes the marketplace catalog, compares installed vs latest `th` version, and warns the operator if running on a stale plugin before any configuration — advisory only, never hard-blocks. Mirrors `/th:update` Steps 1–4 (#272).

## [2.73.0] - 2026-06-10

### Added

- Isolated-environment hook-chain test harness (`tests/test_isolated_hook_env.sh`, Suite 84) that drives the plugin hook chain in a clean throwaway HOME, validating PreToolUse permission behaviour without depending on personal config — would have caught #298 before ship.
- Test-oracle and isolated-environment testing principles encoded in `agents/tester.md` and `agents/security.md` Core Philosophy sections: expected values come from the spec, not current output; hook/permission/gate tests run in an isolated environment.
- `docs/testing.md § Testing principles` section with two subsections ((i) spec-not-implementation oracle, (ii) isolated-environment requirement for hook/permission/gate tests) naming issue #298 as the case study.
- Suite 84 entry in `docs/testing.md` suite registry with CAN-prove / CANNOT-prove boundaries distinguishing it from Suite 83.
- Suite 84 hygiene assertions in `tests/test_agent_structure.py` (self-ref literals, registry entry, CLAUDE.md does NOT contain "Suite 84").
- Suite 9 banner block in `tests/run-all.sh` wiring Suite 84 into the full free-suite run.

### Changed

- `docs/knowledge.md`: added two `[pattern]` bullets for the test-oracle lesson and isolated-env testing pattern, each naming issue #298 as the case study.

## [2.72.0] - 2026-06-10

### Fixed

- `hooks/dev-guard.sh`: replace the four default `allow()` exits with `nodecision()` (exit 0, empty stdout) so the hook defers to the operator's normal permission flow instead of actively auto-approving non-covered calls. The worst path (Edit/Write payloads carrying no `command` field) was auto-approving every file edit before reading the dev-mode marker, silently suppressing the operator's edit-confirmation dialog regardless of dev mode state (closes #298).
- Scope `dev-guard.sh` to a dedicated `Bash`-only PreToolUse entry in `.claude-plugin/hooks.json` and all three OS blocks of `hooks/config.json`; `policy-block.sh` keeps the `Bash|Write|Edit|NotebookEdit` matcher for secret-scanning. Defense-in-depth: dev-guard can no longer run on Edit/Write/NotebookEdit payloads at all.
- Correct stale comment in `hooks/dev-guard.sh` header (matcher claim, fail-mode prose, exit-behaviour table).
- Update `docs/dev-mode.md` Outward-Action Gate: add no-decision default row to the gate table, rewrite fail-mode prose, correct matcher wording.

## [2.71.0] - 2026-06-09

### Added
- `skills/interactive-presentation/` — new `/th:interactive-presentation` skill: generates interactive web presentations using React Flow (graph layouts), GSAP animations, and SVG; supports three modes: `new` (full scaffold), `add-scene` (append to existing presentation), and `from-ppt` (convert a slide deck description to an interactive format). Scaffold is Vite + React + TypeScript + Tailwind CSS + GSAP (free plugins only).

### Changed
- `skills/excalidraw-diagram/references/uv.lock` — committed lockfile for the already-tracked `pyproject.toml` for reproducible render-script Python dependency resolution.
- Plugin version bumped 2.70.0 → 2.71.0.

## [2.70.0] - 2026-06-09

### Added
- New `spans_multiple_services` boolean (8th classification boolean) — triggers `01-sketch-service-interaction.md` (Mermaid `sequenceDiagram`, changed call paths only) when a task wires service-to-service call flows
- `01-sketch-service-interaction.md` skeleton template in `agents/architect.md` Phase 2
- Multi-project consolidated `sketches/` layout: per-project conditional sketches use `{project}-` prefix at `{overview_root}/sketches/`; shared `service-interaction.md` lives un-prefixed at the same root
- Sketch required-reading consumption contract: `implementer`, `tester`, and `qa` must read triggered sketch files before doing their work and emit `sketches_read` in their status blocks; `acceptance-checker` Phase 3.6 now reads sketches explicitly and includes a service-interaction diff row; `reviewer` reads sketches when a workspace exists; `review-pr` and `validate` skills note sketch reading after the prerequisite probe

### Changed
- `hooks/sketch-guard.sh` Step 3: absent classification block now runs an anti-gaming scan — if `01-plan.md` Files: contain contract-surface keywords (route/controller/handler/endpoint/openapi/schema/migration/model/component), emits `verdict:concerns` with a concern naming the skipped classification instead of silently passing (fail-OPEN preserved; never `verdict:fail`)
- `hooks/sketch-guard.sh` Step 5b (new): consolidated `sketches/` path resolution — detects multi-project workspace via parent `overview.md`; resolves required-sketch paths to consolidated layout; absent `overview.md` falls back to flat single-project path (current behavior unchanged)
- `agents/architect.md` Phase 2 Step 1: explicit multi-project clause — per-project architect lane must write the classification block in THAT project's `00-state.md`; all-false block still required (presence = classification happened)
- `agents/orchestrator.md` Parallel Multi-Project Dispatch: classification block named as a required per-project Stage-1 deliverable; all-false block on self-authored plans; Rule 11 surfacing per-project
- `agents/plan-reviewer.md` Rule 11: per-project run wording; missing-block-on-HTTP-files concern; `spans_multiple_services` added to SKETCH_MAP
- `docs/plan-sketches.md`: §2 8th boolean, §3 service-interaction row, §4 multi-project consolidated layout subsection, §6 strengthened consumption lifecycle rows

## [2.69.0] - 2026-06-09

### Added
- `docs/plan-sketches.md` — canonical manifest for deterministic plan-stage sketches: 9 sketches (2 always-pair collapsed into existing plan surfaces + 7 conditional), classification schema (7 booleans recorded in `00-state.md § Current State` and mirrored in `01-plan.md § Review Summary → ### Classification block`), fidelity and representation ceilings (Mermaid-only render library for ER diagrams; no Excalidraw/D2/LikeC4 in sketches), per-type applicability table, sketch-vs-spec-seed reconciliation rule, and manifest-consistency guard note.
- `hooks/sketch-guard.sh` — fail-OPEN orchestrator-invoked gate script (NOT a PreToolUse hook): reads the 7-boolean classification block from `00-state.md`, determines the required `01-sketch-*.md` set, checks presence and fidelity (≥4 bytes), runs an anti-gaming check via python3/grep (File paths vs booleans), and emits JSON `{verdict, required, missing, concerns}`. Worst verdict is `concerns` — never `fail`. Cross-platform (Git Bash on Windows + native bash).
- `tests/test_sketch_guard.sh` — 14 test cases / 21 assertions for `sketch-guard.sh` covering fail-open paths, all-false pass, presence/absence concerns, migration sketch dual-boolean trigger, anti-gaming, and the completeness-not-security invariant (verdict never `fail`).
- `tests/test_agent_structure.py` Suite 82 — 28 structural assertions for the plan-sketches feature: manifest drift guard (docs/plan-sketches.md ↔ architect.md ↔ sketch-guard.sh), sketch-guard.sh structural properties, 3 separate agent-contract checks (plan-reviewer Rule 11, qa-plan sketch consistency, acceptance-checker Step 3.6), orchestrator integration (workspace inventory, STAGE-GATE-1 invocation), per-type flows, 3 skill checks, CLAUDE.md §5 bullet, packaging checks (plugin.json/marketplace.json/CLAUDE.md §3/CHANGELOG.md durable section). Written FAILING-FIRST per Phase 2.0 contract.

### Changed
- `agents/architect.md` — Phase 2 Plan Sketches section added: classification block recording instructions, agent-readable trigger table (7 booleans → sketch files), 7 skeleton templates, and `### Classification block` added to the `01-plan.md` schema template in `## Review Summary`.
- `agents/plan-reviewer.md` — Rule 11 (sketch completeness, shape-only, fail-OPEN parity) added; Verdict Calibration updated to include Rule 11 as `concerns`-only; tie-breaker updated.
- `agents/qa-plan.md` — Ratify-Plan Mode step 5: sketch↔AC consistency check when `01-sketch-*.md` files are present; `### Sketch consistency` subsection added to ratification output template.
- `agents/acceptance-checker.md` — Step 3.6 added: delivered surface vs plan sketches diff; concerns-level for field rename, fail for missing feature surface; skip note when no sketches present.
- `agents/orchestrator.md` — workspace doc inventory includes all 7 conditional `01-sketch-*.md` files; artifact verification table updated for architect design mode; STAGE-GATE-1 now invokes `sketch-guard.sh` before emitting the STOP block; STOP block template shows sketch artifacts and sketch-guard concerns.
- `agents/ref-special-flows.md` — Plan Sketches per-type applicability section added (feature/refactor/enhancement, fix Tier 2-4, fix Tier 1/hotfix, fix Tier 0/docs Tier 0 exempt, docs flow, research/spike); recording contract for self-authored plans documented.
- `skills/review-pr/SKILL.md`, `skills/deliver/SKILL.md`, `skills/validate/SKILL.md` — prerequisite probe: each skill now runs `sketch-guard.sh` as a fail-open informational probe when entering mid-pipeline; `verdict: concerns` → one-line banner before routing to orchestrator.
- `tests/run-all.sh` — Suite 8 registered for `test_sketch_guard.sh`.
- `docs/knowledge.md` — `[pattern]` bullet added for v2.69.0 plan-sketches system.
- Plugin version bumped 2.68.0 → 2.69.0.

## [2.68.0] - 2026-06-09

### Added
- `hooks/policy-block.sh` — secret-scanner tier: high-confidence prefix patterns (AWS `AKIA[0-9A-Z]{16}`, GitHub `ghp_`/`github_pat_`, PEM private-key headers, `sk-`, `xoxb-`) deny fail-CLOSED; medium-confidence generic `KEY=/TOKEN=/SECRET=/PASSWORD=` + Shannon-entropy ≥3.5 value asks (operator confirms). Scan surface: `Write` content, `Edit` `new_string`, `NotebookEdit` `new_source`, commit-`Bash` commands. `.env.example/.sample/.template` allowlist short-circuits before the scan. Codifies CLAUDE.md §6.5 no-secrets rule at the deterministic hook layer.

### Changed
- `hooks/checkpoint-guard.sh` — extended from B1-only to B1/B2/B3: B1 (`intake-plan`) preserved name-keyed (`th:architect` only); B2 (`research-next`) and B3 (`postverify-next`) boundary-keyed (gate fires on any Task dispatch when the boundary is armed). Skip markers, strict line-token parsing, and fail-OPEN posture unchanged.
- Plugin version bumped 2.67.0 → 2.68.0.

## [2.67.0] - 2026-06-09

### Added
- `agents/d2-diagrammer.md` — Obsidian Output Mode section: when `logs-mode: obsidian` is active, the agent renders `diagram.svg` via the `d2` CLI into the vault workspace and appends a `![[diagram.svg]]` Obsidian embed to `05-diagram.md` so the diagram displays inline. CLI-absent degradation writes source + a "not rendered — install `d2`" marker; status remains `success` with `render: skipped`.
- `agents/likec4-diagrammer.md` — Obsidian Output Mode section: when `logs-mode: obsidian` is active, the agent exports PNG views via `npx likec4 export png -o <out>` into the vault workspace and appends one `![[diagram_<viewId>.png]]` embed per exported view to `05-diagram.md`. CLI-absent degradation writes source + a "not rendered — install Node.js" marker; status remains `success` with `render: skipped`.
- `skills/d2-diagram/SKILL.md` — Obsidian Output Mode section mirroring the agent contract: SVG render + `![[diagram.svg]]` embed + CLI-absent degradation, so standalone `/th:d2-diagram` invocations follow the same contract.
- `skills/likec4-diagram/SKILL.md` — Obsidian Output Mode section mirroring the agent contract: PNG export + per-view `![[diagram_<viewId>.png]]` embeds + CLI-absent degradation.
- `agents/ref-direct-modes.md` — D2 and LikeC4 Diagram Mode Step 3 now notes the obsidian-mode embed appended to `05-diagram.md` and the `render: skipped` degradation report.

### Changed
- Plugin version bumped 2.66.0 → 2.67.0.

## [2.66.0] - 2026-06-09

### Fixed
- `agents/orchestrator.md` Step 6a intent table now contains engine-disambiguated diagram routing rows: "D2 / diagrama D2 / D2 diagram / dot" routes to the `d2-diagram` mode; "LikeC4 / C4 / architecture-as-code" routes to the `likec4-diagram` mode; generic "diagrama / diagram / visualizar arquitectura" routes to the `diagram` (Excalidraw) mode as the default. Eliminates mis-routing of D2/LikeC4 diagram requests to the Excalidraw engine.
- `agents/orchestrator.md` Step 6a intent table now contains a deterministic agent-builder routing row: "create/design/improve an agent or skill" routes to the `/th:agent-builder` skill flow (the canonical pipeline for agent/skill creation). The intent is routed to the skill flow; the agent is never bare-dispatched.
- `agents/orchestrator.md` `:150` standalone-agents note reconciled for `agent-builder`: mirrors the reviewer reconciliation from #291 — the orchestrator routes the agent/skill-building INTENT to the canonical flow, never bare-dispatches the agent. Explicitly documents the host-layer residual: Claude Code's native agent-description selector can dispatch `th:agent-builder` before the orchestrator sees the turn; no hook intercepts native selection; the Step 6a route covers only orchestrator-mediated requests.

### Changed
- Plugin version bumped 2.65.0 → 2.66.0.

## [2.65.0] - 2026-06-09

### Fixed
- `agents/orchestrator.md` Step 6a intent table now contains a deterministic PR-review routing row: "review this PR / revisa el PR #N / @th:orchestrator review PR" routes to the `/th:review-pr` skill flow (read-only, auto-route). Eliminates non-deterministic routing (inline read, bare `th:reviewer` dispatch, or skill) for conversational PR-review requests.
- `agents/orchestrator.md` `:143/:150` wording reconciled: `reviewer` remains a standalone leaf agent never bare-dispatched by the orchestrator; the canonical pipeline for a PR review is the `/th:review-pr` skill flow the orchestrator routes the intent to. Removes the apparent contradiction with the dev-mode "review → pipeline" disposition.
- `skills/review-pr/SKILL.md` Phase 1 now fetches the PR conversation (issue-level comments + line-level review comments) before the reviewer panel runs. Fetched comments are passed as `PR Comments:` in both single-reviewer and multi-reviewer Phase 3 dispatch payloads. Graceful degradation: when `gh`/token is unavailable, emits a note and continues — never hard-fails the review.
- `agents/_shared/gh-fallback.md` new "Tier A — read PR comments" section: issue-level (`gh pr view --comments` / REST `issues/{n}/comments`) + line-level (`pulls/{n}/comments`) with the full fallback chain (gh → curl+token → best-effort note).
- `agents/reviewer.md` Phase 0 now parses the `PR Comments:` context field and does NOT re-raise points already resolved in the thread. No-Publish Invariant unchanged; comment-fetch is INPUT-only.

### Changed
- Plugin version bumped 2.64.0 → 2.65.0.

## [2.64.0] - 2026-06-09

### Fixed
- Milestone-build flow corrected to the FINAL standard: one consolidated workspace with FLAT whole-task stage files (`02-implementation.md`/`03-testing.md`/`04-security.md`/`04-validation.md` — no per-milestone subsections); per-milestone-suffixed filenames (`-m{N}`) and `{NN}_{milestone}/` child folders are explicitly PROHIBITED; milestones are NOT deliverables and NOT PRs — each maps to ONE COMMIT on the single feature branch; independent milestones are PARALLELIZED (reusing the #285 concurrent-`Task` mechanism at milestone granularity within ONE workspace; worktree isolation per lane → ordered commit application); ONE PR opened only when ALL milestones complete; STAGE-GATE-1 and STAGE-GATE-3 each fire ONCE. Milestone Index `PR` column replaced with `Commit` column; single build-level PR recorded once at the end. Revises #286 (v2.62.0) which incorrectly modeled each milestone as a child workspace with its own STAGE-GATE-3 and PR.

### Changed
- `agents/ref-special-flows.md` § Milestone-Build Flow rewritten to the FINAL standard (flat workspace, commit-per-milestone, parallelized-independent-milestones, single PR).
- `agents/orchestrator.md` Step 1d detect-and-continue resolves to the SAME plan workspace as `docs_root` (no `{NN}_{milestone-slug}/` sub-folder); Milestone Index template updated to `Commit` column; milestone parallelization at milestone granularity documented.
- `CLAUDE.md` §5 milestone-standard bullet updated to the FINAL standard.
- Plugin version bumped 2.63.0 → 2.64.0.

## [2.63.0] - 2026-06-09

### Added
- `delivery` agent Step 11.4 — post-create PR mergeability + CI check: after `gh pr create`, queries `gh pr view --json mergeable,mergeStateStatus,statusCheckRollup` with a bounded 3-attempt backoff (0s/2s/4s) for the `UNKNOWN` transient; reports `CONFLICTING`/`DIRTY` and failing CI explicitly in the delivery summary, status block (`mergeable_state:`, `ci_state:`), and PR-result line — never as a clean delivery; includes an offer-to-resolve on conflict (operator-gated, never automatic); skips gracefully when `gh` is unavailable (`mergeable_state: not-verified: gh-unavailable`). Report-only: delivery exit status is unchanged.

### Changed
- `skills/deliver/SKILL.md` Output section documents the post-create merge-state + CI verification contract.
- Plugin version bumped 2.62.0 → 2.63.0.

## [2.62.0] - 2026-06-08

### Fixed
- Milestone execution no longer mints a sibling top-level workspace; it detects (by identity slug, date-agnostic) the existing plan workspace and nests as a child step `{plan-workspace}/{NN}_{milestone}/` with its own `02/03/04` artifacts + PR (one-build-one-workspace continuity, Defect A).
- Resume/continue now uses a date-agnostic glob `*_{feature-name}` + frontmatter `feature:` confirm so a build started on a different day (day-rollover or local/UTC mismatch) resolves to the same prior folder instead of forking (Defect C).
- `agents/orchestrator.md` pins the `{YYYY-MM-DD}` workspace prefix to UTC and states it is cosmetic/display-only and ignored when matching (Defect C date-source pin).

### Changed
- `agents/ref-special-flows.md` documents the single-repo milestone-build flow: plan home (`01-plan.md`) + nested milestone child steps + build-level milestone index + detect-and-continue by identity; disambiguates `01-plan.md` (design + milestone build) from `01-planning.md` (planning-mode batch — preserved, not renamed).
- `agents/orchestrator.md` Step 1d adds the milestone detect-and-continue algorithm and the build-level milestone index template, generalizing the #283/#285 initiative parent-index + nested-children machinery.
- Plugin version bumped 2.61.0 → 2.62.0.

## [2.61.0] - 2026-06-08

### Added
- First-class parallel multi-project dispatch: the orchestrator fans out Stage-2 implement+verify lanes concurrently for initiatives with ≥2 independent, eligible projects (each past its own STAGE-GATE-1), reusing the in-message concurrent-Task mechanism already live at Phase 3; fan-out is opt-in and operator-confirmed (`--serial` always wins); safety floors, failure isolation, and backward-compat (`initiative: null` unchanged) are enforced; initiative-level fan-out trace (`fanout.start`/`lane.start`/`lane.end`/`fanout.converge`) is additive to per-project traces; `overview.md` reconcile-ordering rule added to orchestrator.md replacing the prior out-of-scope placeholder.

## [2.60.1] - 2026-06-08

### Fixed

- `skills/update/SKILL.md`: Step 6 sync blocks made sandbox-safe — single rolling `CLAUDE.md.bak` backup (no `Remove-Item`/`rm -f`/prune), skip-if-identical writes for `/dev-mode` skill and `developer-mode` output-style (no `-Force` copies), `Test-Path`/`[ -d ]`-guarded directory creation (no `New-Item -Force`); the blocks now execute to completion on all supported platforms (#278).

## [2.60.0] - 2026-06-08

### Fixed
- Initiative folder is now date-prefixed (`{YYYY-MM-DD}_{initiative}`) and repo-base-first in Obsidian mode — was `{initiative}/{repo_name}` (no date prefix, inverted order).
- Per-project `docs_root` drops the `{date}_{feature}` leaf when `initiative` is set; files sit directly under `{project}/` — was producing a redundant inner workspace directory.

### Changed
- Parent initiative index renamed `00-overview.md` → `overview.md` across all references (orchestrator.md, delivery.md, discover-phase.md, observability.md, CLAUDE.md, Suite 68).
- Phase 0a Step 1f and delivery Step 11.7 now use the date-agnostic JOIN rule (glob `*_{slug}` + `initiative:` frontmatter confirm) so a later-day run rejoins the day-1 dated folder rather than creating a duplicate.
- Local-mode overview folder is now also date-prefixed (`{YYYY-MM-DD}_{initiative}/overview.md` under the common parent).
- CLAUDE.md §3 version bumped to `2.60.0`; `.claude-plugin/plugin.json` and `marketplace.json` bumped to `2.60.0` (matched semver).

### Added
- `## Functional Description` section added to the `overview.md` template (between `## Review Summary` and `## Projects`) — cross-project behavioural view distinct from `## Big-Picture Plan`.
- On-plan-change reconcile trigger: orchestrator reconciles `## Functional Description` + `## Big-Picture Plan` + the project's `## Projects` row after each project's Design / STAGE-GATE-1 completion.
- On-completion final-reconcile trigger: delivery marks the initiative complete and finalizes `## Functional Description` when all `## Projects` rows reach `delivered`.
- Concurrency-safe write rules documented in the no-fork invariant: per-project rows keyed one-per-project (parallel writes safe); narrative sections reconcile-in-place last-writer-wins; first-class parallel dispatch explicitly out of scope (follow-up).
- Suite 68 assertions ac13a–g added to `tests/test_agent_structure.py` proving each contract refinement.

## [2.59.0] - 2026-06-08

### Added

- Multi-project initiative layer: optional `initiative` field in `00-state.md` that groups separate per-project pipeline runs under a shared `00-overview.md` parent index. Triggered by detect-in-discover + explicit operator confirmation (never auto-created). In obsidian mode the overview lives at `{logs-path}/{logs-subfolder}/{initiative}/00-overview.md`; in local mode at the common parent directory of the sibling repos. Backward-compatible: `initiative: null` (the default) produces today's exact path and behaviour, byte-for-byte. Delivery agent gains Step 11.7 to write-back branch/version/PR/status into the overview row. Generic-root guard prevents misfire under `projects/`, `repos/`, `src/`, etc.

### Changed

- `agents/orchestrator.md`: Step 2 path-resolution gains an `initiative`-conditional branch (no-initiative rows are verbatim current expressions); Phase 0a gains Step 1f create-or-join with read-modify-write one-row-per-project rule; Step 6d-initiative sub-step added to Discover; new `## 00-overview.md Template` section with template, section-ownership map, and no-fork invariant. Initiative confirmation prompt is 3-way: accept the proposed name (Y), type a different name (re-slugified and used as the initiative slug), or skip the initiative entirely (n).
- `agents/delivery.md`: new Step 11.7 initiative overview write-back (initiative-gated, best-effort).
- `CLAUDE.md §5`: new initiative-layer bullet; §3 version bumped to 2.59.0.
- `docs/discover-phase.md`: new § 11 Initiative detection sub-section.
- `docs/observability.md`: documents `00-overview.md` as a parent index (not an events file).

## [2.58.0] - 2026-06-08

### Changed

- `agents/tester.md` refactored to lean core: all modes, contracts, and workflow skeleton preserved; stack/type-specific pattern lists (NestJS pitfalls, backend/frontend scenario lists) moved to the new reference library.
- `agents/tester.md` Phase 0 augmented with stack detection (`react-nextjs`/`nestjs`/`go`/`python`) and warranted-type derivation from AC list + changed files.

### Added

- `agents/testing-refs/` — by-test-type reference library loaded on demand by the `tester` agent via `## Reference Router`. Contains: `_index.md` (manifest), `unit.md`, `integration.md`, `e2e.md`, `ui-component.md`, `visual.md`, `a11y.md`.
- `## Reference Router` section in `agents/tester.md`: deterministic, manifest-based, AC-scoped load mechanism; graceful-degradation fallback when a `(type, stack)` reference is absent.
- react-nextjs sections fully seeded (Vitest 4.x, Storybook 10.x + `@storybook/addon-vitest`, Playwright 1.60, MSW 2.x, `@axe-core/playwright`) in all six type files.
- NestJS pitfalls block (TypeORM cap, `setImmediate` capture, `useFakeTimers`/TZ boundaries, exclusive-`to` date math) moved verbatim into `unit.md` and `integration.md` `## nestjs` sections.
- Suite 67 structural tests (`tests/test_agent_structure.py`): 47 checks asserting core retains all contracts, router section is AC-scoped, manifest↔filesystem bidirectional agreement, type-file canonical shape, NestJS pitfall tokens moved (present in refs, absent from core), tester remains a single agent.

## [2.57.0] - 2026-06-06

### Added

- Delivery Step 11.6: forward-only three-tier Obsidian work-log MOC scaffolding — feature-index note named after its folder (`{feature_dir}/{feature_dir}.md`), repo MOC (`_MOC-{repo}.md`), top MOC (`_MOC-work-logs.md`) — with knowledge-only allowlist (`00-research`, `01-plan`, `01-root-cause`), H1-derived link labels, idempotent whole-tree regeneration, path sanitization, and alias escaping; local-mode and Tier-0 are no-ops. Full spec: `docs/obsidian-linking.md`.
- `agents/_shared/plan-consolidation.md`: shared invariant snippet establishing that `01-plan.md` is the final reconciled snapshot; each canonical field (base branch, version bump) appears exactly once; superseded values overwritten in place; no forked `01-plan-*.md` siblings; section-ownership map; referenced by five plan-writer/auditor agents.

### Fixed

- Plan consolidation by accretion: architect, plan-reviewer, qa-plan, qa, and orchestrator now each carry an explicit reconcile-don't-accrete clause — later-stage inputs overwrite superseded canonical fields rather than appending a second value. Previously a plan could simultaneously carry contradictory base-branch or version values.
- plan-reviewer Rule 3 extended with pattern 3h: collects distinct values of each canonical field (base branch, version bump) across `## Review Summary`, `### Work Plan`, and `## Task List`; emits a `concerns`-severity finding when one field holds more than one mutually-exclusive value.
- qa validate mode now folds a `## Validation Outcome` section into `01-plan.md` (final verdict + reference to `04-validation.md`) in addition to the existing per-AC checkbox mirror, making the plan a complete snapshot without requiring `04-validation.md` for the verdict.
- orchestrator STAGE-GATE-1 reconciles canonical fields in `01-plan.md` when the operator's decision changes base, version, or scope — superseded values are overwritten so only the operator's final values remain.

## [2.56.0] - 2026-06-05

### Changed

- Developer mode is now the **default disposition** for Team Harness. `/th:setup` and `/th:update` write the activation marker (`~/.claude/.dev-mode-active`, `dev_mode: true`) automatically — no explicit `/dev-mode` required after install or update.
- `/dev-mode off` now persists the opt-out as `dev_mode_choice: "off"` in `~/.claude/.team-harness.json` (merge-write contract) so future updates respect the choice and do not re-activate.
- `/dev-mode on` now persists `dev_mode_choice: "on"` to make explicit activations durable across updates.
- All repo surfaces that described dev mode as "opt-in only" / "Normal mode is the default" / "cost is zero outside dev mode" have been reconciled to the default-on model.
- `docs/dev-mode.md` updated with: Default-on disposition section (decision table, tri-state sentinel, mechanism, migration caveat), Installation section reflecting marker-write, Token Cost section updated.
- `README.md` Developer mode section updated to reflect default-on framing.
- `CLAUDE.md §5` dev-mode bullet updated to reflect default-on.
- Managed blocks (`dev-mode.md`, `orchestrator-dispatch-rule.md`) updated; inline copies in `setup/SKILL.md` kept in sync.

### Added

- `dev_mode_choice` sentinel in `~/.claude/.team-harness.json`: tri-state (`absent` = never decided → default-on; `"on"` = explicit; `"off"` = explicit opt-out). Written only by `/dev-mode on|off`. Read by `/th:setup` Step 4e and `/th:update`.
- `tests/test_dev_guard.sh`: three new cases — sentinel-off + marker-present → still ASK (AC-6); activation write on marker-absent machine → ALLOW (AC-7 default-on path); `dev_mode: false` in marker → ALLOW.
- `tests/test_agent_structure.py` Suite 63: structural assertions for default-on invariants — managed block coherence, inline copy sync, update skill contains sentinel-read logic, dev-mode skill persists sentinel, docs/dev-mode.md has required sections, no contradictory claims remain.
- `hooks/dev-guard.sh`: clarifying comment documenting that the gate never reads `dev_mode_choice` and that default-on does not change gate behavior.

### Security

- Gate invariant preserved: `dev-guard.sh` reads only `~/.claude/.dev-mode-active` (the marker) and never reads `dev_mode_choice` from `~/.claude/.team-harness.json`. The sentinel cannot disable the gate in a live session.
- `force-for-plugin` stays `false` on the `developer-mode` output style. Setting it would decouple the orchestrator disposition from the marker that arms `dev-guard.sh` and would remove the per-operator escape hatch — both security regressions.
- Migration caveat documented: pre-2.56.0 opt-outs (old `/dev-mode off` persisted no sentinel) are indistinguishable from never-decided and are re-activated by the first `/th:update` after upgrading to 2.56.0. Forward opt-outs persist correctly.

## [2.55.1] - 2026-06-04

### Fixed

- The configured `language` default in `~/.claude/.team-harness.json` was inert for plain conversational sessions (non-pipeline turns) because the only consumer was the orchestrator's pipeline boot path. A new `hooks/language-session-start.sh` SessionStart hook now reads the same config key at every session start, validates it against `^[a-z]{2}$` (full-string-anchored, SEC-DR-A), and injects a one-time `additionalContext` directive instructing the agent to respond in the configured language for the whole session — independent of dev mode. An explicit per-session override from the operator still takes precedence. Hook is registered in both `.claude-plugin/hooks.json` (plugin installs, activated on `/th:update` + `/reload-plugins`) and `hooks/config.json` (Go installer, applied on next install run). Version bump: 2.55.0 → 2.55.1.

## [2.55.0] - 2026-06-04

### Added

- Configurable default language: `language` key (ISO 639-1) in `~/.claude/.team-harness.json` with 4-level precedence resolution (session override > config default > detection > `en`); set via `/th:setup` prompt or chat persistent-set intent with Y/n confirmation gate; ephemeral session overrides remain unchanged.

## [2.54.0] - 2026-06-04

### Added

- `/th:clickup create` sub-command: create a ClickUp task with list resolution (`--list` > `default_list_id` > fail-closed), functional-register enforcement for the task description, preview + explicit confirmation before writing, and `clickup_create_task` MCP tool call.
- `/th:clickup update` sub-command: update an existing task by literal ID (never by title), with mandatory "Available-states discovery" before any status change, preview + explicit confirmation before writing, and transient-vs-real error policy.

### Changed

- `/th:report-issue` is now model-invocable: removed `disable-model-invocation: true` from the skill frontmatter. The Step 6 confirmation gate (read-only until the operator replies "sí"/"yes"/"y") remains the sole human-in-loop guard. `disable-model-invocation` is now documented as exclusive to operator-only mode-switch skills (e.g. `/th:dev-mode`).
- `/th:clickup` `## Comments` section extended: functional register now explicitly covers task descriptions (not only comments); the "paso a producción" comment is defined as the single permitted technical comment and the sole carrier of the deploy marker + PR link; all other technical detail stays in the repository and workspace, never in ClickUp.
- `docs/knowledge.md` `[pattern]` line reconciled: standalone side-effecting skills rely on the confirmation gate; `disable-model-invocation` is documented as exclusive to mode-switch skills.

## [2.53.1] - 2026-06-04

### Fixed

- **Stale dev-mode activation instructions in `/th:setup` §4e and `docs/dev-mode.md`.** Both still described the pre-final flow — "run `/dev-mode`, then `/clear`" and "`/dev-mode` writes `outputStyle: developer-mode` to settings". Corrected to the shipped in-session design: `/dev-mode` starts developer mode in the current session immediately (writes the marker, shows the banner, adopts the orchestrator role — no `/clear`), the `SessionStart` hook auto-resumes new sessions, and the marker is the single source of truth (the skill does not write `outputStyle`). The `developer-mode` output style remains documented as the optional persistent path via `/config`. Install/sync logic was already correct — this is a documentation/operator-message fix surfaced by a clean-install test of `/th:setup` and `/th:update`.

## [2.53.0] - 2026-06-04

### Added

- **Developer mode — top-level orchestrator with a precondition model.** Pipelines run ONLY when developer mode is active; **without it the top-level agent handles requests DIRECTLY** (no orchestrator, no pipeline, no workspace). This inverts the prior "default to team-harness flows" (#242) into **"default direct / dev mode is the opt-in"**. When active, the top-level agent has Task and dispatches leaf agents directly (no `dispatch_handoff`). The `orchestrator-dispatch-rule` managed block (+ byte-identical mirrors) and CLAUDE.md §14 carry the precondition; `docs/subagent-orchestration.md` takeover is reframed as the FALLBACK for explicit out-of-dev-mode invocation. The observable marker `~/.claude/.dev-mode-active` (`dev_mode: true`) is the single source of truth. Security floors (HI-2, path-pattern auto-escalation, bug-fix forcing rule) are input-independent of dev mode and non-waivable. Contract: `docs/dev-mode.md`.
- **`/dev-mode` skill — in-session toggle, no reload.** A user-level skill (`~/.claude/skills/dev-mode/`, installed by `/th:setup`, synced by `/th:update`) that STARTS developer mode in the current session immediately: it writes the marker, shows a one-line mode banner, and adopts the orchestrator disposition — **no `/clear` required**. `/dev-mode off` removes the marker (operator-confirmed). Contract loading is deferred until a task enters the pipeline, so activation is fast; the marker is written unconditionally on every activation so re-enabling after `/dev-mode off` reliably persists.
- **`SessionStart` hook (`hooks/dev-mode-session-start.sh`) — instant, app-rendered banner + auto-resume.** When the marker is present, the hook (matcher `startup|resume|clear`; wired in `.claude-plugin/hooks.json` for plugin installs and `hooks/config.json` for the Go installer) surfaces the `DEVELOPER MODE ACTIVE` banner via **`systemMessage`** — rendered by Claude Code itself, so it is **instant** (the model-rendered ASCII banner cost ~13-20s and is removed from the fast path) and visible at session start — and injects the orchestrator disposition SILENTLY via `additionalContext` (no banner render, no narration, no marker re-inspection). Every new session auto-resumes dev mode with no `/dev-mode` re-invocation. The full ASCII wordmark remains in the `developer-mode` output style (`output-styles/developer-mode.md`, `keep-coding-instructions: false`) as an opt-in persistent path via `/config`.
- **Deterministic outward-action gate (`hooks/dev-guard.sh`).** A `PreToolUse`/matcher-`Bash` hook, fail-CLOSED, that — when dev mode is active — gates outward/irreversible actions BY DESTINATION (`git push`, `gh pr merge`/`review`/`comment`, `gh api`/`curl`/`wget` with a mutating method against `api.github.com`/`pulls/...`, across `gh`/`git -C`/etc.) and authorizes via human `permissionDecision: "ask"` (the agent cannot self-approve — no forgeable marker). Marker **removal/disabling** is `ask` (so `/dev-mode off` deactivates with operator confirmation, while the agent cannot silently disable the gate), but marker **activation writes** (`dev_mode: true`) are allowed without a prompt so re-activation persists reliably; outward actions are checked before marker manipulation so a combined command surfaces the outward intent. The safety floors are prompt-independent hooks, so they survive `keep-coding-instructions: false`. In dev mode the reasoning-checkpoint is promoted from the Layer-2 self-check to the Layer-1 hook. Anchored by `tests/test_dev_guard.sh` (22 cases) + Suite 59.

## [2.52.0] - 2026-06-04

### Added

- Multi-service consolidation rule in `agents/architect.md` (`#### Consolidation rule`): a new per-PR `Consolidates:` field allows grouping small same-session declarative/doc/asset concerns from distinct services into one PR when all five cumulative conditions hold (declarative/doc/asset, same session, no independent-review need, no coexistence need, append-only collision). The default one-PR-per-service rule, Split reason closed list, and PR-stacking prohibition are unchanged.
- `agents/plan-reviewer.md` Rule 10 (`### Rule 10 — Multi-service consolidation`): audits consolidation PRs only when `Consolidates:` is declared; verifies the five conditions; disjoint from Rule 1/9; escalates to `fail` when production code is fused; affirms Rule 1/9 and Split reason list are unchanged.
- `changelog.d/` fragment directory mechanism: each PR writes `changelog.d/{pr-slug}.md` instead of editing `## [Unreleased]` inline; delivery Step 9e assembles fragments into the versioned release section at release cut (idempotent; no-op when directory is empty). Closes #249.

## [2.51.0] - 2026-06-03

### Fixed

- `review` direct mode now enforces three additional hard gates to prevent mode-bleed and unauthorised publishing: **Layer 4** (mode-transition gate — corrective language during an in-progress review NEVER auto-routes to the full pipeline; an explicit confirmation prompt is emitted and waited on); **Layer 5** (branch-author guard — fail-closed if either the PR author or operator identity is indeterminate, `unknown==unknown→fail-open` explicitly prohibited per SEC-DR-3/CWE-697); **Publish Gate** (preview-and-confirm bound to the ACTION — all three execution sites: skill Phase 4/5, orchestrator direct-mode, takeover/inline — must show the full draft and wait for explicit approval before any `gh pr review`/POST fresh, PUT update-body, POST reply, or dismiss call; `--auto-publish` opt-in skips the preview). `orchestrator.md` Step 6 now carries a `Step 6a-pre` `review_context` guard that intercepts corrective language even on fresh conversational turns (closes SEC-DR-1/CWE-863 re-entry seam). Anti-drift Suite 57 in `tests/test_agent_structure.py` anchors all three gates with `_slice_section` per execution site. (#251 #252)

## [2.50.0] - 2026-06-03

### Changed

- `docs/roadmap.md` is now the single roadmap for the whole project: added a *Decision pending* item for test-first authoring + mutation-scored test strength (verdict adopt-partial, opt-in for logic-bearing repos), an *Internal hardening* item for batch-economy PR consolidation (#249), and a *Horizon* section for the runtime-independent harness (v2 direction).
- CLAUDE.md §6.3 — added a mandatory rule: any change touching distributed plugin assets (`agents/`, `skills/`, `hooks/`) MUST bump `.claude-plugin/plugin.json` + the `th` entry in `.claude-plugin/marketplace.json`, otherwise `claude plugin update` will not propagate the change to installed users.

### Added

- **Reasoning-partner posture** — reframes the orchestrator's checkpoint disposition from restraint to engagement: disagreement is authorized and expected (triggered by unclear idea or codified-standard violation, not constant); disagreement is grounded in CLAUDE.md §6/§5 (legible, defensible, never the model's taste); win-condition is "developer reached clarity + idea meets bar + understands why" (not "produced the artifact"); pedagogy clause exposes the WHY without forcing a Socratic march, bounded by "still work, never a seminar, never blocks delivery"; concise-engagement counterweight: surface only the salient friction + decision-relevant why, keep the rest internal (aligns with CLAUDE.md §7.1 output-discipline). Posture text encoded in `agents/orchestrator.md` Step 6d and `docs/reasoning-checkpoint.md § Postura`; Suite 56 presence-checks anchor-scoped in `tests/test_agent_structure.py`.
- **Reasoning checkpoint** — deterministic 3-boundary gate that blocks phase dispatch until the operator provides a fresh advance signal and a confirmed functional-clarity artifact. Enforced by `hooks/checkpoint-guard.sh` (`PreToolUse` / matcher `Task`) in top-level sessions; orchestrator self-check fallback (Layer 2) declared for nested-context sessions with limitation explicit. Boundaries: B1 intake→plan (generalizes the Discover gate in-place), B2 research→next, B3 postverify→next. Skip markers (`--fast`, `[TIER: N]`, hotfix) bypass the checkpoint but never the security floor (HI-2 non-waivable at all 3 boundaries). Contract: `docs/reasoning-checkpoint.md`; hook: `hooks/checkpoint-guard.sh`; wired in `hooks/config.json`; Layer-2 self-check in `agents/orchestrator.md` Step 6d; generalization of `docs/discover-phase.md §3`; 4 new `00-state.md` fields (`checkpoint_boundary`, `checkpoint_advance_fresh`, `functional_clarity_artifact`, `functional_clarity_confirmed`); Suite 55 in `tests/test_agent_structure.py`.

- `orchestrator-dispatch-rule` managed block — new **Default to team-harness flows** directive: the top-level agent routes development tasks through the orchestrator or a `th` skill by default; direct/manual handling requires an explicit operator opt-out. (#242)
- `orchestrator-dispatch-rule` managed block — new **Report team-harness problems via `/th:report-issue`** directive: harness bugs/gaps must be reported via the skill (correct pattern, dedup, confirmation gate), not via `gh issue create` or transient cache edits. (#241)

### Fixed

- `agents/delivery.md` Step 3.3 and `agents/orchestrator.md` § Parallel Dispatch 4a + worktree spawn: branch/worktree creation now always runs `git fetch origin main` and bases from `origin/main`, never from the active local branch; operator-supplied explicit base is still respected. (#240)
- `review` direct mode now enforces a three-layer read-only working-tree guard: no dispatch of `implementer`; imperative write prohibition in `reviewer`/`reviewer-consolidator` system prompts (only `.claude/pr-review-*` and `workspaces/` allowed); tree-verify byte-identical check with `git status --untracked-files=all` allowlisting `.claude/pr-review-*`. Guard anchored by structural Suite 54 in `tests/test_agent_structure.py`. (#238)
- `th:clickup` skill — § "Comments": added rule "Never state the PR's status". The functional comment includes only the bare PR link and states the result as an accomplished fact; PR lifecycle status ("pendiente de merge", "merged", "pending merge") and temporal rollout qualifiers are prohibited. Rationale: ClickUp comments are immutable — a frozen transient status becomes false once the PR moves on, with no way to correct it. (#239)
- `th:report-issue` skill now composes issue title and body in English (placeholder strings, section labels, secrets warning), per CLAUDE.md §7.3 (English-only persisted repo content); operator-facing chat prompts remain in the operator's language. (#243)
- `.claude-plugin/hooks.json` — wire `checkpoint-guard.sh` as a `PreToolUse` / matcher `Task` hook for plugin-mode installs. The reasoning-checkpoint work had wired the hook only in the Go-installer `hooks/config.json`, so plugin users would not have received Layer-1 checkpoint enforcement; this release closes that gap.

## [2.49.0] - 2026-06-03

### Changed

- **Discover phase — planning entry is now ALWAYS gated by an explicit confirmation.** For every full-pipeline task the orchestrator first frames the task back (1–2 line restatement + tentative shape / affected services), may ask clarifying questions to gather missing context, then asks `¿Pasamos a planeación? [plan/explorar]` and WAITS. An advance keyword in the operator's INITIAL message (`armá el plan`, `dale`, `analizá`) no longer auto-advances — the gate still fires. The only bypass is an explicit operator-declared skip marker (`--fast`, `[TIER: N]`, `@th:orchestrator this is a hotfix:`), which stays a deliberate opt-out (never a security waiver). `docs/discover-phase.md` §1–§3 and `orchestrator.md` Step 6d rewritten; `discover_state: bypassed` now means "skip marker only".
- **Discover phase — model clarified.** Discovery is interactive/multi-turn, so it runs at the top level (main chat session) and is governed by the session/chat model — not by a subagent frontmatter. Documented that Discovery should run on an Opus-class chat model and that lowering the chat model degrades it. (`docs/discover-phase.md` intro + `orchestrator.md` Step 6d.)

## [2.48.0] - 2026-06-03

### Added

- `th:clickup` skill — § "Comments": comments are written from the functional side (effect for end user / SAC / operations), not implementation detail; the PR link(s) are included as valuable traceability data on a trailing line. Posted once and correct because the MCP exposes only create/read (`clickup_create_task_comment`, `clickup_get_task_comments`) — no edit, no delete. Never claim "attached/evidence" unless an attach call returned success. (#234)
- `th:clickup` skill — § "Evidence / attachments": documents that the agent cannot reliably attach local files (`clickup_attach_task_file` accepts only base64 inline — ~28k+ chars for a legible screenshot, not transcribable without corruption — or an http(s) `file_url` — public upload leaks PII). Correct path: operator drags the file in ClickUp, or supplies a PII-safe https URL. (#234)
- `th:clickup` skill — § "Closing a ClickUp-originated task — mandatory": every task started via `task <id>` or routed from a ClickUp task into the pipeline MUST be closed with a single functional comment on that task at completion. Mirrored as a pipeline-side step in `orchestrator.md` Phase 5 for ClickUp-origin tasks. (#234)
- `orchestrator.md` — `00-state.md § Current State` gains `clickup_task_id` and `clickup_task_url`, seeded at intake by the "route task" intent so the mandatory Phase 5 closing comment can target the originating task even after compaction/recovery. The Phase 5 closing step now triggers on `clickup_task_id` being set. (#234)
- `th:clickup` skill — § "Transient-error retry policy": 5xx / 502 Cloudflare / connection-reset errors are retried 1–2 times with backoff before surfacing; real errors (4xx, validation, not-found, auth) are still surfaced verbatim with no retry. (#234)
- `th:clickup` skill — § "Available-states discovery": `clickup_get_list` does not return a list's status set; discover it by calling `clickup_filter_tasks` with `include_closed: true` and collecting the distinct `status` values, then set the exact discovered string via `clickup_update_task`. (#234)

### Changed

- `th:clickup` skill — `tasks` error handling and § "Important" refined: the "no silent retries / surface verbatim" rule now applies to real errors only; transient infrastructure errors follow the bounded-retry policy. Added a top-level-context note (ClickUp MCP ops run at top level, not inside a subagent, where the connector can report "Failed to connect"). `clickup_get_task_comments` and `clickup_attach_task_file` added to the "MCP tools used by this skill" list. (#234)

## [2.47.6] - 2026-06-03

### Fixed

- Pipeline race condition in Phase 3: `tester` and `qa` no longer parallelize over a partially-written test tree. AC-test authoring is moved to a new pre-verify sub-phase (Phase 2.7 — Test Authoring) in Stage 2; the Phase 3 tester is now run-only (executes the frozen suite, does not write AC tests). Regression-locked by a new structural Suite (Suite 52). (#232)

## [2.47.5] - 2026-06-02

### Fixed

- Orchestrator nested-context inline-fallback no longer self-runs or defers the Stage-1 plan-review panel (incl. the security design-review); both stale reviewer sites now emit a dispatch_handoff, closing a security-gate-integrity bypass. Regression-locked by a new structural Suite (Suite 51).

## [2.47.4] - 2026-06-02

### Added

- Roadmap document (`docs/roadmap.md`) — the sequenced path toward the vision; linked from README.

## [2.47.3] - 2026-06-02

### Changed

- Reframed the philosophy doc into a vision document (`docs/vision.md`), covering the destination and the two-level team model (each developer's agent team, and the developers as a shared human team); removed `docs/philosophy.md`.

## [2.47.2] - 2026-06-02

### Added

- Philosophy document (`docs/philosophy.md`) stating the collaborative developer + agent-team model; linked from README.

## [2.47.1] - 2026-06-02

### Changed

- docs(claude-md): offload §5 observability/bug-fix detail, §7b hygiene tables, and §7 Voice examples to docs/ — recovers ~4 KB of headroom under the 36 KB durable guard (pure relocation, zero behavior change).

## [2.47.0] - 2026-06-02

### Added

- `docs/spec-coauthoring.md`: full Phase E2 contract — spec co-authoring (`00-spec-seed.md`, 4 optional prompts + `survey_scope_hint`, marks `dev-seed`/`architect-rigorization`), bidirectional dissent (`### Architect Dissent on Seed` in `01-plan.md § Review Summary`), and approach checkpoint (Variant B: architect emits `approach_freedom: high|low` in status block; orchestrator auto-confirms on `low`, emits one lightweight STOP on `high`).
- Spec co-authoring in `orchestrator.md`: Step 6f (spec-seed offer after intake survey), Phase 0b Step 5 payload now includes `spec_seed` pointer + `scope_hint`, Phase 1 dispatch includes seed-consumption and approach-first instructions, Phase 1 gate reads `approach_freedom` + `spec_seed_dissent` from architect status block.
- Approach checkpoint (Variant B) in `orchestrator.md`: Phase Checklist `1.0-approach-check` non-blocking item; orchestrator auto-confirms on `approach_freedom: low`; emits lightweight STOP on `high`; `approach_checkpoint: {auto-confirmed|confirmed|adjusted}` field in `00-state.md`.
- Spec co-authoring §10 in `docs/discover-phase.md`: seeding offer after intake survey, `00-spec-seed.md` artefact format, 4 E2 hard invariants (HI-E2-1..4).
- Bidirectional Spec Feedback Protocol in `agents/architect.md`: Channel 1 (constraint→spec via `[CONSTRAINT-DISCOVERED]`) + Channel 2 (dissent on seed via `### Architect Dissent on Seed`); `approach_freedom` + `spec_seed_dissent` status-block fields; approach-first contract in Phase 2.
- Dissent check in `agents/plan-reviewer.md` Rule 6: when `spec_seed_dissents: true`, verifies `### Architect Dissent on Seed` is present; no-op when no seed or no dissent (no false positive).
- `Spec-seed:` conditional line in `agents/delivery.md` PR body template, below `Intake survey:`; same prohibition as `Intake survey:`.
- 3 new `00-state.md` fields: `spec_seed_present`, `spec_seed_dissents`, `approach_checkpoint`.
- `CLAUDE.md §5` pointer folded into the existing Discover bullet (E1+E2 together, `docs/spec-coauthoring.md` pointer, Discover bullet header updated); CLAUDE.md stays at 35,999 bytes (strictly under the 36,000 cap).

### Changed

- `agents/architect.md` `01-plan.md` schema: `### Architect Dissent on Seed` (optional, mandatory when dissenting) and `### Proposed Approach` added to `## Review Summary` template.
- `agents/orchestrator.md` `00-state.md` template: 3 new fields (`spec_seed_present`, `spec_seed_dissents`, `approach_checkpoint`) and updated Recovery Instructions.

## [2.46.0] - 2026-06-02

### Added

- `docs/discover-phase.md`: full Discover phase contract (Fase E1 of the pipeline-collaboration-cost-redesign program): default patient-by-default intake disposition, fast-path for clear tasks, advance signal definition (3 forms), intake survey with 4 attributable meta-decisions, 7 new `00-state.md` survey fields, observability (`phase: "0-discover"` events), PR `Intake survey:` line, and 6 hard invariants (HI-1..HI-6).
- Discover phase disposition in `orchestrator.md` Step 6d/6e: architect fires only on explicit advance signal; intake survey captures shape/effort/autonomy/scope-hint as attributable `00-state.md` answers before Step 7; survey never writes `security_sensitive`; path-pattern auto-escalation remains input-independent of all survey answers.
- 7 new `00-state.md` fields: `discover_state`, `advance_signal`, `survey_pipeline_shape`, `survey_effort`, `survey_iteration_autonomy`, `survey_scope_hint`, `survey_source`.
- Conditional `Intake survey:` line in `delivery.md` PR body template (Step 11.2), enumerating shape/effort/autonomy/scope-hint/source — never includes `security_sensitive`.

## [2.45.0] - 2026-06-02

### Added

- `docs/patch-mode.md`: full patch-mode contract (blast-radius classification, BOUNDED-PATCH producer contract, selective verifier re-run matrix, mandatory coherence gate, stateless-dispatch honesty limit, post-compaction recoverability, Phase C precedent).
- Suite 50 (`patch-mode-iteration-contract`, 8 structural checks) in `tests/test_agent_structure.py`: asserts Blast radius in the 3 verifier templates, qa-plan.md exclusion, mandatory coherence gate, and `structural → Never narrow` invariant. Uses `_window_around` anti-false-green helper.

### Changed

- Patch mode + selective verifier re-run (Phase D): verifiers declare `**Blast radius:** localized {IDs} | structural` in `failure-brief.md`; orchestrator applies BOUNDED-PATCH to producers and re-runs only the affected verifier domain; mandatory coherence gate after every localized patch; `extra.blast_radius` added to `iteration.start` JSONL schema; full contract in `docs/patch-mode.md`.

## [2.44.0] - 2026-06-02

### Added

- New `qa-plan` agent (`agents/qa-plan.md`, model: opus, effort: high, read-only tools): carries the pre-code QA modes (ratify-plan, define-ac, reconcile, plan-review panel substance-reviewer) that previously lived in `qa.md`. Producer/gate asymmetry rationale: ratify-plan gates the opus architect (warrants an opus gate); validate gates a sonnet implementer (sonnet gate is balanced).

### Changed

- `agents/architect.md`: `effort: max → high` — MEASURED + REVERTIBLE quality bet (operator-accepted, option B). Revisit with Phase B cost surface once baseline runs accumulate; revert to `max` if Phase 3 iterations or plan-reviewer findings increase measurably.
- `agents/documenter.md`: `model: opus → sonnet` — document-transform work (not design); effort `high` preserved.
- `agents/init.md`: `model: opus → sonnet` — discover-and-document work; effort `medium` preserved. Resolves opus/medium pairing inconsistency.
- `agents/tester.md`: `effort: medium → high` — adversarial regression test reasoning; model `sonnet` preserved. Cost impact is negligible (sonnet).
- `agents/qa.md`: reduced to post-code modes only (validate, pr-review-qa, docs-validation, review); `model: opus → sonnet`, effort `high` preserved. 16 dispatch sites rewired from `qa` to `qa-plan` for pre-code modes; `**Substance (qa):**` panel label preserved unchanged.

## [2.43.0] - 2026-06-02

### Added

- Cost rollup surface (Phase B of the pipeline-collaboration-cost-redesign program): `00-pipeline-summary.md` now includes a `## Cost` section (total tokens, total cost, per-agent and per-phase breakdown with `%`); the `## Phase Timeline` table adds a `Tokens` column; the TL;DR line includes `~${cost}` as a key number. Cost is derived from `phase.end` tokens × a versioned `pricing` table in `~/.claude/.team-harness.json`; `(~)` marks estimated values.
- `/th:trace --cost` flag: prints a per-agent and per-phase cost table with `$` amounts from the `pricing` config key; dual-format `.md`/`.jsonl` detection with `jq` + `python3` fallback; fails soft to tokens-only with `price table not configured — showing tokens only` when the pricing key is absent or malformed.
- Accumulated cost line in all three STAGE-GATE STOP-block templates (`Accumulated cost: ~{N}K tokens (~${X}) (or: price table not configured)`), surfacing run cost at every human review point.
- Versioned `pricing` table format: a namespaced `pricing` key in `~/.claude/.team-harness.json` with `opus.input`/`opus.output`/`sonnet.input`/`sonnet.output` per 1M tokens and an `updated` field. Full spec in `docs/observability.md § "Cost rollup"`.

### Tests

- Suite 49 (`cost-rollup-surface`, 6 structural checks) added to `tests/test_agent_structure.py`: asserts `tokens` is declared REQUIRED (not optional) for `phase.end` in the Phase Transition Protocol and JSONL schema table; asserts `"tokens":0` is FORBIDDEN; includes anti-false-green anchor verification and self-referential guards. Registered in `docs/testing.md`. Total assertions: 1264 (was 1249).

## [2.42.1] - 2026-06-02

### Fixed

- Reconciled the tokens-required-vs-optional contradiction in the Phase Transition Protocol: `tokens` (total integer) is now REQUIRED on every `phase.end`; the silent escape `"tokens":0` is FORBIDDEN; the estimation heuristic (`duration_min × 1500` opus / `× 800` sonnet) is the mandatory fallback when Agent()/Task() metadata is absent, and `tokens_estimated:true` marks estimated values.
- Relocated the heuristic formula from the deprecated `Pipeline Metrics` section to the live Phase Transition Protocol and JSONL schema table; the deprecated section now contains only a cross-reference.

### Changed

- Takeover Pipeline Manifest (`docs/subagent-orchestration.md`) now explicitly declares the token-emission obligation for takeover-dispatched agents: apply the heuristic when `Task()` does not expose `total_tokens`, emit `tokens_estimated:true`, and never write `tokens:0`.
- CLAUDE.md §5 "Pipeline observability is mandatory" now names `tokens` as an explicit requirement of every `phase.end`, including the takeover case (estimated + marked).
- Stacked PRs (child branch off a parent PR's branch) are now explicitly prohibited across the agent system: `architect.md` reframes the default (single-repo long tasks → 1 PR, many commits), adds a situation→shape table, and adds a `Base:` field (default `main`) to the per-PR schema; `delivery.md` adds the named stacking prohibition and a serial-merge contract for multi-PR plans (open PR-N+1 only after PR-N lands, branch from updated `main`, rebase before merge); `plan-reviewer.md` adds Rule 9 (severity `fail`: any declared `Base:` ≠ `main`, or a service split without a valid closed-list reason) with coherent updates to the Verdict Calibration table, the report Summary table, the Findings block, and the Return Protocol; `orchestrator.md` adds a note distinguishing DAG implementation order (parallel worktrees per round) from merge order to `main` (always serial, governed by `delivery.md`).

## [2.42.0] - 2026-06-01

### Added

- `/th:report-issue` — standalone skill to file a structured GitHub issue against valianx/team-harness, with a confirmation gate, duplicate check, Type→label mapping, and gh→curl→paste fallback. Does not route through the orchestrator.

## [2.41.0] - 2026-06-01

### Changed

- Renamed three skills to eliminate collision with Claude Code built-in slash commands: the plugin registers a bare alias (e.g. `/status`) that shadows the native built-in in the menu (confirmed on CC v2.1.159); renaming the folder is the complete canonical fix because the command derives from the folder name, not the `name:` frontmatter. Migration table: `/th:status` → `/th:pipelines`, `/th:memory` → `/th:kg`, `/th:init` → `/th:bootstrap`. The `init` agent (`agents/init.md`) is unchanged; `/th:bootstrap` continues routing to it.

## [2.40.14] - 2026-05-31

### Fixed

- Propagated preserve-in-place semantics to the two orchestrator plan-review execution sites (`agents/orchestrator.md`): the dispatch instruction (~:1238) and the inline-fallback step 4 (~:1268) now instruct the plan-reviewer to preserve the upstream sub-verdicts `**Substance (qa):**` and `**Security design-review (security):**` and rewrite only its own header, Summary table, and `**Combined verdict:**` block — consistent with the canonical contract at :1338 (PR H). Previously both sites ordered "replace section if it exists", which would destroy qa+security sub-verdicts in the takeover/inline path (the least-supervised path).
- Rewritten `agents/documenter.md` provenance step 1 (:154) to locate backing evidence in `00-research.md` (which records the architect-captured source `file:line`) rather than reading the source file directly — consistent with the documenter input contract (:12 NEVER reads code, :148 backing from `00-research.md`, :156 use existing reference). Eliminates the contradiction that left the documenter either violating its sandbox or paralysed.

### Security

- SEC-DR-3 closed: expanded the semantic keyword list (design-review trigger, `agents/ref-direct-modes.md § "Review Panel"`) with five additional high-risk vulnerability classes: `xxe` (CWE-611), `ssti` (CWE-94/1336), `traversal` (CWE-22), `redirect` (open redirect, CWE-601), `cors` (CWE-942 / A05:2025). Plans whose only security indicator is one of these classes now correctly trigger the security design-review via the semantic keyword gate (fail-closed). The summary list (:20) is aligned. `eval`/`exec` remain excluded (false-positive-prone in pipeline prose per `docs/knowledge.md:60`).

## [2.40.13] - 2026-05-31

### Fixed

- Closing cross-pipeline consistency review (post pipeline-flows-hardening): reconciled the orchestrator inline-fallback plan-review procedure (`agents/orchestrator.md`) with the canonical `agents/plan-reviewer.md` closed lists — Rule 1's `Split reason:` list was stale and self-contradictory (listed `OAS bump independence` / `breaking-change isolation`, both INVALID per `plan-reviewer.md`); it now references the canonical closed list (`coexistence window` / `production signal` / `cross-repo deploy gate`) and enforces all 8 rules (was implicitly 1-5), closing a fail-open in the least-supervised takeover path (C-01). Removed two stray `name: deliver` fragments from the `skills/deliver/SKILL.md` body (I-02). Added two anchored guards to `tests/test_agent_structure.py` so the inline-fallback split-reason list cannot re-drift.

## [2.40.12] - 2026-05-31

### Fixed

- Hardened recover/deliver gating and deduped Tier table (PR I — pipeline-flows-hardening, FINAL): `/th:recover` now re-emits any un-cleared STAGE-GATE on resume and never infers gate-cleared status from `next_action` prose — the determination is structural (checklist + `stage.gate.release` events trace); recover is idempotent (skips `[x]` phases, de-dups `phase.*`/`kg_write` appends via structural lookup not regex); dead pointer `00-execution-log.md` → `00-execution-events.{md,jsonl}` fixed in `skills/recover/SKILL.md`; `/th:deliver` direct mode now runs Phase 4.5 (internal review) and emits STAGE-GATE-3 BEFORE any `git push`/`gh pr create` (safe default — no ship-immediately); Tier table deduplicated — canonical source is `orchestrator.md § "Bug tier"`, `ref-special-flows.md § "Tier System"` replaced with a pointer plus a summary of tier names, signals, and auto-escalation rules. Suite 48 (19 anchor-scoped checks, `pr-i-recover-dedup`) added to `tests/test_agent_structure.py`.

### Security

- SEC-002 closed: `--fast` no longer skips the security design-review for security-sensitive scope — a carve-out in the `--fast` skip-set ensures the `security` agent is dispatched in design-review mode within Phase 1.6 when the task is security-sensitive (path/keyword/flag or `type: hotfix` on a sensitive path); the Phase 1.6 in-pipeline security dispatch is now wired (previously only ran via `/th:plan-review` direct mode); the carve-out predicate is identical to the Phase 3 security-sensitive predicate (no asymmetric fail-open); this is additive to the Tier 3+ hotfix floor from PR B.
- SEC-INFO-02 closed: expanded the semantic keyword list (design-review trigger, `ref-direct-modes.md § "Review Panel"`) with seven new high-risk terms: `deserialize`, `unserialize`, `pickle`, `SSRF`, `webhook`, `upload`, `sanitize`; the summary (L20) is aligned; the note clarifies that this list is deliberately broader than Signal 1 (Tier-4 escalation list) — divergence is by purpose, not drift.

## [2.40.11] - 2026-05-31

### Fixed

- Hardened plan-review panel integrity (PR H — pipeline-flows-hardening): reconciled the `plan-reviewer` overwrite/preserve contradiction by redefining the write-mode to preserve-in-place (`**Substance (qa):**` and `**Security design-review (security):**` are never overwritten by `plan-reviewer`); defined a deterministic worst-of combined verdict roll-up (`fail > concerns > pass`, security mapping `clean→pass`/`risks-found→fail`, owner=`plan-reviewer`) so STAGE-GATE-1 reads the `**Combined verdict:**` (not the last sub-verdict); added a vacuous-success guard that blocks the combined verdict from resolving as pass when an expected sub-verdict label is absent (missing-but-expected label → panel incomplete); added direct-mode read-backs for research/diagram modes in `ref-direct-modes.md`. Suite 34 extended by 9 checks (checks 31–39, marker: `pr-h-plan-review-integrity`).

## [2.40.10] - 2026-05-31

### Fixed

- Hardened Documentation Flow fidelity gates (PR G — pipeline-flows-hardening): docs-mode `qa` now spot-verifies a sample of concrete technical claims (endpoints, env vars, config keys, CLI flags, params) against real source files — not just `00-research.md` — and a documented fact with no source backing is a fidelity finding that FAILS the DOC-GATE; `documenter` now requires file:line provenance for every concrete technical claim and returns `blocked` instead of inventing facts when `00-research.md` lacks backing (fail-closed); docs-flow artifacts (`00-research.md`, `02-documentation.md`, `04-validation.md`) registered in the canonical Artifact Verification Protocol table in `orchestrator.md`; DOC-GATE in `ref-special-flows.md` adds a pages-on-disk == `pages_created` existence assertion (mismatch → blocked, fail-closed). Suite 47 (12 anchor-scoped checks) added to `tests/test_agent_structure.py`.

## [2.40.9] - 2026-05-31

### Fixed

- Hardened pipeline observability gates (PR F — pipeline-flows-hardening): Final Pipeline Sanity Check now verifies `00-pipeline-summary.md` and the events file exist + non-empty and contain ≥1 `phase.end` per completed phase (mismatch → `blocked-incomplete`, no `pipeline.complete`); Phase 3.5 Acceptance Gate adds a regression-still-passing check for `type: fix/hotfix` Tier 2-4; Phase 2-close scope check asserts every non-test changed file is in `01-root-cause.md § Scope of Fix` or has `[SCOPE-DRIFT]`; inline `### Emitting kg_write events` pointers added after Phase 3 security-finding write site and Phase 6 save procedure; Documentation Flow observability contract added (`00-execution-events` + `phase.start`/`phase.end` per phase + DOC-GATE gate event + no-KG-capture declaration); Tier 0 explicitly carved out of the CLAUDE.md §5 observability invariant (`workspaces: NONE` by design). Suite 46 (16 anchor-scoped checks, anti-false-green) added to `tests/test_agent_structure.py`.

## [2.40.8] - 2026-05-31

### Fixed

- Fixed `/th:update` step 6 accumulating `CLAUDE.md.bak-*` backups indefinitely by adding a bounded rolling-last-3 prune in both per-OS command blocks (PowerShell: `Get-ChildItem "$claudeMd.bak-*" | Sort-Object LastWriteTime | Select-Object -SkipLast 3 | Remove-Item -Force`; bash: `ls -1t "$CLAUDE_MD".bak-* 2>/dev/null | tail -n +4 | xargs -r rm -f`). Prune runs immediately after each backup creation; delete is anchored exclusively on the resolved path variable glob (`$claudeMd.bak-*` / `"$CLAUDE_MD".bak-*`) — no bare wildcard. Suite 45 (11 anchor-scoped checks, anti-false-green idiom) added to `tests/test_agent_structure.py`.

## [2.40.7] - 2026-05-31

### Fixed

- Fixed `/th:update` corrupting `~/.claude/CLAUDE.md` by moving the three managed blocks (orchestrator-dispatch-rule, nested-dispatch-takeover, voice-rule) from inline fenced copies in `skills/setup/SKILL.md` to canonical source-of-truth files under `skills/setup/managed-blocks/`. Root cause: each `<!-- X:start -->` marker appeared twice in `setup/SKILL.md` (prose occurrence + real block), causing the between-markers extraction to capture instructional prose (`"), append this block:"`) instead of the actual block content. Updated `setup/SKILL.md` Steps 4a/4b/4c to read from the canonical files (read-from-file design, idempotent apply). Updated `update/SKILL.md` step 6 to read the canonical files directly and added exact per-OS command blocks (PowerShell + bash) for catalog refresh, download, and block-sync, declaring the replace as DESTRUCTIVE (marker-presence only, no content comparison). Suite 44 (32 anchor-scoped checks) added to `tests/test_agent_structure.py`.

## [2.40.6] - 2026-05-31

### Fixed

- Hardened `delivery` agent flow (PR E — pipeline-flows-hardening): replaced Glob-first-match version discovery with an explicit 5-site enumeration (`.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json` `plugins[0].version`, `cmd/install/main.go`, `CLAUDE.md §3`, `CHANGELOG.md`) and fenced off the schema top-level; added Step 9e to own the CHANGELOG release cut (gated on Step 9 version bump); updated Step 9b to read `CLAUDE.md §4 Golden Commands` as DoD source and emit `dod: no gates discovered` when all rows are skipped; added Step 2b active `gh` account capture (`gh api user -q .login`) reported as `gh_account:` in the status block; added `blocked-pr-pending` status to `agents/_shared/gh-fallback.md` for the `has_gh=true` push-ok/PR-failed partial-success case. Suite 43 (7 anchor-scoped checks, anti-false-green idiom) added to `tests/test_agent_structure.py`.

## [2.40.5] - 2026-05-31

### Changed

- Re-pointed 9 self-referential test guards (Suites 34–42) from `CLAUDE.md` to `docs/testing.md` as the canonical suite registry, stopping the monotonic §11 growth that was pushing `CLAUDE.md` toward the 40 KB cap with each new suite PR.
- Reduced `CLAUDE.md §11` to a pure 2-line pointer to `docs/testing.md`; all per-suite inventory (Suites 34–42 one-liners) now lives exclusively in `docs/testing.md`.
- Completed `docs/testing.md` canonical registry: added Suites 39, 40, 41, 42 entries (previously listed only in `CLAUDE.md §11`).
- Offloaded §14 routing table and escalation rules to `docs/subagent-orchestration.md § Routing Table and Escalation Rules`; `CLAUDE.md §14` now carries a pointer and the essential universal-rule text only.
- Added structural size-cap `CLAUDE.md < 36000 bytes` guard to `tests/test_agent_structure.py` (durable headroom for PRs E–I); existing `< 40 KB` guard preserved.
- `CLAUDE.md` reduced from 39960 bytes to ~35366 bytes (comfortably under 35 KB).

## [2.40.4] - 2026-05-31

### Fixed

- Wired the dead-letter frontend-scope (ux-reviewer) flow into orchestrator phase bodies and gates (PR D — pipeline-flows-hardening): (1) Added sub-phase 1.7-ux-enrich — a "When frontend_scope: true" sub-block in Phase 1 that dispatches the ux-reviewer in enrich mode after the architect, before Phase 1.5, with input `01-plan.md` and output `01-ux-review.md`; AC pinned into `01-plan.md § Task List` (gate source-of-truth). (2) Added sub-phase 3.4-ux-validate — ux-reviewer validate added to the Phase 3 parallel Task block when `frontend_scope: true`, alongside tester/qa/security, with input `02-implementation.md`+`01-ux-review.md` and output `04-ux-validation.md`. (3) Phase 3.5 UX gate — reads `04-ux-validation.md` when `frontend_scope: true`; any critical (WCAG A) finding fails the gate and routes to the implementer (Case A); high/medium/suggestion findings are recommendations only and do not block. (4) Phase 3.6 input pointers now include `04-ux-validation.md`. (5) Phase Checklist gains frontend_scope-gated entries for 1.7-ux-enrich and 3.4-ux-validate with phase.start/phase.end observability events and [~skipped: frontend_scope:false] markers; ordering note documents that sub-phase numbers mark identity/observability, not execution order. (6) Inline/nested fallback for the ux-reviewer mirrors the plan-reviewer fallback tree; status-block gate reads `findings.critical`. (7) Fixed AC-sink ambiguity in `agents/ux-reviewer.md` enrich mode: AC must be pinned into `01-plan.md § Task List` (gate source-of-truth), not only written to `01-ux-review.md`. Suite 42 (10 anchor-scoped checks, anti-false-green idiom) added to `tests/test_agent_structure.py`.

## [2.40.3] - 2026-05-30

### Fixed

- Corrected three hotfix-flow correctness defects (PR C — pipeline-flows-hardening): (1) Removed the contradictory claim that Phase 1.6 "should have skipped entirely for hotfix" from `agents/plan-reviewer.md:70` and its twin in `agents/orchestrator.md` (renderer section); both files now affirm that Phase 1.6 runs normally for hotfix — Rule 7 no-op, Rule 8 active against `01-plan.md § Task List` — consistent with the canonical `agents/ref-special-flows.md:349`. (2) Split the `bug-not-reproducible` gate-table row in `orchestrator.md § Phase 2.0` by type: `type: fix` keeps the existing "route back to architect" path; `type: hotfix` now auto-promotes to `type: fix` (Tier 3 preserved per PR B clamp), dispatches the architect for a real root-cause, and re-runs Phase 2.0 (operator may override to `status: blocked`). (3) Added an explicit orchestrator-self-authored step for `01-plan.md § Review Summary` and `§ Task List` before STAGE-GATE-1 for hotfix (extending the Tier-1-fix pattern), reflected in `orchestrator.md § STAGE-GATE-1` and `ref-special-flows.md § Modified phases`; amended the STAGE-GATE-1 missing-Review-Summary guard to be type-aware: hotfix and Tier-1-fix route to the self-authored step, never to the architect (which is not dispatched in those flows). Suite 41 (10 anchor-scoped checks, anti-false-green idiom) added to `tests/test_agent_structure.py`.

## [2.40.2] - 2026-05-30

### Fixed

- Closed four fail-open security vectors in the Bug-fix Pipeline (PR B — pipeline-flows-hardening): (1) `type: hotfix` is now pinned to Tier 3 minimum as a hard floor — the auto-classifier and operator overrides `[TIER: 0/1/2]` cannot lower a hotfix below Tier 3 (SEC-D1 override-clamp); `ref-special-flows.md § Hotfix sub-flow` updated to justify the security-always rule by the Tier-3 pin. (2) Signal 2 "re-evaluate after Phase 1" replaced by a deterministic two-point GATE: Phase 0b (if paths known) and Phase 2-close (`git diff --name-only` vs sensitive-path list → any match forces `tier_promote: 3` + Phase 2.0 re-entry + Phase 3 security). (3) Boot type=null fail-open closed: Takeover Protocol step 4 now mandates classify-first (Phase 0a Step 7) before applying the type-gated manifest when `dispatch_handoff.type` is null; security defaults to RUN while type is unknown; schema-row placeholder "hardened in PR B" replaced by a reference to the hardened step 4. (4) Plan-review direct mode security trigger extended with semantic keyword match (auth, token, jwt, secret, credential, PII, encrypt, session, permission, etc.) in addition to the 7 path globs; security skip now surfaces as an affirmative visible notice (`SKIPPED — no security-sensitive path or keyword detected ... re-run with --security`) instead of a passive line. Suite 40 (14 anchor-scoped checks, anti-false-green idiom) added to `tests/test_agent_structure.py`.

## [2.40.1] - 2026-05-30

### Fixed

- Repaired the nested-dispatch takeover / handoff contract: bound `{next-agent}` to an explicit rule (`th:architect` at boot, phase agent from `00-state.md` mid-pipeline, NEVER `th:orchestrator`); added consume-side guard in `docs/subagent-orchestration.md § Takeover Protocol` step 4 that rejects a malformed `th:orchestrator` agent value; defined the canonical `dispatch_handoff` JSON schema (8-field table + worked example) in a new `## dispatch_handoff Schema` section; wired `dispatch.blocked` event emission (reason + action) in the Dispatch-blocked exit; relabeled the Takeover Pipeline Manifest as a gate manifest with a pointer to the Phase Dispatch table as the authoritative ordered phase sequence; corrected stale `§ 13 "Subagent Orchestration"` cross-reference in `skills/README.md` to `§ 14`; added never-th:orchestrator guard reinforcement line in `skills/setup/SKILL.md` managed block; added Suite 39 structural tests (13 assertions anchored via `_slice_section`). Fixes CWE-691 (infinite bounce), CWE-778 (missing security-relevant event), CWE-636 (type:null fail-open entrenchment note).

## [2.40.0] - 2026-05-30

### Added

- Attribution-scoped scope discipline for the reviewer agent (`## Scope Discipline` section in `agents/reviewer.md`): reading the full repo for impact is preserved; raising findings is restricted to code the PR introduced or caused to break (ripple-effect preserved). Pre-existing issues route to a non-blocking `## Fuera de alcance` section in `review_body` and never affect the review event.
- AI-authored PR review lens in `agents/reviewer.md` Phase 1: existence check (symbol not verifiable = CRITICAL), plausible-but-wrong (input that breaks each non-trivial function), and vacuous-test check (test that only mocks what it tests = CRITICAL). All three checks are attribution-scoped and use context7 for third-party symbol verification.
- context7 tools granted to the reviewer (`mcp__context7__resolve-library-id`, `mcp__context7__get-library-docs`), making the already-present `context7_consult` status line a real capability.
- Agent-level no-publish invariant in `agents/reviewer.md` (`## No-Publish Invariant`): the reviewer never calls any GitHub API write endpoint in any mode; it always returns a draft inline; the skill handles publishing after explicit operator approval. Reconciled the `reviewer.md:12/30/31` contradiction ("decide autonomously" = produce recommended verdict; "never finish silently" = always return a draft).
- Behavioral worktree verification step in `skills/review-pr/SKILL.md` (Step 1.6): trust-tier gate runs first — forks (`isCrossRepository: true`) are excluded from auto-run with a note; same-repo PRs run the repo's existing declared test/build suite against the head SHA; newly-red = IN SCOPE, pre-existing red = OUT OF SCOPE, green = confidence signal. Best-effort: degrades to skip when no runnable command or timeout.
- Attribution guard in `agents/reviewer-consolidator.md` before the any-CHANGES_REQUESTED verdict rule: discards/downgrades CRITICALs whose target the PR did not introduce or affect, with an attribution note.
- Explicit no-publish invariant sentence in `agents/ref-direct-modes.md § Review Mode`.
- Suite 38 (13 anchor-scoped checks) in `tests/test_agent_structure.py` asserting all guardrails structurally; self-referential guard registered in CLAUDE.md §11.

### Changed

- `agents/reviewer.md`: fixed broken pointer `gh-fallback.md § Policy` (dead reference) — repointed to `## Policy-aware review` and `.team-harness/review-policy.md` in the consumer repo.

## [2.39.3] - 2026-05-29

### Added

- `INTEGRATION.md`: a canonical end-to-end guide for the team-harness ↔ context-harness-mcp integration — the canonical `mcpServers` `memory` block (local/hosted/authenticated variants), the 16-tool server contract, end-to-end setup, KG content-policy pointer, and a troubleshooting section keyed to the `kg_write` reason codes from the write-integrity beacon.

## [2.39.2] - 2026-05-29

### Fixed

- Aligned the `/th:memory` skill to the real context-harness-mcp tool surface: renamed `create_entities`→`create_nodes` and removed a documented hard-delete-with-double-confirmation feature that called MCP delete tools the server never exposes (it deliberately exposes no delete on its unauthenticated public endpoint). Hard-delete is now documented as operator-only (Supabase Studio / direct SQL); reversible soft-delete via `mark_superseded` remains the skill's destructive default with confirmation. Suite 35 now scans `skills/**/*.md` (not just `agents/`) against the full 16-tool canonical set, catching this class repo-wide.

## [2.39.1] - 2026-05-29

### Changed

- Consolidated the write-time KG content-policy and dedup-gate contract (previously duplicated across agent prompts) into a single `agents/_shared/kg-write-policy.md` snippet referenced by the two KG-writing agents (orchestrator, delivery); documented best-effort session_id propagation; offloaded the §11 testing-conventions prose to `docs/testing.md` to restore CLAUDE.md headroom under the 40 KB cap. Suite 37 locks the snippet contract. No behavior change.

## [2.39.0] - 2026-05-29

### Added

- Write-Integrity Beacon: every KG write now emits a reason-coded `kg_write` event (`attempted`/`succeeded` counters + closed vocabulary `ok | skipped:mcp-down | skipped:malformed-call | skipped:policy-filtered`) at all three write sites (orchestrator Phase 6 + security-finding; delivery passive capture). `/trace` aggregates them into a one-line "KG writes: N attempted, M succeeded" rollup, so a silently-skipped KG write (the exact failure mode behind the 2.38.2 fix) can never again be invisible. Resilience is preserved — the beacon only records, never hard-fails. Suite 36 (11 anchor-scoped checks) locks the contract.

## [2.38.2] - 2026-05-29

### Fixed

- Aligned agent Knowledge-Graph MCP tool names to the context-harness-mcp contract: renamed `create_entities`→`create_nodes` across architect/orchestrator/qa/security/tester (13 sites) and removed 3 phantom `delete_*` frontmatter grants (the server exposes no delete tool — deletes are operator-SQL-only). These calls had been silently failing (best-effort skip) since the server-side rename, dropping team-memory writes in 5/6 agents. New Suite 35 contract test (subset + zero-bare-token) prevents recurrence; a CI workflow (.github/workflows/test.yml) now gates `tests/run-all.sh` on every PR.

## [2.38.1] - 2026-05-29

### Changed

- Renamed the "session-doc" terminology to "workspace doc" across agents, skills, and docs for consistency with the workspaces convention.

## [2.38.0] - 2026-05-29

### Added

- Enriched `plan-review` direct mode into a three-reviewer panel: `qa` (ratify-plan substance) → `security` (design-review, conditional on security-sensitivity) → `plan-reviewer` (shape + combined verdict, runs last). All findings fold in-place into one `01-plan.md` with zero parallel side-files; one consolidated `## Plan Review` section carries three bold-inline sub-verdicts (`**Substance (qa):**`, `**Security design-review (security):**`, `**Combined verdict:**`) plus a new fifth mode `design-review` in `security.md` that reviews the plan without code. Suite 34 (34 checks) asserts the full centralization contract structurally.

## [2.37.0] - 2026-05-29

### Added

- Selective mid-pipeline KG reads on error and security-finding writes: the orchestrator now performs KG `search_nodes` reads before re-dispatching a correcting agent at Phase 3.6 fail (Cases A/B/D — Case C excluded) and Phase 3.75 fail (build/lint error), passing prior-art to the correcting agent. Separately, Critical/High security findings are persisted to the KG (node types `error`/`pattern`) after the final Phase 3 verify pass, with content-filter + dedup gates. `implementer` and `acceptance-checker` gain a `kg_prior_art: hit:N applied:bool | n/a` status-block field. `security` gains a nested `{name, node_type, remediation_text}` form for `kg_save_candidates` (backward-compatible with bare strings). `delivery` Step 11.5 declares cross-dedup exclusion against `error`/`pattern` security nodes. Suite 33 (18 checks) asserts all nine acceptance criteria structurally.

- Neutral-register voice rule: `/th:setup` now writes a third managed block (`voice-rule`) to `~/.claude/CLAUDE.md`, and `/th:update` keeps it in sync alongside the existing two. The block mandates neutral, standard language and forbids country-specific idioms, regionalisms, and dialect slang in every response, in any language. Suite 18 asserts the block's presence and substance in `skills/setup/SKILL.md` and its sync wiring in `skills/update/SKILL.md`.

- Operator-declared `--fast` mode: the orchestrator now recognizes a literal `--fast` flag (operator-declared only — never auto-set) that runs a lightweight pipeline for very small changes (version bumps, one-line edits). It skips Design, plan review, STAGE-GATE-1, `qa`, and `security`; it keeps Specify, Implement, the `tester` suite no-regression check, Build Verification, STAGE-GATE-3 (the human push gate), and Delivery. Security still runs on security-sensitive paths (`auth`, `api`, `db`, `crypto`, `session`) regardless of `--fast`. The `orchestrator-dispatch-rule` managed block now advertises the fast path (alongside the existing Simple Mode and `[TIER: N]` declarations) so operators can discover it. Documented in `agents/orchestrator.md` and `agents/ref-special-flows.md § Fast Mode (--fast)`; covered by Suite 18 assertions.

- Session-scoped config override: operators can override `logs-mode`, `logs-path`, `logs-subfolder`, and `clickup.workspace_id` per chat session without modifying the persistent `~/.claude/.team-harness.json`. Precedence: session override > persistent config > built-in default. The resolved config is stored in `00-state.md § Current State` (never written to the persistent file). MCP URLs, API keys, and agent model/effort settings are explicitly excluded (those remain `/th:setup` territory). The ClickUp skill gains a `--workspace` flag for per-session workspace switching. `/recover` re-applies the session override from `00-state.md` when resuming a pipeline. Suite 32 contract tests cover all seven acceptance criteria.

- Output discipline: agents and skills now operate silently during execution and emit a single structured report only on completion or error (Silently On Success, Report Once On Error). Internal tool calls (config reads, file existence checks, verification steps) are no longer narrated to the operator. Observability is preserved via `operation.*` nested events in `00-execution-events.jsonl/md` (`operation.start` / `operation.end` / `operation.error`). Rolled out across `orchestrator`, `architect`, `implementer`, `tester`, `qa`, `security`, `delivery`, `init`, and skills `lint`, `memory`, `setup`, `status`, `trace`. `agents/_shared/output-template.md` provides the canonical output contract; `docs/observability.md` documents the `operation.*` schema. A `/th:lint` guardrail (Suite 31) enforces the contract on every new agent/skill commit.

### Fixed

- Takeover-protocol references in the managed `nested-dispatch-takeover` block are now plugin-cache-resolvable and prefix-correct. (A) A "Path & name resolution" note resolves the `docs/…` and `agents/…` repo-relative paths via `~/.claude/plugins/cache/team-harness-marketplace/th/<highest-version>/`, covering plugin-only installs without a repo clone. (B) The `dispatch_handoff` JSON field `next_dispatch.agent` is now canonically **prefixed** (`th:architect`) — use verbatim for `Task(subagent_type=…)` and strip the `th:` prefix only to derive the agent file path (`th:architect` → `agents/architect.md`). Four dispatch-templates aligned; 8 Suite 18 regression assertions added (989/989 green).
- Nested-dispatch takeover protocol now requires reading a **Takeover Pipeline Manifest** at the start of `docs/subagent-orchestration.md` before executing any stage. The manifest front-loads the complete ordered map of stages and gates (anti-skip), enforces a comply imperative ("skipping any stage or gate is a defect, not a shortcut"), and lazy-loads per-stage detail. The managed `nested-dispatch-takeover` block in `~/.claude/CLAUDE.md` carries the comply imperative inline. Stale session-doc names in steps 6-7 of the takeover protocol (`06-acceptance-check.md`, `05-delivery.md`, `02-task-list.md`) corrected to the current schema (`04-validation.md § Drift Analysis`, `00-state.md`, `01-plan.md § Task List`). Covered by 17 new Suite 18 assertions (911/911 green).

### Changed

- `README.md` Update section now leads with `/th:update` (the recommended command — refreshes catalog, downloads the new version, syncs managed blocks) followed by `/reload-plugins`. The previous two-step `/plugin marketplace update` + reload sequence was incorrect (catalog refresh does not download files); it is demoted to a manual-fallback note for troubleshooting only.

## [2.36.3] - 2026-05-28

### Changed

- `/th:update` output is now quiet-during-execution with a single polished final report. Added an "Output discipline" contract: the skill runs its steps without narrating between tool calls (the harness's own running-command indicator is the progress signal — a skill cannot render an animated progress bar and must not simulate one), and emits exactly one operator-facing message at the end. The final report is a titled, column-aligned status block (`th update — already current` / `— new version downloaded` / `— installed ahead of catalog`) in neutral declarative voice, no emoji, designed to read like a mature CLI tool.

## [2.36.2] - 2026-05-28

### Fixed

- `/th:update` now performs the **download** step that was missing. The update flow is three steps, not two: (1) `claude plugin marketplace update` refreshes the catalog metadata but does NOT download files; (2) `claude plugin update th@team-harness-marketplace` downloads the new version into the plugin cache; (3) `/reload-plugins` activates it. The skill previously did only (1) and told the operator to reload, so `/reload-plugins` had nothing new in cache and silently kept the old version. The skill now runs (1) and (2) via the `claude` CLI (both Bash-runnable) and the operator does (3). Removed the incorrect "`/plugin update th` is a no-op" claim — it is only a no-op when installed already equals the catalog's latest. Block sync now reads canonical blocks from the highest cached version (the just-downloaded one) so `~/.claude/CLAUDE.md` matches the version being activated.

## [2.36.1] - 2026-05-28

### Added

- `/th:update` now syncs the managed `~/.claude/CLAUDE.md` blocks (`orchestrator-dispatch-rule`, `nested-dispatch-takeover`) on every run, reading the canonical text from the running plugin version's `skills/setup/SKILL.md` and replacing in place between the markers (insert-if-missing, legacy-marker migration, timestamped backup, operator content outside the markers untouched). This closes the drift gap where managed blocks evolved between releases but only `/th:setup` refreshed them: `/th:update` is the repeatable update command and now owns the recurring block sync; `/th:setup` stays a one-time bootstrap and is never part of the update flow.

### Changed

- Realigned `tests/test_agent_structure.py` to the current `skills/<name>/SKILL.md` subdirectory layout (added a `skill_path()` resolver) and corrected ~28 assertions that drifted while the suite was silently crashing on the old flat `skills/status.md` path. Failures were triaged against current content: all were stale expectations (artifact `01-architecture.md`+`02-task-list.md` consolidated into `01-plan.md`; `/x` skill names namespaced to `/th:x`; takeover/install detail relocated to `docs/` and `cmd/install/{tui,workspaces}.go`; Phase 3.75 added to canonical set) or one regex bug (`/th:` namespace capture) — no real regressions. Suite now runs end-to-end: 888/888 structural + 22/22 frontmatter + policy-block all green.

### Removed

- Deleted the orphaned `cmd/legacy-skills/update/SKILL.md` (Go-installer inline-update skill). It was never embedded (`//go:embed` covers only `agents/ skills/ hooks/`) nor referenced anywhere; the Go installer is deprecated and plugin updates use `/th:update` + `/reload-plugins`.

## [2.36.0] - 2026-05-28

### Added

- New `/th:update` standalone skill: refreshes the `team-harness` plugin marketplace catalog (`claude plugin marketplace update`), compares the installed `th` version against the latest available, and reports the delta with the reload instruction. The skill cannot reload the running session — `/reload-plugins` remains operator-driven (a hard Claude Code limitation: `/plugin` and `/reload-plugins` are UI commands with no agent-callable tool). This populates the `/th:update` entry already listed in the skills README roster, replacing the deprecated Go-installer update path.

## [2.35.2] - 2026-05-28

### Removed

- Dropped the unused `team_id` field from `/th:clickup` config (schema + `setup` prompt). No sub-command read it, and in ClickUp's API v2 "team" is the legacy name for "workspace" — so it was redundant with `workspace_id`. Existing configs need no migration.

## [2.35.1] - 2026-05-28

### Fixed

- `/th:clickup` now stores its config in the `clickup` key of the shared plugin config `~/.claude/.team-harness.json` instead of a separate `~/.claude/clickup.json`. All read/write paths merge-preserve the existing keys (`logs-*`, `files` manifest, version metadata). Consolidates all Team Harness settings into one operator-private file.

### Changed

- Documented the single-config-file convention in `CLAUDE.md §5`: skills must not create their own `.json` config files in `~/.claude/`; settings belong under a namespaced key inside `~/.claude/.team-harness.json` (sole exception: Claude Code's native `~/.claude/settings.json`).

## [2.35.0] - 2026-05-28

### Added

- New `/th:clickup` skill with three sub-commands (`setup`, `tasks`, `task <id>`) and orchestrator conversational intent patterns (Step 6c) for ClickUp task ops (comment, status change, close, route-to-pipeline) routed directly to ClickUp MCP tools.
- Final Pipeline Sanity Check in orchestrator — after Phase 4 delivery returns `success`, verifies all expected artifacts (derived from `00-state.md § Agent Results`) are present and non-empty before proceeding to Phase 5. Failure appends a `pipeline.incomplete` event, sets `status: blocked-incomplete`, and escalates to the operator with the list of missing files; no retry (per-phase Artifact Verification Protocol already retried once per agent).
- New managed block `nested-dispatch-takeover` written to `~/.claude/CLAUDE.md` by `/th:setup`. The block tells top-level Claude how to auto-recover from a nested-context `dispatch_handoff` from any repo, not only from `team-harness`. Block content references `docs/subagent-orchestration.md` for the full 8-step protocol and notes the `~/.claude/agents/` red herring (plugin agents live under `~/.claude/plugins/cache/.../th/<ver>/agents/`).

### Changed

- Deprecated the Go installer (`bin/install.{sh,ps1,cmd}` + `cmd/install/`); the Claude Code plugin (`/plugin marketplace add valianx/team-harness` + `/plugin install th` + `/th:setup`) is now the canonical install path. Deprecation banners added to runtime (`cmd/install/main.go`) and script comments; binary remains functional for legacy/offline/CI/low-cost mode use cases. Documentation across `README.md`, `docs/`, `CLAUDE.md §3`, `agents/README.md`, `skills/README.md`, and `site/index.html` updated to reflect the canonical path. New `bin/README.md` documents the legacy bootstrap scripts.

### Fixed

- `/th:clickup setup` no longer asks the operator to type `default_status_filter` from scratch (which yielded a single status). It now informs the operator that `done` and `closed` are excluded by default, lets Enter keep that default, and accepts an optional comma-separated override parsed into an array.
- Namespace syntax in `site/index.html` (6 occurrences) and `assets/scaffolds/team-harness-rereview.yml` (1 occurrence): `@th-orchestrator` / `th-orchestrator` (hyphen) corrected to `@th:orchestrator` / `th:orchestrator` (colon) to match the plugin namespace.

## [2.32.0] - 2026-05-27

### Added

- Artifact Verification Protocol in orchestrator — verifies session-doc exists on disk after every agent dispatch, retry-once on missing, block on double failure
- Phase 3.75 — Build Verification step between acceptance gate and acceptance check, routes build/lint failures to implementer before delivery
- Artifact verification documentation for special flows (research, spike, hotfix, simple) in ref-special-flows.md
- Suite 29 in test_agent_structure.py with 9 assertions for pipeline enforcement improvements
- Pipeline integrity rule in operational-rules.md: artifact verification is mandatory after every agent dispatch

### Changed

- Phase 3.6 (Acceptance Check) is now mandatory — conditional skip table removed; only exception: hotfix + single-file fix
- Phase 4.5 (Internal Review) is now mandatory — conditional skip table removed; only exception: hotfix + single-file fix

## [2.31.0] - 2026-05-25

### Added

- Token usage tracking in execution events (`tokens`, `duration_ms` per phase, `total_tokens` at session end)
- Troubleshooting guide (`docs/troubleshooting.md`) for plugin install and config issues
- `/th:setup` writes orchestrator dispatch rule to `~/.claude/CLAUDE.md` with operator language detection
- `security_sensitive` and `frontend_scope` fields persisted in `00-state.md` (survive context compaction)

### Changed

- Renamed `agents/th-orchestrator.md` to `agents/orchestrator.md` — plugin namespace is now `th:orchestrator` (was `th:th-orchestrator`)
- Skills `status`, `trace`, `recover` now resolve workspace path from `.team-harness.json` logs-mode (obsidian support)
- Dispatch rule uses `th:orchestrator` namespace for plugin compatibility
- Plugin version bumped to force cache refresh after frontmatter fixes

### Fixed

- Skill YAML frontmatter: added `name` and `description` fields for plugin discovery (was showing 0 skills)
- Removed duplicate `name:` lines outside frontmatter caused by sed corruption
- Plugin install README uses `/reload-plugins` instead of `/plugin install` for updates

### Removed

- `/th:update` skill hidden from plugin (moved to `cmd/legacy-skills/`) — updates via `/plugin marketplace update`

## [2.30.0] - 2026-05-25

### Changed

- Renamed `agents/th-orchestrator.md` to `agents/orchestrator.md` — avoids double plugin namespace `th:th-orchestrator`, now invoked as `th:orchestrator`
- Updated all 67 files referencing the old agent name
- Plugin install is now the only documented install method in README
- Added update instructions to README (`/plugin marketplace update`)

### Removed

- `/th:update` skill hidden from plugin (moved to `cmd/legacy-skills/`) — plugin updates via `/plugin marketplace update` instead

## [2.29.0] - 2026-05-25

### Added
- Claude Code plugin format (`.claude-plugin/plugin.json`) with marketplace distribution
- `/th:setup` skill for interactive MCP and workspace configuration
- `.claude-plugin/hooks.json` for plugin-mode hook registration
- `.claude-plugin/marketplace.json` for custom marketplace distribution
- Migration guide (`docs/plugin-migration.md`) for existing installer users

### Changed
- All 30 flat skills restructured from `skills/*.md` to `skills/<name>/SKILL.md` directory format
- All internal skill references updated to `/th:skill-name` namespace
- Go installer updated to copy skill directories instead of flat files
- `/th:update` updated for directory-based skills with legacy orphan cleanup
- Skill counter in `summary.go` now checks `/skills/` path

### Removed
- Flat skill files (`skills/*.md`) — replaced by directory format (`skills/<name>/SKILL.md`)
- `.mcp.json` — MCP configuration handled by `/th:setup` instead of plugin userConfig

## [2.28.0] - 2026-05-25

### Added

- Merge/push guard in th-orchestrator — refuses to merge PRs or push until Phase 3 (Verify) and STAGE-GATE-3 are complete. Operator instructions like "merge them" do not override without explicit "skip verification" acknowledgment.
- Research Flow transition contract (ref-special-flows.md) — defines the mandatory reclassification path when operator chooses "implement" after a research pipeline. Forces re-entry at Phase 0b with full pipeline gates (STAGE-GATE-1, Phase 3, STAGE-GATE-3). Closes the contract gap that allowed research→implement to bypass all verification.

### Changed

- Reverted th-orchestrator to subagent dispatch mode. The inline execution mode (introduced to avoid a cosmetic boot probe message) weakened pipeline gate enforcement — stages were skipped because top-level Claude prioritized user requests over the orchestrator contract. The orchestrator now runs as `Agent(subagent_type='th-orchestrator')` where its contract is the system prompt.
- Simplified th-orchestrator boot sequence from ~140 lines to ~40. Silent on happy path — no boot acknowledgment line, no manifest read announcement. The dispatch probe and workspaces path resolution still run, but produce no visible output.
- Installer (`global_claude_md.go`) now writes a subagent dispatch rule instead of the inline execution rule. Migrates users from old `<!-- th-orchestrator-inline-rule -->` markers automatically.

### Removed

- `hooks/orchestrator-guard.sh` — the hook that blocked `Agent(subagent_type='th-orchestrator')` is no longer needed since the orchestrator now runs as a subagent by design.
- Orchestrator-guard entries from `hooks/config.json` (all 3 OS blocks).

## [2.27.0] - 2026-05-25

### Added

- Phase Transition Protocol in th-orchestrator — consolidates event append + state update + dispatch into an atomic 3-step sequence, preventing missed execution events.
- 9 structural assertions in Suite 20 (test_agent_structure.py) guarding the Phase Transition Protocol against regression.

## [2.26.0] - 2026-05-25

### Changed

- Renamed "session-docs" concept to "workspaces" across the entire codebase — agents, skills, installer, tests, and documentation. The workspace is the shared working directory where agents communicate and the operator reviews outcomes. Functionally identical; directory path changes from `session-docs/` to `workspaces/`.

## [2.25.0] - 2026-05-25

### Fixed

- Intake step ordering: operator language detection (Step 1c) now runs before session-docs creation (Step 1d), ensuring `00-state.md` is written with the correct language from the start.
- Added mandatory Step 1e (execution events file initialization) immediately after `00-state.md` creation, preventing missing observability traces.

### Changed

- Installer now deploys points 6-8 to the `~/.claude/CLAUDE.md` orchestrator block: mandatory session-docs, operator language propagation, and execution events at every phase transition.

## [2.24.0] - 2026-05-25

### Changed

- Execution events trace file uses `.md` format with YAML frontmatter and code-fenced JSONL in obsidian mode (`00-execution-events.md`); local mode unchanged (`.jsonl`). Skills `/trace` and `/status` detect both formats automatically.
- th-orchestrator now detects operator chat language at intake and propagates it to all dispatched agents via `operator_language` field, ensuring session-docs prose follows the operator's language.

## [2.23.0] - 2026-05-24

### Added

- **Hooks count in installer summary** (`cmd/install/summary.go`): `countInstalledAgentsAndSkills` renamed to `countInstalledAssets`, extended with a `hooks` return value and a `/hooks/` path-segment counter. Final message now reads "Installation completed successfully. X agents, Y skills, Z hooks installed."

### Fixed

- **`/th-update` displays wrong reinstall command on Windows** (`skills/th-update.md`): the "no update needed" block previously showed the Unix-only `curl | bash` command on all platforms. Replaced with platform-conditional prose: `irm https://valianx.github.io/team-harness/install.ps1 | iex` on Windows, `curl -fsSL https://valianx.github.io/team-harness/install.sh | bash` on macOS/Linux.
- **Installer final message ambiguous wording** (`cmd/install/summary.go`): "Installation complete." changed to "Installation completed successfully." for unambiguous success confirmation.

### Changed

- **th-orchestrator state template gains `docs_root`/`logs_mode` fields** (`agents/th-orchestrator.md`): both fields persisted in `00-state.md` at boot for recovery and path resolution. Phase Checklist section added as a guardrail against phase skipping. Phase Dispatch Reference table added for inline execution. Step 1c mandates early session-docs creation before any investigation. Substitution rule for session-docs paths documented.

## [2.22.0] - 2026-05-24

### Changed

- **Session-docs consolidated from 12 files to 7** — `01-architecture.md` + `02-task-list.md` merged into single `01-plan.md` (human-first: Review Summary → Architecture → Task List). `00-task-intake.md` eliminated (architect writes spec directly into plan). `01-plan-review.md` merged into `01-plan.md` § Plan Review. `06-acceptance-check.md` merged into `04-validation.md` § Drift Analysis. `05-delivery.md` merged into `00-state.md` § Delivery.
- **Execution log replaced with JSONL event trace** — `00-execution-log.md` (lossy markdown table) replaced by `00-execution-events.jsonl` with per-agent token counts, tool usage, duration, and MCP call tracking. Queryable via `jq` or `/trace`.
- **Agent status blocks now include `tools:` self-reporting** — all 17 agents report per-tool-type usage counts (`read:N write:N edit:N bash:N grep:N glob:N context7:N mcp_memory:N`) in their status blocks. The th-orchestrator combines this with Agent() harness metadata (tokens, duration) for JSONL events.
- **`context7_consult:` standardized** across all 17 agents that return status blocks.

## [2.21.0] - 2026-05-24

### Added

- **Charm huh TUI installer** (`cmd/install/tui.go`, `cmd/install/tui_styles.go`): replaces raw `bufio.Scanner` prompts with a polished `charm.land/huh/v2` multi-group form. Features: password-masked inputs for API keys and bearer tokens, radio-select fields for install mode and work-logs output, Keep/Change confirmation for existing values, JSON snippet paste detection with raw-reader fallback, progress spinner during file copy, and lipgloss brand-palette styling. Non-interactive (CI / env-var) paths are preserved unchanged. First third-party dependencies introduced: `charm.land/huh/v2` and its transitive dependencies (bubbletea v2, lipgloss v2, bubbles v2); binary size increases from ~4.5 MB to ~8-8.5 MB (under 20 MB soft cap).

### Fixed

- **Installer never modifies user logs config** (`cmd/install/session_docs.go`): once `logs-mode`/`logs-path`/`logs-subfolder` are set in the manifest, the installer always preserves them — the interactive Keep/Change menu is removed. To change logs config, edit `~/.claude/.team-harness.json` directly. First-time installs still prompt.

## [2.20.0] - 2026-05-24

### Added

- **Orchestrator nesting guard** (`hooks/orchestrator-guard.sh`, `hooks/config.json`): PreToolUse hook on the `Agent` tool that blocks `subagent_type=th-orchestrator` calls. Prevents the nesting problem where the orchestrator loses the Task tool at depth 1. All three platforms (Windows, macOS, Linux).
- **Global CLAUDE.md orchestrator rule** (`cmd/install/global_claude_md.go`): installer injects an idempotent "th-orchestrator inline execution" section into `~/.claude/CLAUDE.md`, instructing Claude Code to run the orchestrator at top level (depth 0) instead of spawning it as a subagent. Wrapped in HTML comment markers for safe updates across installs.
- **Installer "Global Config" section** (`cmd/install/main.go`): new install phase that writes system-wide rules to `~/.claude/CLAUDE.md` after file installation. Currently handles the orchestrator inline-execution rule.
- **Automatic hooks registration** (`cmd/install/settings_json.go`): installer merges hook entries from the embedded `hooks/config.json` directly into `~/.claude/settings.json`, eliminating the manual copy step. Merge is semantic: installer-owned matchers are overlaid, user-added matchers and non-hook settings are preserved. Summary no longer instructs users to manually copy hook config.

## [2.19.1] - 2026-05-24

### Fixed

- **`/th-update` destroys manifest config** (`skills/th-update.md`): Step 5b now uses read-modify-write to preserve all existing manifest fields (`logs-mode`, `logs-path`, `logs-subfolder`, etc.) instead of overwriting with `{"version":"..."}` only.
- **Installer `loadManifest()` ordering** (`cmd/install/main.go`): moved `loadManifest()` before interactive prompts so `promptLogsMode()` can read existing config from disk without being overwritten afterwards.
- **Boot sequence enforces manifest read** (`agents/th-orchestrator.md`): session-docs path resolution (`logs-mode`/`base_path`) is now part of the mandatory 3-step boot sequence (new Step 3) instead of a skippable Step 0. Boot acknowledgment line now prints detected `logs-mode` and `base_path` for immediate visibility.

## [2.19.0] - 2026-05-24

### Added

- **Dual-mode session-docs** (`agents/th-orchestrator.md`, 11 agent files, `cmd/install/session_docs.go`): pipeline session-docs can now output to a configured Obsidian vault with YAML frontmatter metadata. Configured via `logs-mode` in `.team-harness.json`. Default: local (current behavior). Agents are mode-unaware — the th-orchestrator resolves the path once and passes it. Session-doc folders now include a date prefix (`{YYYY-MM-DD}_{feature-name}/`) in both modes. Installer gains a new `Work-logs output [l/o]` prompt with env var support (`LOGS_MODE`, `LOGS_PATH`).
- **Human-first document format** (11 agent files): all session-doc files now use a two-section layout — `## Review Summary` for human reviewers (decisions, risks, trade-offs with Obsidian callouts) followed by `## Technical Detail` for agent consumption.
- **Obsidian skills** (`skills/obsidian-markdown/`, `skills/obsidian-bases/`, `skills/json-canvas/`, `skills/obsidian-cli/`): four standalone complex skills for working with Obsidian vaults. Based on [kepano/obsidian-skills](https://github.com/kepano/obsidian-skills), adapted for the team-harness skill format. Per-machine vault configuration at `~/.claude/config/obsidian-vaults.json`.

## [2.18.1] - 2026-05-23

### Fixed

- **Duplicate "Install Mode" header** (`cmd/install/prompts.go`): removed the internal header from `promptInstallMode()` — `sectionHeader("Install Mode")` in main.go already provides it.
- **Terminal closes after install** (`bin/install.ps1`): replaced `exit $proc.ExitCode` with `$LASTEXITCODE` assignment so the terminal stays open after `irm | iex` installs.

## [2.18.0] - 2026-05-23

### Added

- **Installer visual improvements** (`cmd/install/banner.go`, `main.go`, `summary.go`): box-drawing section headers with ANSI colors, colored value/label/warning helpers. Key values (URLs, paths, counts) highlighted in green; labels in purple; warnings in orange. Sections visually separated for readability on small terminal fonts.
- **`/th-update --force` flag** (`skills/th-update.md`): bypasses the version check and downloads regardless of installed version.
- **`/th-update` manifest update** (`skills/th-update.md`): Step 5b writes the installed version to the manifest after copy so the next invocation detects "already up-to-date" correctly.

### Changed

- **Manifest renamed** (`cmd/install/manifest.go`): `.claude-dev-team-manifest.json` → `.team-harness.json`. Migration: the installer reads the legacy file if the new one doesn't exist, then deletes the legacy file.

### Fixed

- **Paste crash at Keep/Change prompts** (`cmd/install/util.go`, `context7.go`): pasting a URL or multi-character content at a single-letter prompt (Keep/Change, Install mode) no longer crashes the installer with `os.Exit(1)`. Instead it warns "Pasted content ignored" and re-prompts, consuming one retry attempt from the 3-attempt budget.

## [2.17.1] - 2026-05-23

### Fixed

- **`/th-update` version check** (`skills/th-update.md`): the skill now compares the latest release tag against the installed version from the manifest before downloading. If versions match, prints "up to date" and exits immediately — no download, no extract, no copy. Previously it always downloaded and replaced all files regardless of version.

## [2.17.0] - 2026-05-23

### Added

- **UX Reviewer agent** (`agents/ux-reviewer.md`): Opus/high agent for UI/UX review on frontend tasks. Auto-dispatched when `frontend-scope: true`. Participates in Stage 1 (enrich mode — adds accessibility, responsiveness, interaction states, component reuse AC) and Stage 3 (validate mode — checks WCAG compliance, component duplication, frontend pattern consistency in parallel with tester/qa/security). Only critical findings (WCAG A violations) block delivery; all other findings are recommendations.
- **`frontend-scope` classification** in th-orchestrator Phase 0a Step 7: auto-detected via file paths (`components/`, `pages/`, `*.tsx`, `*.vue`, CSS) and UI/UX keywords (`button`, `form`, `modal`, `responsive`, `accessibility`). Same pattern as `security-sensitive`.

## [2.16.1] - 2026-05-23

### Changed

- **Slim Voice blocks** (`agents/*.md`): replaced the 24-line Voice block in 18 non-orchestrator agents with a 3-line summary. The th-orchestrator keeps the full block as the only agent that communicates with the operator. Saves ~392 lines of duplicated context, reducing token consumption per agent dispatch.

## [2.16.0] - 2026-05-23

### Added

- **Documentation pipeline** (`type: docs`): new pipeline flow routed through the th-orchestrator. Architect researches a topic → documenter writes diagram-first Obsidian documentation → diagram agents create Excalidraw/Canvas visuals → QA validates coverage → DOC-GATE human checkpoint. Supports multi-topic parallel dispatch and `--lang` for non-English output.
- **Documenter agent** (`agents/documenter.md`): Opus/high agent that transforms `00-research.md` into structured Obsidian vault pages with mandatory Mermaid diagrams per page, wikilinks, callouts, and frontmatter. Writes a `02-documentation.md` manifest flagging pages that need Excalidraw or Canvas diagrams.
- **`/docs` skill** (`skills/docs.md`): entry point for the documentation pipeline with `--lang`, `--folder`, and `--vault` flags.
- **`--vault` flag on diagram skills** (`skills/diagram.md`, `skills/d2-diagram.md`, `skills/likec4-diagram.md`): writes diagram output to an Obsidian vault instead of session-docs. Reads `~/.claude/config/obsidian-vaults.json` for vault path. Also supports `--folder` for subfolder targeting.
- **§7 Document Hygiene** in init template: establishes the "lean CLAUDE.md + rich docs/" convention from project creation. Includes 40 KB file size cap (§7.1), max 10 entries per memory section (§7.2), CLAUDE.md vs docs/ content boundary (§7.3), and docs/ structure reference (§7.4). Init upgrade-path detects and inserts §7 on existing projects.
- **Obsidian skills** (`skills/obsidian-markdown/`, `skills/obsidian-bases/`, `skills/json-canvas/`, `skills/obsidian-cli/`): four standalone complex skills for working with Obsidian vaults.

### Changed

- **Delivery agent auto-offload** (`agents/delivery.md`): Step 5 now checks CLAUDE.md file size after every update. If it exceeds 35 KB, the largest memory section is offloaded to `docs/` automatically. Consolidation threshold lowered from 15 to 8 entries, max from 15 to 10.
- **CLAUDE.md reduced from 48 KB to 37 KB**: extracted §7.3-7.6 (language rules, content boundary, contributor checklist) to `docs/voice-guide.md` and §14 takeover protocol to `docs/subagent-orchestration.md`. Core rules remain inline; detailed reference tables are now pointers to docs/.
- **Init upgrade-path** (`agents/init.md`): now detects and inserts both §6 (Mandatory Working Agreements) and §7 (Document Hygiene) on existing projects.

## [2.15.1] - 2026-05-23

### Changed

- **`docs/pipelines.md` gains Quick reference table** — operators now see the full pipeline list, invocation phrasing, and one-line descriptions in a single section at the top of the doc. Detailed per-pipeline sections remain unchanged below the quick reference.

## [2.15.0] - 2026-05-22

### Changed

- **`/review-pr` skill enriched** (`skills/review-pr.md`, `agents/{reviewer,qa,security,reviewer-consolidator}.md`, `docs/pipelines.md`): the PR review pipeline now creates a temporary git worktree at the PR's head SHA so review agents read files matching what they're reviewing (closes the gap where reviewer read files from `main` while reviewing a refactor PR on `feat/x`). Tier-aware multi-agent dispatch: Tier 3+ PRs run reviewer + qa (if AC found) + security in parallel; lower tiers run reviewer only. New explicit decision menu replaces the autonomous approve/request-changes default: operator chooses `approve / request changes / comment only / defer / cancel`. `comment only` posts the review body without approval state (uses GitHub's `COMMENT` event). Worktree cleanup is trap-style — fires even on early exit. Existing prior-review handling, atomic submission, and Spanish output rules preserved.

## [2.14.0] - 2026-05-23

### Changed

- **Installers always overwrite agents/skills/hooks** (`cmd/install/`): removed the conflict-detection logic that previously refused to overwrite files modified manually in `~/.claude/`. The `--force` flag becomes a no-op for file installation (preserved for backward compatibility with scripts and the `/th-update` skill). Rationale: agent/skill/hook bytes are canonical from the repo; direct edits to `~/.claude/agents/*.md` are not a supported customization path. Operators wanting custom behavior should fork the repo. This matches `/th-update`'s "sync to released bytes" semantic and eliminates the recurring `conflicts: N` friction from the `curl | bash` / `irm | iex` bootstrap one-liners. Operator-specific identity (Memory MCP URL/bearer, context7 API key) keeps its existing Keep/Change menu — only embedded-file overwrites are unconditional now.

## [2.13.1] - 2026-05-22

### Fixed

- **Installer paste-detection false positive on Linux/macOS `curl | bash`** (`cmd/install/context7.go` `promptMenu`, `cmd/install/util.go` `promptMenuWith`, `bin/install.sh`): when invoked via `curl ... | bash`, the installer triggered `Error: pasted multi-character or structured content at a single-letter prompt` even though the operator didn't paste anything. Root cause: bash reads `install.sh` line-by-line from the curl pipe; when bash spawns the installer `.exe`, the `.exe` inherits the same stdin pipe, which still contains the subsequent line `exit $?\n` that bash hasn't consumed yet. The `.exe`'s first menu prompt reads that leftover content and treats it as operator paste. Fixed at two layers: (1) `promptMenu` / `promptMenuWith` now use `openInteractiveInput()` (same pattern as other prompts), falling back to `/dev/tty` when stdin isn't a TTY; (2) `install.sh` explicitly redirects the `.exe`'s stdin from `/dev/tty` when available, preventing the leak at the source. Windows `install.ps1` unaffected — PowerShell does not have the line-by-line stdin pipe semantic.

## [2.13.0] - 2026-05-23

### Added

- **Tier 0 — Trivial/Cosmetic** added to the bug-fix pipeline tier system. Skips session-docs creation entirely; only the implementer + tester suite-no-regress run. Auto-classifies when all of: single file, ≤5 lines, comments/whitespace/docs only, no test paths, no system-level files. Auto-promotes to Tier 1+ if any rule breaks. Closes the ceremony-floor observation from the v2.10.0 dogfood: Tier 1 still required session-docs creation for 1-line typo fixes, which felt over-engineered. Tier 0 is the genuinely-lite path.
- `docs/decisions/gh-fallback-pattern.md`: permanent decision log capturing the 20 architect design questions (Q-1 through Q-20) for the gh-fallback graceful degradation pattern, with the operator decisions and rationale. The original architect design lives in gitignored `session-docs/`; this committed reference preserves the design intent for future contributors. Q-18 (cost-warning UI for multi-reviewer) is documented as the only operator override of architect defaults.

### Changed

- **README version badge auto-syncs with latest release** (`README.md`): replaced the hardcoded shields.io static badge (`version-2.12.0-blue.svg`) with a dynamic shields.io badge that reads the GitHub Releases API (`/github/v/release/valianx/team-harness`). The badge now reflects the latest published release without any manual update at release time. Together with the existing `pages.yml` version substitution in `site/index.html`, both surfaces (README and landing page) stay in sync with the released version by construction — no release-time sync logic required.

## [2.12.1] - 2026-05-23

### Changed

- **GitHub Actions JavaScript runtime forced to Node.js 24** (`.github/workflows/release.yml`, `.github/workflows/pages.yml`): added `FORCE_JAVASCRIPT_ACTIONS_TO_NODE24: true` as a job-level env var across both workflows. GitHub flips the default from Node 20 to Node 24 on 2026-06-02; this opt-in eliminates the deprecation warning that has appeared in every release run since v2.9.0 and surfaces any Node 24 incompatibilities before the forced cutover. JavaScript Actions (`actions/checkout`, `actions/setup-go`, `actions/configure-pages`, `actions/upload-pages-artifact`, `actions/deploy-pages`, `actions/upload-artifact`) now run on Node 24 immediately. The exact patch version (24.x.x) is provided by the runner image — for ubuntu-latest, this currently maps to Node 24.16.0 series. team-harness binaries are Go and unaffected.

## [2.12.0] - 2026-05-22

### Added

- **`docs/pipelines.md`** (new): reference document covering all 8+ pipelines — feature pipeline (all phases, STAGE-GATE-1/2/3, Constraint Reconciliation, Internal Review), bug-fix pipeline (type: fix, 4-tier classification with keyword signals / path-pattern signals / operator overrides, auto-escalation, tier_promote), hotfix sub-flow, refactor flow, security-sensitive flow, database changes flow, test pipeline, research/spike flow, plan flow, acceptance gate (Phase 3.5) semantics, gh-fallback graceful degradation (Tier A/B/D), and multi-reviewer flow.

### Changed

- **`README.md` simplified to minimal landing page**: install one-liner (sh/ps1/cmd), quickstart `@th-orchestrator` examples, requirements summary, and a links table pointing to `docs/`. Detail-heavy sections (pipeline phases, agent lists, STAGE-GATE explanations, INSTALL_MODE matrix, skill counts) removed from README and now live in `docs/pipelines.md`, `docs/install.md`, `docs/how-it-works.md`, or `agents/README.md`.
- **`docs/how-it-works.md` updated**: agents/skills list expanded to include `reviewer-consolidator`, `/background`, and the `PreToolUse` policy gate description. Cross-reference section added pointing to `docs/pipelines.md` for full pipeline detail.

### Fixed

- **12 README-drift test failures resolved** (`tests/test_agent_structure.py`):
  - *Removed* (brittle assertions): skill count (29) and agent count (17) — exact counts fail on every release; the invariant that every shipped skill/agent exists is covered by Suite 1 and Suite 19.
  - *Moved to `docs/how-it-works.md`*: `/background` mention; PreToolUse policy gate surface.
  - *Moved to `docs/pipelines.md`*: Constraint Reconciliation; Internal Review; STAGE-GATE-1; STAGE-GATE-2; STAGE-GATE-3.
  - *Moved to `docs/install.md`*: no-default-URL positive statement; INSTALL_MODE env var reference; `agents/README.md#low-cost-mode` link.

## [2.11.1] - 2026-05-23

### Changed

- **Orchestrator nested-context limitation documented** (`CLAUDE.md` §14, `agents/th-orchestrator.md`, `docs/install.md`): when `th-orchestrator` is dispatched from a nested subagent context (e.g., from another agent, chained orchestrator dispatch), the `Task` tool is stripped by the Claude Code harness as an anti-recursion safety. The orchestrator cannot dispatch specialist agents and emits a `dispatch_handoff` directive to top-level Claude. The handoff format now leads with a human-readable summary; the JSON block follows as supporting detail. Documentation surfaces the constraint visibly, lists correct invocation patterns, and identifies the anti-pattern that triggers the handoff.

### Fixed

- **README.md missing plan-reviewer mention** (`README.md`): the structural test in `tests/test_agent_structure.py` asserts that the top-level README surfaces every pipeline agent for discoverability. The `plan-reviewer` agent was added in v2.9.0 (bug-fix pipeline Rules 7+8) but never propagated to the README. Added a brief mention in the agents section. Closes the README-drift assertion for plan-reviewer.

## [2.11.0] - 2026-05-22

### Changed

- **Windows installer manifest embedded** (`cmd/install/manifest.xml` + `goversioninfo`): the installer binary now ships with an `asInvoker` execution-level manifest declaring that it does not require elevation. Windows' installer-detection heuristic (which forces UAC on executables whose filename contains `install`, `setup`, `update`, or `patch`) no longer triggers, regardless of filename. The v2.9.4 filename-rename workaround in `install.ps1` is preserved as defense-in-depth — both protections layered are stronger than either alone.

## [2.10.2] - 2026-05-22

### Fixed

- **`release.yml` missing `actions: write` permission** (`.github/workflows/release.yml`): the v2.10.1 "Trigger pages publish" step failed with `HTTP 403: Resource not accessible by integration` because the job's `permissions` block only declared `contents: write`. The `workflow_dispatch` API endpoint requires `actions: write` on `GITHUB_TOKEN` — added to the `permissions` block. Without this scope, the `gh workflow run pages.yml` call is rejected at the API layer regardless of the `workflow_dispatch` event exception to anti-loop chaining.

## [2.10.1] - 2026-05-22

### Fixed

- **`pages.yml` not auto-triggered on release publish** (`.github/workflows/release.yml`): every release from v2.9.0 through v2.10.0 required a manual `gh workflow run pages.yml` to publish the updated landing page. Root cause: GitHub blocks workflow-on-workflow events initiated with `GITHUB_TOKEN` (anti-loop security feature), so the `release: published` event from `gh release create` did not chain to `pages.yml`. Added an explicit `gh workflow run pages.yml --ref main` step at the end of `release.yml` — `workflow_dispatch` is one of the documented exceptions that chains even via `GITHUB_TOKEN`. No new secrets required.

## [2.10.0] - 2026-05-22

### Added

- `agents/_shared/gh-fallback.md`: single source-of-truth fallback patterns for graceful degradation when the `gh` CLI is unavailable. Covers Tier A (read via curl), Tier B (write via curl or operator paste), Tier D (project board skip), detection probe, origin parser, `blocked-manual-push` status, and operator-facing copy templates. Part of the gh-fallback graceful degradation track (v2.10.0).
- `assets.go` now uses `//go:embed all:agents skills hooks` so the new `agents/_shared/` subdirectory is included in the installer binary (Go embed excludes `_`-prefixed directories by default).
- `cmd/install/main.go` `installAgents` now recurses into agent subdirectories, installing `agents/_shared/` to `~/.claude/agents/_shared/` alongside the flat agent files.
- `tests/test_agent_structure.py` Suite 27: structural checks for the shared gh-fallback snippet (file existence, required sections, detection probe, tier documentation, `blocked-manual-push`, assets.go embed directive).

### Changed

- Installer `requireCLI("gh", …)` downgraded to `warnCLI("gh", …)`: missing `gh` now prints a one-line recommendation and continues rather than hard-exiting. Skills `/issue`, `/deliver`, and `/review-pr` fall back to manual paths when `gh` is unavailable. New `warnCLI` function added to `cmd/install/util.go`.
- `agents/delivery.md` Steps 2, 3.2, 11.0–11.3 updated with Tier A/B/D fallback cross-references to `agents/_shared/gh-fallback.md`. Step 11 no longer skips PR creation when `has_gh=false`; uses curl fallback or `blocked-manual-push` escape hatch instead. Return Protocol adds `blocked-manual-push` as a valid status value with structured operator-facing fields.
- `agents/th-orchestrator.md` Phase 0a Step 5, Phase 0b Step 4, Phase 5 Steps 1-2 updated with Tier B/D fallback cross-references. Delivery gate gains `blocked-manual-push` handling with operator pause/resume protocol.
- `skills/{issue,plan,design,define-ac,audit}.md` Mode 1 `gh issue view` updated with Tier A fallback cross-references. Error handling describes graceful degradation rather than hard failure.
- `skills/review-pr.md` Phase 1 Steps 2-3, Phase 3 Steps 12/12a-12c/13 updated with Tier A/B fallback cross-references. Atomic PR review submission preserved across `gh` and curl paths.
- `agents/ref-special-flows.md` Spike Flow Step 8 and Plan Flow Step 6 updated with Tier B fallback cross-references. Existing local-file fallback retained as final escape hatch.
- `CLAUDE.md` §1: `gh` moved from required to recommended with fallback contract described. §3: embed directive updated to `all:agents`. §14: `blocked-manual-push` protocol documented.
- `docs/install.md` Requirements: `gh` moved to recommended section with curl/paste fallback noted.
- `site/index.html` Requirements: `gh` labelled recommended with fallback note.
- `agents/README.md` roster: `agents/_shared/` cross-cutting snippet documented.
- `docs/contributing.md`: smoke-test paragraph for gh-fallback paths added.
- `assets/scaffolds/team-harness-rereview.yml`: GitHub Actions re-review reminder workflow template. Triggers on `pull_request.synchronize`, posts a comment when reviews go stale. Scaffolded by `/init --scaffold-rereview-workflow`.
- `agents/init.md` Phase 4.5 `--scaffold-rereview-workflow` scaffold behaviour. `skills/init.md` updated to parse and propagate the flag.
- `docs/knowledge.md` pattern entries for gh-fallback and re-review scaffold. `docs/install.md` Optional scaffolds section.
- `assets/scaffolds/review-policy.md`: starter policy template for `/init --scaffold-review-policy`. Hybrid YAML frontmatter + markdown body. `schema_version: 1`, `focus_overrides` map, example rules.
- `agents/reviewer.md`: Focus modes section (`general`/`security`/`architecture`/`style`); Policy-aware review section (`Has Policy` field, `## Violaciones de política` body section, de-dup rule, policy criticals non-overridable).
- `skills/review-pr.md` Step 1.5 loads `.team-harness/review-policy.md`. Phase 2 payload gains `Has Policy:` and `Review Policy:` fields. `agents/ref-direct-modes.md` Review Mode Step 2 passes the policy fields to the reviewer.
- `agents/init.md` Phase 4.5 `--scaffold-review-policy` behaviour. `skills/init.md` parses and propagates both scaffold flags.
- `agents/reviewer-consolidator.md` (new): merges 2-3 focused review drafts into one unified PR review. De-dup, contradiction surfacing, strict verdict, Spanish output per §7.3.
- `agents/README.md` roster and low-cost matrix updated to 18 agents. `cmd/install/modes.go` and tests updated.
- `skills/review-pr.md` gains `--multi` / `--reviewers <focuses>` flags; auto-suggest (>1500 lines OR >8 files → one info line, no cost warning); parallel focused reviewer dispatch; consolidation step; re-review continuity; Step 15.1 full focus-draft cleanup. No cost-warning UI per operator override Q-18.
- `agents/ref-direct-modes.md` Review Mode gains `Mode: review-consolidate` routing and Step 2d (Consolidation).

### Fixed

- **Installer terminal closes on Mac/Linux after install** (`bin/install.sh`): replaced `exec` with subprocess invocation to preserve exit code; no "Press Enter to close" prompt. The installer exits cleanly with the installer's exit code. Operators who want to review the install summary can scroll up in their terminal; the terminal itself stays open (or closes) per the terminal's own behavior, not the script's.
- **Installer silently preserves existing config on `curl | bash`** (`cmd/install/prompts.go`, `cmd/install/context7.go`): the Keep/Change menu for existing Memory MCP URL and context7 API key was skipped when stdin was piped (curl | bash case), even though `/dev/tty` was available for interactive input. Added `hasInteractiveInput()` helper that considers either stdin TTY or `/dev/tty` as interactive, and switched the relevant gates to use it. Operators running `curl | bash` with existing valid config now get the Keep/Change menu and can edit their settings. True non-interactive contexts (CI) still preserve silently.
- **Change always goes to interactive prompt** (`cmd/install/prompts.go`, `cmd/install/context7.go`): when the operator explicitly picks Change at the Keep/Change menu for Memory MCP URL or context7 API key, the installer now opens an interactive TTY input directly instead of falling through to the env var check. The env var (`MEMORY_MCP_URL`, `CONTEXT7_API_KEY`) is only used on initial installs or non-interactive re-installs — never as a silent override when the operator asked to change the value interactively.

## [2.9.4] - 2026-05-22

### Fixed

- **Installer UAC elevation triggered by filename heuristic** (`bin/install.ps1`): v2.9.3 still hit `The requested operation requires elevation` because Windows applies an "installer detection" heuristic to executables whose filename contains `install`, `setup`, `update`, or `patch` — and silently forces UAC even when launched via `CreateProcess` with `UseShellExecute=$false`. The downloaded `.exe` is now saved as `th-bootstrap.exe` (neutral name) to bypass the heuristic, plus `Unblock-File` strips the Mark-of-the-Web Zone Identifier as a belt-and-suspenders measure. Proper long-term fix is to embed an `asInvoker` execution-level manifest in the Go binary (via `goversioninfo` / `.syso`) — deferred to a future PR.

## [2.9.3] - 2026-05-22

### Fixed

- **Installer UAC error on Windows PowerShell** (`bin/install.ps1`): the v2.9.2 fix used `Start-Process -NoNewWindow -Wait -PassThru` which triggers UAC elevation prompts when the working directory is protected (e.g., `C:\Windows\System32`) or when the downloaded `.exe` carries Mark-of-the-Web. Operators saw `Start-Process: This command cannot be run due to the error: The requested operation requires elevation.` even on standard user accounts. Replaced with direct `[System.Diagnostics.ProcessStartInfo]` invocation with `UseShellExecute = $false`, which bypasses ShellExecuteEx (no UAC mediation) and inherits the parent console naturally (no stream redirection). Cross-compatible with PowerShell 5.1 and 7.x.

## [2.9.2] - 2026-05-22

### Fixed

- **Installer UX on Windows PowerShell** (`bin/install.ps1`): bootstrap now uses `Start-Process -NoNewWindow -Wait -PassThru` instead of `& $InstallerPath @args`, forcing the installer `.exe` to inherit the parent PowerShell console. Previously, running `irm install.ps1 | iex` spawned a separate cmd window because PowerShell's pipeline context with `iex` triggered Windows console reallocation; that window closed on exit, hiding errors and prompts. The new invocation keeps all output in the operator's session.
- **Installer prompt validation** (`cmd/install/context7.go` `promptMenu`, `cmd/install/util.go` `promptMenuWith`): single-letter menu prompts (Keep/Change, install mode `s/l`) no longer silently coerce invalid input to the default value. Single invalid character → re-prompt with an explicit error listing valid options (up to 3 attempts). Multi-character or structured paste (JSON, URL) at a y/n prompt → exit immediately with a clear "you pasted at the wrong prompt" error, preventing scanner-buffer leak into subsequent prompts. Closes the silent-failure path where the operator pasted the MCP URL snippet at the Keep/Change prompt and saw the URL not update.

## [2.9.1] - 2026-05-22

### Fixed

- Installer (`curl | bash` on Unix/macOS) now prompts interactively even when stdin is the curl pipe, by opening `/dev/tty` directly. Previous behavior required setting `MEMORY_MCP_URL` (and other env vars) as a precondition, blocking first-install and legacy-migration UX. The `/dev/tty` fallback follows the established pattern used by rustup, oh-my-zsh, and nvm. CI scripts that intentionally run non-interactive (no controlling terminal) continue to require env vars; behavior unchanged for that case. Windows behavior unchanged (no `/dev/tty` to fall back to).

## [2.9.0] - 2026-05-22

### Added

- **Bug-fix Pipeline**: dedicated flow for `type: fix` and `type: hotfix` that produces the full session-docs artifact set (same backbone as feature flow), with new artifacts `01-root-cause.md` (architect's focused root-cause analysis, 1pg max) and `02-regression-test.md` (tester's failing test authored BEFORE implementer runs). plan-reviewer gains Rules 7 + 8 for regression-test gating. Implementer enforces scope discipline (zero tangential refactors). Type-classified by intent triggers from v2.8.0; operator-facing surface is unchanged (no new slash command — `/hotfix` deferred to v2). Pipelines are **tier-classified (1-4)** based on bug content keywords, impacted file paths, and operator override. Tier 1 (docs/trivial) skips the architect and conditionally skips the pre-fix regression test when no behavior change (touched paths limited to `*.md` / `LICENSE` / `CHANGELOG*` / comments / non-functional strings, no `*.test.*` paths, no `[regression-test: required]` declaration); Tier 2 (light) uses inline root-cause + tester + qa; Tier 3 (standard, default) is the full pipeline + security; Tier 4 (critical/security) adds mandatory memory prior-art query (`mcp__memory__search_nodes`) and extended security analysis (adjacent-code surface beyond the diff). Auto-escalation favors high-tier signals: any fix touching a security-sensitive path (`auth/**`, `middleware/**`, `api/**`, `db/**`, `security/**`, `crypto/**`, `session/**`) lands at Tier 3+ regardless of operator hint. Architect can re-tier mid-flow via `tier_promote` + `tier_promote_rationale` with operator confirmation (same protocol as `type_reclassify`). Operator can override via `[TIER: N]`, `[regression-test: required]`, or `[security: required]` markers. The "security runs always for bugs" rule from the initial PR #50 design is preserved for Tier 3+; Tier 1 / Tier 2 fixes skip security because the auto-escalation rule guarantees sensitive paths always land at Tier 3+ at classification time.

### Fixed

- GitHub Pages landing version had drifted from `v2.3.0` across releases v2.4.0 through v2.8.0 because the version was hardcoded in `site/index.html` and not bumped at release time. The `pages.yml` workflow now extracts the version from `cmd/install/main.go` and substitutes a `{{VERSION}}` placeholder into the published landing at every publish event. The page is now self-correcting on every release; no manual bump required.

## [2.8.0] - 2026-05-22

### Changed

- th-orchestrator intent table extended with Spanish bug-fix triggers (`solucionar`, `arreglar`, `corregir`, `fixear`, `debuguear`, `regresión`, `error`) and common Spanish imperative phrasings (`corrija un bug`, `haga un fix`, `haga un hotfix`, `corregir error`). Closes a routing gap where Spanish bug-fix requests fell through to `unclear` instead of the full pipeline. PR-1 of the bug-fix pipeline design (`session-docs/bug-fix-flow/01-architecture.md`).

## [2.7.0] - 2026-05-22

### Changed

- Voice contract baked into every agent and standalone skill prompt so the formal-neutral voice rule (CLAUDE.md §7.1) is enforced regardless of which project the operator invokes the agent from. Closes a gap where agents installed via `/th-update` would drift to casual voice when used outside the team-harness repo because the project-local CLAUDE.md was not in scope. CLAUDE.md §7.1 also gains an explicit universal-scope clause covering chat replies, memory writes, and self-corrections.

## [2.6.0] - 2026-05-22

### Changed

- **Breaking change:** orchestrator agent renamed to `th-orchestrator` to cluster operator-facing surfaces under the `@th` autocomplete prefix. Existing installs will have a stale `~/.claude/agents/orchestrator.md` after `/th-update`; the skill removes it automatically (one-shot legacy cleanup). Operators must use `@th-orchestrator <task>` instead of `@orchestrator <task>` from this release forward.

## [2.5.1] - 2026-05-22

### Changed

- `/th-update` no longer requires the `gh` CLI. Tag resolution and tarball download both use `curl` directly, matching the bootstrap install path's "just needs curl" surface. `gh` remains a repo-wide requirement for `/issue`, `/deliver`, `/review-pr`.

## [2.5.0] - 2026-05-22

### Changed

- `/th-update` rewritten to run inline in the agent (no Go installer launch). Resolves output-capture failure on Windows where the spawned installer console was unreadable; removes installer overhead (TTY prompts, MCP re-registration, "Press Enter to exit") that's irrelevant on update. The skill now downloads the release source tarball via `gh release download --archive=tar.gz`, extracts it, and copies files into `~/.claude/` using the documented mapping. Bootstrap install path (`install.sh` / `install.ps1` / `install.cmd` one-liners) is unchanged.

## [2.4.1] - 2026-05-22

### Changed

- `/th-update` now always overwrites every team-harness file under `~/.claude/` — the `--force` flag is removed from the operator surface and always passed to the installer internally. The skill's purpose is "sync to released bytes," so conflict gating was friction rather than safety. Operators who customize agents should fork the repo or contribute upstream — local hand-edits to `~/.claude/agents/*.md` are out of scope.

## [2.4.0] - 2026-05-22

### Added

- New `/th-update` skill: re-runs the installer to pull the latest agents/skills/hooks; reminds operator to restart Claude Code.
- **GitHub Pages landing page overhaul**: new `site/index.html` with dark-indigo design replacing the minimal heredoc-built page in `.github/workflows/pages.yml`. Post-deploy smoke probe extended to also verify the `/` root.

### Changed

- Aligned operator-facing surfaces (agents, skills, installer, docs) to the voice and language guide (formal-neutral voice, dev-natural vocabulary, English-only with documented security/reviewer exception). Codified the guide as `## 7. Voice and Language Guide` in CLAUDE.md. Added test Suite 25 to enforce the rules at CI time.

### Added

- **Orchestrator stage-end notifications: 4 native OS toasts per pipeline** (after Stage 1 Analysis, Stage 2 Implementation batch, Stage 3 Verify, Stage 4 Delivery). Fires always regardless of autonomy mode and pipeline outcome. New script `hooks/notify-stage.sh` detects OS and routes to the existing per-OS `notify-{os}.sh`. Idempotent across context compaction and `/recover` via `stage.notify` event dedup in `00-execution-events.jsonl` (structured JSON parse, not regex — eliminates false-positive risk). Independent of the ultra-quiet hook preset (PR #26) — the preset controls Claude Code hook events; these toasts are fired directly by the orchestrator's `Bash` tool. New `## Stage-end notification protocol` section in `agents/orchestrator.md` documents the toast mapping table, JSON payload schema, JSONL event schema, idempotency mechanism, input sanitisation contract, and failure-safety guarantee.

### Changed

- **BREAKING: removed the installer's hardcoded default Memory MCP URL** (`cmd/install/prompts.go`). Non-interactive installs without `MEMORY_MCP_URL` now exit 1 with an explicit error; interactive prompts no longer accept empty input. Motivation: a silent default produced misleading "connection refused" diagnostics for operators whose actual MCP lived on a different host, and propagated the misleading URL into agent skip-logs that referenced `CLAUDE.md §1`'s documented default. This is an open-source distribution — the MCP can live on any host (Railway/Render/Fly/Docker/local), so no specific URL is canonical to this repo and the installer never fabricates one. Existing valid `mcpServers.memory` entries in `~/.claude.json` are still preserved unchanged — only fresh installs and `--force` reinstalls are affected. CLAUDE.md §1 and README.md updated to drop the default and document the new contract; the 2 Go tests that exercised the removed fallback path were dropped with comments referencing the new contract.
- **Robustness pass on `delivery` Step 11.5 KG passive capture** (`agents/delivery.md`): added a mandatory `mcp__memory__doctor` pre-flight check before any `create_nodes` / `add_observations` / `search_nodes` call, so a stale or unreachable MCP wiring fails fast with the doctor output instead of generating a misleading "MCP unreachable at <guessed URL>" log line. Added a `Pending payload fallback` contract: on `mcp-unreachable` / `mcp-unhealthy` / `mcp-not-wired` skip reasons, write the would-be payload (with `skip_reason`, `intended_action`, `gate1_result`, `gate2_result`) to `session-docs/{feature-name}/kg-passive-capture.pending.json` so the operator can replay it from a fresh Claude Code session where the MCP client is wired correctly. Skip logs are now forbidden from inventing URLs (the agent must log only what `doctor` reports, never CLAUDE.md's documented default). Frontmatter extended with `mcp__memory__doctor`. Suite 21 gains 5 regression guards (frontmatter, pre-flight section, URL-embellishment ban, pending payload section, pending payload path). Suite count: 522 → 529 (also adds 7 no-default-mcp-url regression guards verifying CLAUDE.md, README.md, and prompts.go no longer carry the removed default).

### Security

- **CWE-78 (shell injection) closed in notification call-sites** (`agents/orchestrator.md`): all 4 stage toast call-sites switched from `echo '{"stage":N,...,"feature":"{feature}",...}'` (single-quoted bash string — `'` in a feature name breaks out of the string) to `python3 -c "import json,sys; print(json.dumps(...))"` with values passed as `sys.argv` positional arguments. `json.dumps` handles all metacharacters safely; user-controlled strings never touch the shell string layer.
- **CWE-20 (improper input validation) closed for idempotency check** (`agents/orchestrator.md`): all 4 idempotency lookups switched from `grep -c '"event":"stage.notify".*"stage":N'` (unanchored regex — could false-positive on substrings in `summary` text) to a `python3 -c "...json.loads(l).get('event')=='stage.notify' and json.loads(l).get('stage')==N..."` structural JSON parse. Keyed on typed field values, not raw text.
- **Input sanitisation contract added** (`agents/orchestrator.md` `### Input sanitisation contract`): orchestrator MUST pre-sanitise `{feature}` (kebab-case regex), `{summary}` (≤120 chars, strip `\n\r\t'"`), `{cwd}` (absolute path, no shell metacharacters), `{status}` (closed-set enum) before constructing the payload — defence-in-depth on top of the `json.dumps` fix.
- **PowerShell single-quote escape corrected** (`hooks/notify-windows.sh`): `sed "s/'/\\\\'/g"` (which produced invalid PowerShell `\'`) replaced with `sed "s/'/''/g"` (doubled single quote — the canonical PowerShell escape). Prevents broken `LoadXml` calls and closes the injection vector on feature names containing apostrophes.
- **macOS osascript injection closed** (`hooks/notify-mac.sh`): `osascript -e "display notification \"${AS_BODY}\" with title \"${AS_TITLE}\""` (bash-interpolated — `$(...)` in body expanded by shell) replaced with `printf 'display notification "%s" with title "%s"\n' "$AS_BODY" "$AS_TITLE" | osascript`. Format string in single-quotes (no bash expansion); values travel as `printf` positional arguments into a stdin pipe, eliminating the shell-substitution surface entirely.

### Added

- **KG passive-capture quality gates (delivery Step 11.5).** Two mandatory pre-flight gates before `create_nodes` to keep noise out of the Knowledge Graph:
  - **Gate 1 — Specificity (`suggest_node_type`):** concat proposed observations, call the classifier; if top-1 confidence < 0.5 OR top-1 type ≠ `process-insight` by ≥ 0.2 margin, skip the write. Generic insights and mis-typed insights never reach the KG.
  - **Gate 2 — Dedup (`search_nodes` pre-flight):** search by the synthesized summary; if a top-3 result clearly covers the same insight, redirect to `add_observations` on it instead of creating a duplicate. Topically-related-but-distinct matches still write but add an explicit relation note in the new node's first observation.
  - Both gates are best-effort (never block the pipeline on MCP errors). Status block now reports `kg_passive_capture: written | written-with-relation-note: <name> | merged-into: <name> | skipped: <reason> | failed: <error>`. The orchestrator propagates this into the `kg_passive_capture` sub-field of the `tools` object on `phase.end` in `00-execution-events.jsonl`.
  - `agents/delivery.md` frontmatter extended with `mcp__memory__search_nodes`, `mcp__memory__create_nodes`, `mcp__memory__add_observations`, `mcp__memory__suggest_node_type` (the spec previously required `create_nodes` without declaring it).
- **Soft-delete-by-default for `/memory prune` and `/memory consolidate` via `mark_superseded`.** The destructive `delete_entities` action is moved to a new explicit sub-command `/memory hard-delete <entity-name>` requiring double confirmation (user types the entity name verbatim, then confirms with `DELETE <entity-name>`). Rationale: soft-delete preserves history via the supersedes relation and is reversible; hard-delete is restricted to content-policy violations (PII / secrets) that must not persist even in archived form. `mark_superseded` is used in both prune (`old=new=<stale>` self-supersedes pattern, with `archive_old_observations=true`) and consolidate (`old → new` with the consolidated entity as `new`).
- **KG session lifecycle in the orchestrator pipeline.** `agents/orchestrator.md` Phase 0a now opens a session via `mcp__memory__session_start` before `search_nodes` (writes `session-docs/{feature}/session.json` with `session_id`, `project`, `started_at`). Phase 6 closes the session via `mcp__memory__session_end` after all KG writes and the process reflection block. Failures in session_start/session_end never block the pipeline (logged and skipped). This activates the previously-dormant attribution layer in `context-harness-mcp` — every entity created in a pipeline is now attributable to a single unit of work, which is foundational for the multi-tenant team-onboarding ahead.
- `docs/kg-content-policy.md`: two new sections added for multi-tenant readiness:
  - **🕓 Volatility avoidance** — forbids unanchored temporal phrasing (`currently`, `recently`, `as of writing`, `latest version`, `temporarily`, `for now`, `until further notice`, etc.) because observations rot when "current state" lacks a date anchor. Includes a fix table and a real example from the existing `providers-bridge` node.
  - **👥 Multi-tenant additions** — forbids team-member handles as primary entities, preferences without technical rationale, vendor/tenant-specific configs. Requires author attribution on `[decision]` nodes (now possible via `session_start`/`session_end`) and explicit project tag on every node. Recommends split deployments as the cheapest cross-context boundary.
- `tests/test_agent_structure.py` Suite 21 (KG hygiene): 30+ new assertions covering delivery's pre-flight gates, `/memory` skill soft-delete-by-default, the new `hard-delete` sub-command, content policy sections, orchestrator session lifecycle. Total assertions: 495+ (was 465).

### Changed

- **Hooks default preset → `ultra-quiet`.** `hooks/config.json` for all three OS (windows/macos/linux) now wires only `PreToolUse` (policy gate) + `Notification` matcher `idle_prompt`. The previous `Notification` matcher `permission_prompt` and the blanket `PostToolUseFailure *` triggers were removed because they fire while work continues and accumulate in the Windows Action Center / equivalent surfaces without requiring user action. The intent of notifications is now "fire only when the user must take an action". `hooks/README.md` expanded with three named presets (`ultra-quiet`, `default-quiet`, `noisy`) with copy-pasteable JSON snippets, an Action Center explanation for Windows users, and a section on interaction with `agentPushNotifEnabled`. Existing users keep their current `~/.claude/settings.json` until they re-merge from `hooks/config.json` — no breaking change.
- `tests/test_agent_structure.py` Suite 5 regression guard: `delivery` removed from the "excludes mcp__memory__* tools" list. Delivery's Step 11.5 now legitimately requires `search_nodes` (Gate 2 dedup pre-flight) and `suggest_node_type` (Gate 1 specificity) in addition to its previous write tools. The exclusion guard still applies to `implementer`, `plan-reviewer`, and `reviewer`.

### Added

- **Pipeline observability stack (canonical).** Two artifacts per pipeline run, both written exclusively by the orchestrator:
  - `session-docs/{feature}/00-execution-events.jsonl` — append-only event trace, machine-readable, queryable with `jq`. Schema extended with a `dispatch.blocked` event (Task-tool-stripped scenario per CLAUDE.md §13) and a `tools` field on `phase.end` events that propagates context7 / memory / KG counts from the returning agent's status block. Writing the trace is now codified as **mandatory, not best-effort** — skipping appends to save tokens deletes the only signal we have on pipeline health.
  - `session-docs/{feature}/00-pipeline-summary.md` — human-readable rollup with rigid schema (TL;DR / Phase Timeline / Dispatch Issues / Tool Effectiveness / Iterations / Files Changed). Rewritten in full at every phase transition by the orchestrator (cheap, ~30 lines, avoids partial-update inconsistency). All numbers derive from the JSONL — never invented independently. New `## Pipeline Summary Protocol` section in `agents/orchestrator.md` specifies the rewrite contract.
- `skills/trace.md`: new `/trace <feature>` skill — canonical 30-second answer to "did this pipeline work and were the tools effective?" Four modes: default (prints the summary verbatim), `--jsonl` (last 30 raw events via `tail`), `--tools` (per-agent + total tool effectiveness via `jq` aggregation, with grep fallback when `jq` absent), `--fails` (filter to `dispatch.blocked` + iterations + `gate.fail` + non-success `phase.end` + `policy.deny`). Strict read-only contract — same rule as `/status`.
- `skills/status.md` narrative renderer: new "## Pipeline Summary" panel at the top of `<feature-name>` mode, reading `00-pipeline-summary.md`. Skipped silently if the summary is absent (legacy pipelines). Renderer now also points to `/trace` for deeper observability views.
- `agents/architect.md`, `agents/qa.md`, `agents/tester.md`, `agents/security.md`: status block extended with `memory_consult: search_nodes:N open_nodes:N` and `kg_save_candidates: [entity-name, ...]` — mandatory fields, even when counts are zero / list is empty. The orchestrator propagates them into the `tools` object of the JSONL `phase.end` event so the per-pipeline summary can aggregate KG usage.
- `agents/orchestrator.md`: tools-field mapping table documenting how agent status-block lines (`context7_consult`, `memory_consult`, `kg_save_candidates`, `kg_passive_capture`) translate into the JSONL `tools` sub-object schema.
- `CLAUDE.md §5`: new Architectural Conventions bullet "Pipeline observability is mandatory" — codifies the two-artifact stack, the orchestrator-as-sole-writer rule, and the deprecation of `pipeline-metrics.json` + `done.yml`. Mirrors the KG passive-capture + context7 freshness bullets.
- `tests/test_agent_structure.py`: new Suite 20 (Pipeline observability) — 28 assertions validating the new orchestrator sections, the deprecation banners, the trace skill modes, status.md integration, the per-agent status-block fields, and the CLAUDE.md working agreement. Tests now total 465 (was 433).

### Changed

- `agents/delivery.md` Critical Rules: replaced the hard dependency on `done.yml` with explicit re-derivation of completion criteria from `00-task-intake.md` + `04-validation.md` + `03-testing.md` + (optional) `04-security.md` at the top of Step 0. The acceptance gate logic is unchanged; only the `done.yml` artifact dependency is removed.

### Deprecated

- `pipeline-metrics.json` artifact in `agents/orchestrator.md` § "Pipeline Metrics" — kept as historical reference behind a banner; empirically never written across all real pipelines. Replaced by `00-pipeline-summary.md` (aggregate view) + `00-execution-events.jsonl` (event-by-event audit). New pipelines MUST NOT write this file.
- `done.yml` artifact in `agents/orchestrator.md` § "Done.yml" — kept as historical reference behind a banner; never written in practice. "Did this pipeline ship clean?" is now answered by the trailing `pipeline.end.status` field plus the `gate.pass`/`gate.fail` history in the JSONL. New pipelines MUST NOT write this file.

### Added

- `docs/context7-usage.md`: new playbook (~150 lines) documenting how agents must use the context7 MCP — what it is for and against, mandatory triggers per agent, two-step query strategy (`resolve-library-id` → `get-library-docs` with granular topic), hit/miss/n-a verdict scoring with fallback contract, status-block telemetry field (`context7_consult: hit:N miss:N skipped:M`), failure handling, and the `## Documentation Consulted` session-doc section. Reframes context7 from "optional research" to "correctness check" against training-snapshot drift.
- `agents/architect.md`, `agents/implementer.md`, `agents/tester.md`, `agents/security.md`, `agents/translator.md`: context7 tools declared in frontmatter (`mcp__context7__resolve-library-id`, `mcp__context7__get-library-docs`) and mandatory invocation triggers documented in the relevant phase (architect Phase 0 for every cited Decision, implementer Step 2 for every imported third-party library, tester Phase 0 step 4 for the runner + coverage tool, security Phase 0 for OWASP/CWE versions, translator Critical Rules + Phase 2.2 for the i18n library). Each status block now mandates a `context7_consult: hit:N miss:N skipped:M` line — mandatory even when all counts are zero, its presence is the telemetry signal that the agent considered documentation freshness.
- `CLAUDE.md §5`: new Architectural Conventions bullet codifying documentation freshness via context7 as a working agreement (mirrors the KG passive-capture bullet from v2.1.0).

### Changed

- `agents/architect.md`, `agents/tester.md`: rewrote the `## Documentation Consulted` template in session-doc outputs to require `{Library}@{version}: {confirmation summary}` plus an explicit fallback bullet (`context7 unavailable — used training knowledge as of model cutoff`) — replaces the previous "context7 not available — used codebase analysis only" single line. Makes anchoring of decisions to current docs visible to the reviewer.
- `agents/init.md` §2.4: clarified that init's context7 use is a **light reference**, not a mandatory trigger — bootstrap is exploratory and never halts on context7 absence. Mandatory triggers apply only to downstream agents (architect / implementer / tester / security / translator).

### Removed

- `agents/qa.md` Phase 0 step 3 ("Use context7 MCP if available to research framework-specific validation and testing patterns") — overlap with `tester` and not load-bearing for qa's contract (validate code vs AC, define AC, ratify-plan, reconcile). qa keeps `mcp__memory__*` for KG-anchored AC research.
- `agents/delivery.md` Step 1 ("Use context7 MCP if available to research documentation best practices") — CHANGELOG / semver / commit conventions don't change at a cadence that warrants per-task verification.

## [2.3.0] - 2026-05-22

### Added

- **Curl one-liner install (bash / PowerShell / cmd.exe)** matching the Claude Code quickstart pattern. Bootstrap scripts published to `https://valianx.github.io/team-harness/install.{sh,ps1,cmd}` via a new `.github/workflows/pages.yml` workflow triggered on release. New `bin/install.cmd` for legacy Windows cmd.exe hosts.

### Changed

- **Installer binary is now self-contained via `go:embed`** — agents, skills, and hooks are embedded in the binary at compile time (`//go:embed agents skills hooks` in `assets.go` at the repo root). The binary reads from the embedded FS at runtime and does not require a clone of the repo. Assets are pinned to the release tag for deterministic versioning.
- **Bootstrap scripts simplified to deterministic-URL pattern** — `bin/install.sh` and `bin/install.ps1` now use `https://github.com/valianx/team-harness/releases/latest/download/install-{os}-{arch}` directly instead of calling the GitHub Releases API (`api.github.com`) and parsing JSON. Removes the unauthenticated rate-limit exposure (60/hour) and the brittle `grep '"tag_name"' | cut -d'"' -f4` parse.
- **Clone-and-run path updated** — `bin/install.sh` and `bin/install.ps1` now download the released binary (same as the curl one-liner); contributors testing local edits use `go run ./cmd/install` (the `//go:embed` picks up working-tree bytes at compile time). `README.md §Install` foregrounds the three one-liners as the primary path; the clone path moves to the "From source / contributors" subsection.

## [2.2.0] - 2026-05-22

### Added

- **Low-cost install mode** (`INSTALL_MODE=low-cost`): opt-in installer mode that rewrites `model:` and `effort:` frontmatter in-flight during agent copy. All 17 agents run on `sonnet`; effort is `medium` (11 agents) or `high` (6 gate-makers). Designed for developers on lower-tier Anthropic plans (Free, Pro, tight personal budget). Standard mode (default) is byte-identical to v2.1.0 behaviour. Canonical matrix and trade-off analysis documented in `agents/README.md §"Low-cost mode"`. Transformer is a pure function (`transformAgentFile` in `cmd/install/modes.go`); manifest stores transformed hashes so same-mode re-installs report `unchanged` and cross-mode re-installs report `conflict` (operator must delete + re-run with `--force`). New `cmd/install/modes.go` + `cmd/install/modes_test.go` (16 new tests covering matrix invariants, all-agents transform, body-preservation, edge cases, and AC-5 re-install scenarios).

### Changed

- **Installer now prompts for install mode** (`standard` / `low-cost`) after the Memory MCP setup step. Default is `standard` — behaviour is byte-identical to v2.1.0 for operators who accept the default or leave `INSTALL_MODE` unset. Non-interactive installs with `INSTALL_MODE` unset continue to behave as standard.

## [2.1.0] - 2026-05-21

### Added

- `cmd/install/prompts.go`: installer URL prompt now supports **smart-paste of the full mcpServers.memory JSON snippet** from the context-harness-mcp `/dashboard`. When the input starts with `{`, the installer assembles the rest of the snippet across stdin lines until braces balance (with a `snippetMaxLines = 100` safety cap), parses it with `encoding/json`, and extracts both URL and Bearer in a single operation — the subsequent bearer prompt is then skipped. Bare URL input still works as before. New helper `extractFromSnippet` handles the JSON walk with targeted error messages (missing `mcpServers` / `memory` / `url`, malformed JSON, non-Bearer auth scheme). `readLine` migrated to a shared package-level `bufio.Scanner` so multi-line stdin buffering is preserved between calls (a new scanner per call was discarding buffered lines). Coverage: 7 new unit tests in `preservation_test.go` for `extractFromSnippet` (full dashboard shape · no headers · malformed JSON · missing `mcpServers` / `memory` / `url` · non-Bearer auth scheme). Pairs with the matching dashboard render in context-harness-mcp PR #48 — copy once → paste once → wired up.

### Changed

- **Repo renamed from `claude-dev-team` to `team-harness`.** Documentation, installer copy, GitHub URLs (`bin/install.sh`, `bin/install.ps1`), `go.mod` module path, and code-level identifiers updated to the new slug. New `## Roadmap` section in `README.md` declares the long-term direction: today the harness is Claude-Code-specific by construction; a future v2 introduces a runtime abstraction so the same agents + skills + hooks can target other agentic systems (OpenAI Assistants, LangGraph, local-model harnesses) without rewriting prompts. Brand alignment with the sibling product `context-harness-mcp` (both `*-harness` now). Backwards compatibility: GitHub redirects the old `claude-dev-team` URL automatically; the manifest file `~/.claude/.claude-dev-team-manifest.json` keeps its name to avoid breaking existing installs (rename deferred to v2 when a migration path lands). Historical CHANGELOG entries are NOT rewritten.

### Added

- `cmd/install/prompts.go`, `cmd/install/claude_json.go`: installer now captures the optional Memory MCP **Bearer token** in the same run as the URL — one installer invocation configures everything needed for an auth-protected MCP (e.g. `context-harness-mcp` on Railway). Sources in priority order: existing `headers.Authorization` (Keep flow preserves it), `MEMORY_MCP_BEARER` env var (CI/scripted installs), interactive prompt after the URL prompt (Enter to skip = unauthenticated). `MemoryMCPChoice` gains a `BearerToken string` field; `buildMemoryEntry` writes `headers.Authorization: "Bearer <token>"` when set. `mergeMCPEntry` now does a nested overlay of `headers` so existing custom headers (e.g. `X-Custom-Proxy`) survive when only `Authorization` is updated. Coverage: 9 new tests in `cmd/install/preservation_test.go`.
- `agents/delivery.md`: new **Step 11.5 — Persist a process-insight to the knowledge graph (passive capture)**. After the PR is created/updated, the delivery agent calls Memory MCP `create_nodes` once with `nodeType: "process-insight"`, synthesising one node from the session-docs + CHANGELOG entry. Best-effort: if the Memory MCP server is unreachable, the task is pure docs/chore with no reusable learning, or the call returns a `policy/*` code, the step logs the skip and continues — delivery never fails on KG errors. Hard guardrails on content (technical-only, no PR/branch/commit metadata that rots, no restatement of the CHANGELOG, each observation ≤ 280 chars). Optional `session_id` attribution when `session-docs/{feature}/session.json` is present (forward-compat with `context-harness-mcp` Phase 4 sessions — orchestrator does not yet call `session_start`, so the field is omitted in practice today). Status block gains `kg_passive_capture: written | skipped: <reason> | failed: <error>`.
- `CLAUDE.md §5`: new architectural-conventions bullet documenting the KG passive-capture pattern at the team level (one process-insight per completed task, synthesised by `delivery`, best-effort).
- `docs/knowledge.md`: `[patrón]` bullet recording the passive-capture pattern (v0.5.0+).

### Fixed

- `cmd/install/claude_json.go`: installer no longer drops operator-set fields on `mcpServers` entries when running re-install. The previous behavior used byte-equality in `rawEntryMatches` and built memory entries with only `{type, url}` — so any operator-added `headers.Authorization` (Bearer for a remote auth-protected MCP like `context-harness-mcp` on Railway) was silently overwritten on every re-run, breaking the auth path. New behavior: `rawEntryMatches` checks subset semantics (existing entry satisfies all desired keys; extras tolerated), and when a real update is needed `mergeMCPEntry` overlays only the installer-owned fields on the existing entry. Headers and any other operator config survive. Regression covered by `TestRegisterMCPServers_PreservesMemoryHeaders` and `TestRegisterMCPServers_MergesHeadersOnURLChange` in `cmd/install/preservation_test.go`.

### Changed

- BREAKING (contract, not behavior): `agents/orchestrator.md` "Dispatch-blocked exit" — the response top-level Claude reads now contains a machine-parseable `dispatch_handoff` JSON block (schema_version 1) with the variable fields (`probe_error`, `phase`, `autonomy`, `round`, `next_dispatch`, `state_ref`) instead of a ~150-line prose playbook. The canonical takeover protocol moves to `CLAUDE.md §13 Universal rule — auto-takeover on blocked-no-dispatch`, single source of truth. Reduces handoff payload from ~3k tokens to ~300 tokens, eliminates prose-drift between the two locations. Same JSON block is embedded in the `## Handoff` section appended to `00-state.md` (for recovery flows). Fixes issue #14 (Option 4). `tests/test_agent_structure.py` updated to match new contract: now checks for `dispatch_handoff` JSON presence + `CLAUDE.md §13` cross-reference instead of the old `Takeover playbook` literal.

### Added

- `cmd/install/`: Go rewrite of the installer. 1:1 port of `bin/install.py`'s logic including the PR #7 preservation-of-existing-mcpServers behaviour. Cross-compiled binaries shipped as GitHub Release assets (`install-linux-amd64`, `install-darwin-arm64`, `install-darwin-amd64`, `install-linux-arm64`, `install-windows-amd64.exe`).
- `.github/workflows/release.yml`: cross-compile workflow triggered by `git tag v*`. Produces 5 platform binaries + SHA256SUMS and uploads as Release assets.
- `bin/install.sh` and `bin/install.ps1` rewritten as thin bootstrap wrappers — detect OS+arch, download the right binary from the latest GH Release, exec it. End-user no longer needs `uv` or Python.
- `go.mod`: claude-dev-team is now a Go module (`github.com/valianx/claude-dev-team`, Go 1.23).

### Removed

- BREAKING: `knowledge-graph/` directory (Python ChromaDB MCP server source). The Memory MCP server now lives EXCLUSIVELY as an external service — typically `context-harness-mcp` deployed to the user's chosen cloud host. `claude-dev-team` is now a pure agents + skills + hooks + Go-installer distributor.
- BREAKING: `shared-knowledge/` directory (drop-off for shared KG JSON exports). The export/import workflow was bundled with the Python ChromaDB server; with the server external, KG sharing is a non-goal of this repo. Operators who want cross-machine shared KGs use the external MCP's storage backend directly (e.g. shared Postgres) or roll their own export tooling.
- BREAKING: `skills/kg-viewer.md` slash command. The viewer it launched (`uv run knowledge-graph/viewer/app.py`) targeted the deleted Python ChromaDB server. The current external Memory MCP (`context-harness-mcp`) ships its own web viewer at `/viewer/` on the deployed host.
- `bin/install.py` (deprecated Python fallback). Deleted entirely — Go installer is the only path.
- `install_knowledge_graph()` from the installer (no more copying Python KG server files into `~/.claude/`).
- `uv` from required dependencies.

### Changed

- BREAKING: installer prompts simplified to a single Memory MCP URL question. Default is `http://localhost:7654/mcp` (local Docker). User pastes their cloud URL or hits Enter.
- Env var contract: `KG_BACKEND` removed; `CONTEXT_HARNESS_URL` renamed to `MEMORY_MCP_URL`. The installer always writes `mcpServers.memory = {type: "http", url: ...}`.
- `mcpServers.memory` preservation logic (PR #7) still accepts both http and legacy stdio shapes — existing installs with the legacy stdio entry are preserved unless `--force` is passed.

### Deprecated

- `bin/install.py`: deprecation header added. Continues to work for one more release as a fallback. Will be removed in the next major.

### Fixed

- `bin/install.py`: no longer clobbers existing `~/.claude.json` mcpServers entries on re-run. The installer now reads the current `mcpServers.memory` and `mcpServers.context7` entries first, treats them as the source of truth, and only writes when there's an actual change. Adds a `--force` flag for explicit reset. Fixes a real loss-of-config incident where re-running the installer with `KG_BACKEND=memory` + `CONTEXT7_API_KEY=ctx7sk-fake-test-key` (the values used in the manual test instructions) wiped a user's real config.

- **Orchestrator boot probe + dispatch-blocked exit (`agents/orchestrator.md`).** Replaced the "Mandatory acknowledge step" with a "Mandatory boot sequence" that runs a real `Task(general-purpose, "reply OK")` probe before any other action. If the probe succeeds, the existing flow continues (boot acknowledgment now reflects the probe result). If the probe fails with a "tool unavailable" variant — the recurring failure mode when the orchestrator runs nested as a subagent (e.g., invoked via `@orchestrator` mention or via a skill that routes through `Task(subagent_type=orchestrator)`), where the harness strips `Task` regardless of frontmatter — the orchestrator now takes a structured "Dispatch-blocked exit": writes `status: blocked-no-dispatch` to `00-state.md` (new enum value), appends a `## Handoff` section with the literal probe error and the exact next agent / phase / autonomy state, and emits a fixed response telling top-level Claude how to take over dispatch directly. Removes the wasted "discover the limitation in Phase 2 after spending tokens on a plan you cannot execute" cycle. Dispatch invariant #1 was reworded to be conditional on probe success.
- **Auto-takeover on `blocked-no-dispatch` (universal, no user prompt).** The orchestrator's Dispatch-blocked response was rewritten as a directive to top-level Claude rather than a status report to the user: starts with "Dispatch handoff — top-level Claude takes over now", embeds an explicit "do NOT ask the user / do NOT re-invoke `@orchestrator` / do NOT write agent session-docs inline" anti-pattern list, and a numbered "Takeover playbook" that top-level Claude follows mechanically (read state, read agent contract, dispatch via `Task`, parse status block, update `00-state.md`, continue through phases, respect STAGE-GATE-2 silently iff `autonomous: true`, respect STAGE-GATE-3 always). Same rule codified in `CLAUDE.md` § 13 "Subagent Orchestration" as the universal escalation rule for any entry mode (`@orchestrator`, every routing skill, agent referrals), and in `skills/README.md` as a "Continuity contract" section referenceable by all routing skills. Net effect: the user no longer needs to manually relay the handoff — the system self-heals regardless of how the command was invoked.
- **Regression coverage for "changes that break the harness".** Three new layers:
  - **Suite 19 of `tests/test_agent_structure.py`** — agent identity & cross-reference consistency (~113 assertions). Catches filename ↔ frontmatter `name:` drift (would cause Claude Code to load the wrong agent identity), orphan agents (exist in `agents/` but never referenced by the orchestrator's team table or standalone callout), dangling references (agent/skill names mentioned in CLAUDE.md or skills/README.md but with no corresponding file), unknown phase numbers in orchestrator.md, frontmatter `tools:` typos (e.g. `Tash` instead of `Task` — silent agent-load failure), and skill-routing line drift in `skills/README.md`. First run already caught one real omission: `agent-builder` was missing from orchestrator.md's standalone agents callout — fixed atomically with the suite.
  - **`tests/test_orchestrator_boot_behavioral.sh`** — first end-to-end behavioral test (10 assertions, ~78K tokens / ~$1 per run, ~10s). Dispatches the orchestrator via `claude -p` and asserts the boot probe + dispatch-blocked exit behave correctly when the agent runs as a nested subagent. Captures the literal harness error fingerprint (`"No such tool available: Task. Task is not available inside subagents."`) so future platform changes are detectable. Three hallucination guards lock down the "Task is present" / "tools confirmed:" / "subagent dispatch is available" patterns that the prose was previously priming.
  - **`tests/run-behavioral.sh`** — wrapper for behavioral tests (any `tests/test_*_behavioral.sh`). Not bundled into `tests/run-all.sh` because behavioral tests cost API tokens. Documented in `tests/README.md` with a "when to run which" matrix (pre-commit → free suite; release / contract edits / claude upgrade → both).
- **Removed the hallucination-priming "Task is on the list. You have Task." prose.** Empirical finding from a controlled boot test: when the `## Available tools in this invocation (authoritative)` section made unconditional claims ("Task is on the list. You have Task. You can dispatch subagents."), the orchestrator emitted a hardcoded `[orchestrator boot] tools confirmed: ... Task is present — subagent dispatch is available` line as its opening response **even when Task had actually been stripped at runtime** — a hallucination cascade primed by the contradictory prose. The first Test B run captured this: the agent contradicted itself within one response ("Task is present" followed by "I notice Task is not actually in my available tools"). Section renamed to `## Tools in this invocation`, rewrites the framing as "this is the **declared** toolset, not a runtime guarantee", explicitly forbids opening claims about Task availability before the boot probe runs, and names the failure-cascade pattern so the model recognises and avoids it. The boot acknowledgment line in Step 2 (probe success) was also rephrased from "tools confirmed: …" to "dispatch probe OK — subagent dispatch verified by general-purpose probe" so it cannot be reflexively emitted from training memory. Second Test B run confirmed the fix: the agent now attempts the probe (1 tool use vs 0 before), captures the literal harness error `"No such tool available: Task. Task is not available inside subagents."`, takes the dispatch-blocked exit branch cleanly, and emits no hallucinated opening line. Suite 18 of `tests/test_agent_structure.py` extended with 5 new assertions (319 total) to lock down the hallucination-prevention prose against regression.

## [1.1.0] - 2026-05-17

Backend-agnostic naming for the knowledge-graph subsystem. The capability stays the same; the implementation (ChromaDB) is now decoupled from the user-facing surface so a future backend (cloud-hosted KG, alternative vector DB) can be swapped in without sed-across-the-repo.

### Changed (knowledge-graph naming made technology-agnostic)

- **Folder rename:** `chromadb-mcp/` → `knowledge-graph/` via `git mv` (history preserved). Installer copies to `~/.claude/knowledge-graph/` instead of `~/.claude/chromadb-mcp/`. The MCP server identifier in `~/.claude.json` (`mcpServers.memory`) is unchanged — it was already abstract.
- **User-facing docs** swept across `README.md`, `CLAUDE.md`, `agents/*.md`, `skills/*.md`, `docs/*.md`, `shared-knowledge/*.md` to replace implementation-tied phrasing (`ChromaDB MCP tools`, `ChromaDB-backed`, `chromadb-mcp/` paths) with capability-based phrasing (`Knowledge Graph MCP tools`, `knowledge-graph/` paths, "current backend: ChromaDB" only in three intentional factual contexts).
- **Internal impl files** in `knowledge-graph/` retain ChromaDB references (`server.py`, `pyproject.toml`, `migrate_knowledge.py` — they're the implementation, that's correct). `pyproject.toml` project name renamed `chromadb-mcp` → `knowledge-graph`; description reframed to "current backend: ChromaDB". `manage-server.sh` primary env var `KNOWLEDGE_GRAPH_DIR` with legacy `CHROMADB_MCP_DIR` honoured as fallback through 1.x for users who already set it in their shell config.
- **Installer migration:** new `detect_legacy_chromadb_mcp()` function surfaces the orphaned `~/.claude/chromadb-mcp/` folder on 1.0.x → 1.1.0 upgrades, prints the platform-appropriate cleanup command (`Remove-Item -Recurse -Force` on Windows, `rm -rf` on Unix), and notes that persistent KG data at `~/.claude/chromadb/` is unaffected. Does NOT auto-delete — `~/.claude/` is owned by the user, the installer's no-overwrite contract extends to no-delete.
- **Suite 17 of `tests/test_agent_structure.py`** scans every user-facing markdown file for forbidden phrases (`ChromaDB MCP tools`, `ChromaDB MCP server`, `ChromaDB MCP `` ` ``, `ChromaDB-backed`, `chromadb-mcp`) and reports violations by file path. CHANGELOG and `knowledge-graph/` are intentionally excluded. Suite total: 282 → 287 assertions.

### Changed (README — harness framing + functional walkthrough)

- **`README.md`** rewritten with the harness framing made central and the layout improved for scan-ability. New title `# Claude Dev Team` (display name). New "What this is" section names it explicitly as a harness around Claude Code, not a prompt pack. New "How it works" section is a functional walkthrough — three short paragraphs describing what happens when you ask for a feature (Stage 1 → STAGE-GATE-1 → Stage 2 with parallel PR rounds → STAGE-GATE-2 → Stage 3 → STAGE-GATE-3 → push), instead of a phase-by-phase contract table. New "Why a harness" failure-mode table maps each pain point to the corresponding patched behaviour. Install section compressed to ~6 lines with a single quote-block for less common variants. Component summary (`What's inside`) reduced from per-section detail to a one-paragraph overview plus three compact sub-sections that link out to the canonical references (`agents/README.md`, `knowledge-graph/README.md`, `docs/kg-content-policy.md`).

## [1.0.0] - 2026-05-17

First stable release. The system is in productive use across multi-repo migrations; the agent contracts, session-docs hygiene rules, and gating policy are settled enough to commit to a 1.x line. Anything that breaks these contracts now goes through a major bump.

Highlights of this release (cumulative from all the `[Unreleased]` entries below):

- **Mandatory Working Agreements** baked into the CLAUDE.md template + dogfooded here. Pre-work, during-work, post-work, governance, and anti-pattern rules visible from every project.
- **Stage 1 → Stage 2 boundary hardened**: Phase 1.6 plan-review is now inviolable (inline fallback when subagent invocation fails), session-docs hygiene guardrails on qa/architect/orchestrator (no parallel review files, no iteration history in analysis docs), bidirectional cross-references for split PRs, self-describing task list (Status field + AC checkbox mirror).
- **Knowledge graph vocabulary expanded** (project, service, stack-profile entities; belongs-to/calls/uses-stack/depends-on relations; 4 subagents granted read-only KG access; `docs/knowledge.md` cross-link).
- **Tests/run-all.sh** wraps three suites: policy-block (~48 cases), structural integrity (~282 assertions across 16 suites), YAML frontmatter validity (~19 agents). Catches the silent-agent-drop class of bug.

### Added (Self-describing task-list contract — Status field + AC checkbox mirror)

- **`agents/architect.md`** task-list template now mandates a `**Status:** pending` field on every PR section in `02-task-list.md` (immediately after `Title:`). New `## Self-describing task-list contract` block enumerates the 5 valid Status values (`pending | in-progress | verified | merged | blocked`), names the agent that owns each transition, and pins a hard rule: post-STAGE-GATE-1 the only mutations allowed on `02-task-list.md` are the `Status:` field (orchestrator/delivery) and AC checkbox flips (qa). All other fields are frozen.
- **`agents/orchestrator.md` Phase 2** declares "Mirror PR-level progress into `02-task-list.md`" — a transition table that maps Phase 2 start to `in-progress`, Phase 3.5 PASS to `verified`, Phase 4 delivery to `merged`, dependency block to `blocked`. The mirror runs in lock-step with `prs_in_current_round` / `prs_completed` updates in `00-state.md`. Delivery is the only agent that flips `verified → merged`.
- **`agents/qa.md`** validate-mode now mandates an AC-checkbox mirror on `02-task-list.md`: every AC verdict `PASS` in `04-validation.md` flips its matching `- [ ] **AC-X.Y.Z**: …` to `- [x]` (matched by exact AC identifier; never edits anything else on the line). `FAIL` keeps the box unchecked. Regressions can re-flip and must be logged in the failure brief. This is the **only** edit qa is allowed to make on `02-task-list.md`.
- **`agents/implementer.md`** explicitly states it never writes to `02-task-list.md` — Stage 1 contract is frozen for it. Implementer output remains `02-implementation.md` plus the code changes; orchestrator owns `Status:`, qa owns the checkbox mirror.
- **16 new Suite 16 assertions** in `tests/test_agent_structure.py` cover: architect template includes Status, all 4 transition Status values enumerated (in-progress, verified, merged, blocked), Self-describing contract section present, post-gate write scope pinned, qa AC-mirror contract present, qa edit scope restricted, orchestrator mirror table present and naming all transitions, delivery owns the merged transition, implementer disclaims the write. Suite total: 266 → 282 assertions.
- **Rationale:** Mario observed that PR-level progress lived in `00-state.md` while `02-task-list.md` had AC checkboxes that nobody marked and no Status field at all — a reader opening the task list standalone could not tell what was done without cross-referencing two other files. Same self-describing anti-pattern flagged earlier in the bidirectional cross-references work. See `feedback_self_describing_task_list.md` in memory.

### Fixed (plan-reviewer subagent silently unregistered due to YAML parse error)

- **`agents/plan-reviewer.md` frontmatter `description:` value** contained an unquoted `": "` (colon-space) sequence — `"plan-shape rules: one PR per service"` — which YAML parses as the start of a nested mapping, breaking the whole frontmatter. Claude Code's harness handles the parse failure by silently dropping the agent from the registered `subagent_type` list. Result: `Task(subagent_type='plan-reviewer')` failed with `"Agent type 'plan-reviewer' not found"` and Phase 1.6 stalled in every pipeline using the plan-shape audit. Replaced the `": "` with `" — "` (em-dash) — same semantics, valid YAML. The agent now registers correctly on next session start.
- **New test suite `tests/test_agent_frontmatter.py`** validates every `agents/*.md` frontmatter parses as YAML via PyYAML and contains the required `name`, `description`, `model` keys. Wired into `tests/run-all.sh` as Suite 3. Catches this entire class of "silent agent drop" issues — any future agent whose frontmatter fails to parse fails the test instead of silently disappearing at runtime. 19/19 agents currently pass.

### Added (Phase 1.6 inline fallback + inviolable gate)

- **`agents/orchestrator.md` Phase 1.6** now declares two new contracts: (a) `01-plan-review.md` MUST exist with a `## Verdict` line before STAGE-GATE-1 is emitted — the orchestrator never punts the plan-shape audit to the human; (b) when `Task(subagent_type='plan-reviewer')` fails with nesting refusals (literal errors: *"plan-reviewer not available as subagent_type"*, *"Task is not available inside subagents"*), the orchestrator MUST execute the 5-rule audit inline using `agents/plan-reviewer.md` as the procedure spec, write `01-plan-review.md` with the same schema, and continue. Inline and subagent executions share the same max-3 iteration budget. Status block carries `mode: subagent | inline` for telemetry.
- **Rationale:** the harness limits Task nesting depth; when the orchestrator runs as a subagent (e.g. via `/recover` or `/design` skill routing), it could not spawn `plan-reviewer`. Before this change, that silently turned the 3-stage pipeline's agent-then-human contract into human-only review — exactly the failure mode `[[feedback-pipeline-gates]]` was meant to prevent. The inline fallback preserves the contract under all harness configurations.
- **6 new assertions** in `tests/test_agent_structure.py` Suite 16 cover: inviolable-gate declaration, required `01-plan-review.md` presence before STAGE-GATE-1, inline-fallback section with both literal error strings, procedure spec pointer to `plan-reviewer.md`, telemetry mode field, shared iteration budget across both modes. Suite total: 244 → 266 assertions.

### Added (Session-docs hygiene guardrails on qa, architect, orchestrator)

- **`agents/qa.md`** now has two explicit sections near the top: `## Files I write (exhaustive)` (one canonical output per mode) and `## Files I MUST NOT write` (hard ban on sibling review files — `01-coverage-review.md`, `02-flow-coverage.md`, `qa-reports/PR-*.md`). When asked to "review the plan" the agent routes plan-shape concerns to `plan-reviewer` and substance refinement back to `architect` instead of improvising filenames. Triggered by a real failure mode observed in a downstream pipeline that accumulated parallel review docs the user then had to read alongside the plan.
- **`agents/architect.md`** gains `## Forbidden output patterns` listing the no-history rule explicitly: no version markers in the body (`v6 — 2026-05-14`), no "Previously decided X, now Y" passages, no strikethrough, no appended changelog inside the analysis doc, no timestamp suffixes inside phase headers. The architect overwrites affected sections of the same file instead of creating siblings (`01-architecture-v2.md`) or appending "Round N" suffixes. A soft size warning fires when an analysis doc exceeds 30 KB / 800 lines.
- **`agents/orchestrator.md`** intent table gains a `plan-review` row that matches "revisa el plan / review the plan / audit my plan / is my plan compliant?". A disambiguation note follows the table: validate vs plan-review vs substance refinement get routed to different agents; substance refinement of a plan **must never** be delegated to `qa`.
- **Suite 16** appended to `tests/test_agent_structure.py` (16 assertions covering the new sections + routing + retained max-3 plan-review budget). Brings the suite from 244 to 260 assertions.

### Added (Mandatory Working Agreements section in CLAUDE.md template)

- **New `## 6. Mandatory Working Agreements` section** in the CLAUDE.md template generated by `agents/init.md` Phase 3. Contains 17 imperative rules across 5 sub-blocks: Pre-work (3), During-work (4), Post-work (4), Governance (3), Anti-patterns (3). Same boilerplate in every repo — no per-project adaptation. Former §6-§18 of the init template renumbered to §7-§19; §17 (formerly §16 Git & Delivery Conventions) reduced to a one-line pointer to §6.
- **Upgrade path for existing CLAUDE.md files:** `init` detects the section by exact heading match, inserts it after `## 5. Architectural Conventions` if absent, leaves it alone if present, surfaces an explicit status line — never auto-renumbers the rest of the file.
- **Dogfood:** this repo's own `CLAUDE.md` gains the same §6 block (former §6-§14 renumbered to §7-§15; §12 "Git & Delivery Conventions" reduced to a pointer).
- **Two agent cross-references:** `agents/delivery.md` Step 5 and `agents/orchestrator.md` Phase 0a Step 2b now visibly link to §6 Mandatory Working Agreements (documentation-only — no rule duplication).
- **Suite 15** appended to `tests/test_agent_structure.py` (10 assertions: init template body, verbatim §6 heading, 5 sub-block headings, delivery cross-reference, orchestrator cross-reference, CHANGELOG entry).

### Added (KG vocabulary expansion — topology types, relation types, subagent read access, docs cross-link)

- **KG entity vocabulary expanded** from 6 to 9 types. Three new entity types added to Phase 6: `project` (repository-level inventory, named after bare repo), `service` (deployable-level: API, worker, frontend), `stack-profile` (reusable technology combination for a project archetype). Existing types (`pattern`, `error`, `constraint`, `decision`, `tool-gotcha`, `process-insight`) are unchanged — backward compatible because ChromaDB stores `entityType` as free-text metadata.
- **KG relation vocabulary expanded** with 4 new types: `belongs-to` (service → project), `calls` (service → service, runtime IO), `uses-stack` (project → stack-profile), `depends-on` (service → service, build/deploy ordering). Each type has explicit from/to pairs and save triggers documented in Phase 6 of `agents/orchestrator.md`. Legacy `relates_to` remains valid as the generic edge.
- **Save triggers subsection** added to Phase 6 of `agents/orchestrator.md`. Explicit conditions for when to emit each new entity type and relation type (e.g., "save a `service` entity when the pipeline added a new deployable", "save a `calls` relation when the pipeline added cross-service IO").
- **Phase 6 entity budget relaxed** from a hard cap of 3 to a soft cap of 5 (up to 7 acceptable when topology entities are involved). Quality enforcement moves from the numeric count to dedup (`search_nodes` before `create_entities`) and the content-policy filter (`docs/kg-content-policy.md`). Relations do not count against the budget.
- **Four subagents granted read-only KG access:** `architect`, `qa`, `tester`, `security` each gain `mcp__memory__search_nodes` and `mcp__memory__open_nodes` in their `tools:` allowlists. Each agent gains a `## Knowledge Graph Access (Read-Only)` section with agent-specific when-to-query triggers and an explicit write-prohibition rule. Writes remain centralized in orchestrator Phase 6.
- **Defensive tools: allowlist update for orchestrator.** All 9 `mcp__memory__*` tools added to `agents/orchestrator.md` frontmatter `tools:` to match actual KG usage in Phase 0a and Phase 6, removing the silent-inheritance assumption.
- **`docs/knowledge.md` cross-link:** Phase 6 of `agents/orchestrator.md` now appends a `[kg]` bullet to `docs/knowledge.md` for every entity saved this run (only if the file exists). `agents/delivery.md` Step 5b documents the cross-link format and dedup rules. Keeps the two memory surfaces — project-local `docs/knowledge.md` and the cross-project KG — aligned without duplicating content.
- **`/memory` skill documentation aligned** with the 3 new entity types. `list`, `stats`, and the usage help block now enumerate `project`, `service`, and `stack-profile` as valid type filters. No behaviour change — the filter already accepts free-text types and `stats` already auto-aggregates from `read_graph`.

### Added (human-readable state surface — TL;DR + Stage column + narrative timeline)

- Added `## TL;DR` section at the top of `00-state.md` (rewritten in place at every phase transition by the orchestrator — no version markers, no "previously", no append). The section has four fixed-named bullets (`Now` / `Last` / `Next` / `Open issues`), each ≤ 200 characters, covering what the pipeline is doing right now, the most recent milestone, the next phase/gate, and any open blockers. Extended `/status` (no args) with a `Stage` column (values `1` / `2` / `3` / `—` for legacy) positioned between `Feature` and `Phase`, and a refined `Status` enum that distinguishes `waiting_gate_1`, `waiting_gate_2`, `waiting_gate_3`, `autonomous`, `iterating`, `complete`, and `paused` by cross-referencing `phase` and `autonomous` fields. Extended `/status <feature>` to render a chronological **narrative timeline** derived from `00-execution-events.jsonl` — events are grouped into round blocks for parallel-PR runs, rendered with ASCII glyphs, and the renderer is strictly read-only (no Edit, no Write). Graceful degradation: missing JSONL, legacy pipelines, and absent TL;DR sections never crash — each condition has an explicit fallback message.

### Added (3-stage pipeline gates + plan-reviewer agent + per-PR task list contract)

- **New agent `agents/plan-reviewer.md`** (sonnet, read-only — `Read, Glob, Grep, Write` only; no `Bash`, no `Edit`). Audits Stage 1 analysis artifacts (`01-architecture.md` + `02-task-list.md`) against five plan-shape rules before the human ever sees the plan: (1) one PR per service unless `Split reason:` cites a value from the closed list `{coexistence window | production signal | cross-repo deploy gate}` — OAS bump alone, "logical separation", "reviewability", "cleaner this way" are explicitly rejected; (2) every PR has ≥1 acceptance criterion in `Given/When/Then` or `VERIFY:` format; (3) documents are consolidated final versions — no version markers, no strikethrough, no "previously decided / previously said / previously proposed", no inline changelog sections, no timestamped section headers (other than the top-level `**Date:**`), no `Edit:`/`Update:` paragraph prefixes, no `WIP`/`TODO`/`FIXME`; (4) cross-reference integrity (`02-task-list.md` references `01-architecture.md`; every Work Plan file appears in some PR's `Files:`); (5) service identity (`Services Touched` in `01-architecture.md` equals the union of `Service:` across all PRs). Emits `pass | concerns | fail` verdict; `fail` only on rules 1-2, `concerns` on rules 3-5. Block-quote-tolerant for user-quoted content. Honours `Plan-reviewer override:` notes from the architect by degrading `fail` to `concerns` and surfacing the override at the human gate.
- **New artifact `02-task-list.md`** produced by `architect` in design mode alongside `01-architecture.md` (dual-output contract). Schema: one section per PR with `Service:`, `Title:`, `Branch (suggested):`, `Files:`, `Split reason:` (only if >1 PR for the same service), `Depends on:`, `Notes:`, and an `Acceptance Criteria` block with Given/When/Then (or `VERIFY:`) per AC. The union of per-PR ACs must cover every feature AC in `00-task-intake.md`. Consumed by `implementer` (per-PR `Files:` scope and AC contract), `qa` validate-mode (per-PR AC validation), and `plan-reviewer` (Phase 1.6 audit). The architect must also add a `## Services Touched` section to `01-architecture.md` enumerating every service the feature touches.
- **Three pipeline stages with mandatory human gates in `agents/orchestrator.md`.** Layered on top of the existing 7-phase numbering (no phase renumbering). Stage 1 (analysis) = Phases 0a / 0b / 1 / 1.5 / 1.6, closed by `STAGE-GATE-1`. Stage 2 (implementation, run once per PR) = Phases 2 / 2.5 / 3 / 3.5 / 3.6, closed by `STAGE-GATE-2` between PRs. Stage 3 (delivery) = Phases 4 / 4.5, closed by `STAGE-GATE-3`; then Phases 5 / 6 run after approval. `STAGE-GATE-1` and `STAGE-GATE-3` are **mandatory and non-skippable** in any mode (Stage 3 push is irreversible). `STAGE-GATE-2` is the only gate the user can disable, and only by typing `approve autonomous` at `STAGE-GATE-1` (or `next autonomous` at any `STAGE-GATE-2`) — there is no CLI flag, no environment variable, no skill-level activation. The gate phrase is the single activation vector by design: autonomy is granted AT the gate where the human has the plan-reviewer's verdict in front of them.
- **New Phase 1.6 — Plan Review** in `agents/orchestrator.md`. Inserted between Phase 1.5 (qa ratify-plan, substance coverage) and `STAGE-GATE-1`. Invokes `plan-reviewer`, gates on `verdict` (separate field from `status`). `verdict: fail` routes back to architect with the failing rules and runs a separate max-3 iteration budget; `verdict: concerns` surfaces inline at the gate; `verdict: pass` advances cleanly.
- **Stage 2 DAG scheduler (paralelismo intra-feature respetando `Depends on:`)** in `agents/orchestrator.md`. Phase 2 → 2.5 → 3 → 3.5 → 3.6 is the per-PR cycle, but the orchestrator does NOT iterate PRs sequentially. It builds a directed acyclic graph from each PR's `Depends on:` field in `02-task-list.md` and computes rounds topologically: Round 1 = PRs with `Depends on: none`; Round N = PRs whose deps are fully contained in completed rounds 1..N-1. PRs within the same round run **in parallel** in separate worktrees (same mechanism as Parallel Dispatch Flow). When all PRs of a round complete, STAGE-GATE-2 fires once per round (not per PR) with the round summary listing every parallel PR and the next round's schedule. Sequential fallback: if every PR has a chained `Depends on:`, the DAG degenerates into a line and rounds become 1-PR rounds — identical to legacy sequential behaviour. Per-PR scoping, SCOPE-DRIFT annotation and the per-PR Acceptance Gate (Phase 3.5) are unchanged.
- **Partial-round failure handling** in `agents/orchestrator.md`. If any PR in a round fails after exhausting its iteration budget, sibling PRs in flight complete normally (no cancellation — preserves their work). The orchestrator emits `stage.gate stage: 2 verdict: partial-fail`, lists failing and completed PRs, and escalates to the user. Subsequent rounds wait until the failed PR is resolved via the `redo PR-{i}` reply at the gate.
- **Autonomous Mode section in `agents/orchestrator.md`** documenting activation (only via `approve autonomous` / `next autonomous` at a gate), what it skips (`STAGE-GATE-2` only, between PRs), what it NEVER skips (`STAGE-GATE-1`, `STAGE-GATE-3`, iteration loops on real failure, hard errors), and persistence in `00-state.md` via `autonomous: true|false` + `autonomous_granted_at: STAGE-GATE-1 | STAGE-GATE-2-after-PR-{N}` fields. Survives `/recover`.
- **Backward compatibility via explicit pipeline versioning.** `00-state.md` now carries `pipeline_version: 2` written at Phase 0a Intake by the new orchestrator. Pre-refactor pipelines (`pipeline_version: 1` or field absent) cause the orchestrator to log one warning line and skip Phase 1.6 + `STAGE-GATE-1`, falling back to the legacy contract for the rest of the pipeline. `qa` validate-mode and `implementer` both have legacy fallback paths that read the feature-wide AC list from `00-task-intake.md` when `02-task-list.md` is absent.
- **JSONL events for stage gates** in `agents/orchestrator.md`. New event types: `stage.gate` (emitted when a `STAGE-GATE-N` STOP block fires; supports `verdict: partial-fail` for stage 2), `stage.gate.release` (user reply at a gate with `decision: approved|approved-autonomous|rejected|edit|next|next-autonomous|stop|redo|ship|amend|abort`), `stage.gate.skipped` (silent skip with `reason: autonomous|legacy`). New fields on the existing schema: `stage`, `decision`, `after_round` (round-granularity for stage 2 events), `round_prs` (list of PR identifiers in the round), `reason`.
- **Plan Review direct mode** in `agents/ref-direct-modes.md`. Standalone invocation of `plan-reviewer` against an existing `01-architecture.md` + `02-task-list.md` pair after a manual edit, without re-running the full pipeline. Read-only; prints verdict and findings inline; does NOT emit a `STAGE-GATE-1` STOP block (no pipeline to gate).
- **Plan-flow distinction (`01-planning.md` vs `02-task-list.md`)** in `agents/ref-special-flows.md`. Planning mode (used by `/plan` / `/plan plan-and-execute`) keeps producing `01-planning.md` for multi-task batch orchestration with dispatch labels. Design mode (normal pipeline) produces `02-task-list.md` for sequential per-PR delivery. The two artifacts have different consumers and different schemas — they coexist. In `plan-and-execute`, the parent batch orchestrator gates at task boundaries via the multi-task progress tracker; per-task child orchestrators apply Stages 1/2/3 inside each worktree. **No double-gating.**
- **Refactor-flow continuity** in `agents/ref-special-flows.md`. The dual-output contract and 3-stage gates apply to refactor type tasks; per-PR ACs predominantly use the `VERIFY:` format and `plan-reviewer` Rule 2 accepts both formats.
- **Test coverage for the refactor** in `tests/test_agent_structure.py`. New `plan-reviewer` entries in `EXPECTED_AGENTS` and `READ_ONLY_AGENTS`. New Suite 12 (~30 assertions) covering: plan-reviewer self-contract (5 rules, closed list of temporal-prod reasons, forbidden patterns, override mechanism, verdict in Return Protocol), architect dual-output + Services Touched + temporal-prod reasons, qa per-PR scoping + Phase 1.5 vs 1.6 distinction, implementer per-PR scoping + SCOPE-DRIFT, ref-direct-modes Plan Review mode, ref-special-flows plan/design-mode distinction + no double-gating, agents/README.md roster, top-level README STAGE-GATE-{1,2,3} + plan-reviewer + 17 agent count. Suite 3 (orchestrator.md) extended with Phase 1.6, STAGE-GATE-1/2/3, Stage labels, Autonomous Mode section, `approve autonomous`, `pipeline_version`, plan-reviewer in team, `02-task-list.md` / `01-plan-review.md` artifacts, `stage.gate*` event types, and mandatory-ness declarations for GATE-1 / GATE-3. Append-only per CLAUDE.md § 9.
- **README + agents/README updates.** Top-level `README.md` agent count bumped to 17, pipeline diagram replaced with the 3-stage view, new phase highlights documented (Plan Review 1.6, STAGE-GATE-1/2/3, dual-output design). `agents/README.md` roster gains the `plan-reviewer` row (sonnet, medium, read-only allowlist).
- **Human-readability layer on Stage 1 artifacts.** Two top-of-document sections are now MANDATORY on `01-architecture.md`: `## TL;DR` (3-6 lines, hard cap 10) summarising what is proposed, scope, principal risk and deferred work in plain prose; `## Decisions for human review` (3-5 bullets, hard cap 7) listing only decisions that require human judgement — irreversible moves, business-rule trade-offs, ambiguous spec interpretations — each ending with `→ decided as X` or `→ open question`. Mechanical pattern picks, framework conventions, and default best practices do NOT belong here. If zero decisions need human judgement, the architect writes the explicit single bullet "No human-judgement decisions required — all trade-offs follow established project patterns. → decided" (valid value, plan-reviewer accepts it). `02-task-list.md` now also opens with a MANDATORY `## Summary` table (PR / Service / Files / AC count / Depends on / Split reason, rows in DAG order). Together these three sections form the human's entry point at STAGE-GATE-1.
- **STAGE-GATE-1 STOP block surfaces the entry points inline** in `agents/orchestrator.md`. The orchestrator copies the `## TL;DR` and `## Decisions for human review` from `01-architecture.md` plus the `## Summary` table from `02-task-list.md` verbatim into the gate STOP block. The reviewer no longer needs to open the file to decide. Protection rule: if `## Summary` exceeds 12 rows, render only the first 10 plus a `… +{N-10} more` line so the gate stays scannable on giant batch features. This is the only place the orchestrator does a small Read from session-docs on the happy path (otherwise gates are status-block-driven only).
- **Plan-reviewer Rule 6 enforces the human-readability sections** in `agents/plan-reviewer.md`. Missing `## TL;DR`, missing `## Decisions for human review`, or missing `## Summary` table → `fail` (the human has no entry point). Overflow (>10 TL;DR lines, >7 decision bullets) → `concerns`. Out-of-order sections (TL;DR not first, Decisions after Documentation Consulted) → `concerns`. Override mechanism: `Plan-reviewer override: Rule 6 — {justification}` degrades `fail` to `concerns`. Verdict calibration updated: `pass` requires all six rules, `fail` triggers on rules 1/2/6-missing without override. Return Protocol gains `rule-6` count and a `human_entry_points` object (tldr/decisions/task_list_summary booleans).

### Added (URL anatomy contract — implementer + reviewer + KG)

- **URL anatomy rule in `agents/implementer.md`.** New Non-Negotiable bullet alongside Secrets / Performance / DRY: `BASE` (scheme + host + port + base prefix; environment-specific; lives in `.env*`) and `PATH` (endpoint route + query; code-specific; defined by the contract / OpenAPI spec / route file) must never mix. Code MUST NOT hardcode `BASE` — read from an env var (`API_BASE_URL`, `<SERVICE>_URL`); `.env*` files MUST NOT contain endpoint paths. Diagnostic discipline on a 4xx / connection failure: classify before changing — wrong host/port/scheme is a `BASE` problem (fix the env), wrong path/method/query is a `PATH` problem (fix code or contract); a path the gateway (Apigee, ingress, BFF) rejects while the backend accepts it almost always means the spec / contract was not re-registered, NOT that the URL in client code is wrong. One concern per PR: a diff that modifies endpoint paths must not also modify `.env*` without explicit justification. Phase 3 self-review checklist gains a matching `URLs follow BASE/PATH separation` item.
- **URL & Environment Configuration analysis category in `agents/reviewer.md`.** New section in Phase 1 between Security and Performance. Flags hardcoded host / scheme / port literals in code (CRITICAL — blocks per-environment deploy), endpoint paths inside `.env*` files (CRITICAL — breaks the assumption that envs are interchangeable), and PRs that mix endpoint-path changes with `.env*` changes (SUGGESTION — request a split or justification). Adds a gateway / spec sync check: when a PR adds or modifies endpoints behind a gateway (Apigee, ingress, BFF), confirm the contract / OpenAPI spec is updated and version-bumped in the same PR; otherwise the gateway will reject the new path even when the backend accepts it, and the user will be tempted to "patch the URL" in client code instead of fixing the contract.
- **`url-base-vs-path-separation` pattern in the KG.** New entity (type `pattern`) with 6 observations covering: anatomy rule, diagnostic heuristic on 4xx/5xx (BASE vs PATH vs gateway re-import), Apigee `info.version` co-symptom, authoring rules, reviewer severity guidance, and common confusion patterns observed in agent flows. Exported to `shared-knowledge/url-base-vs-path-pattern-2026-05-10.json` (1 entity, 6 observations) so other developers can import via `chromadb-mcp/import.py`. Origin: a recurring agent failure mode where 400-OASValidation incidents at the Apigee gateway were "fixed" by patching URLs in client code, which masked the real problem (missing `info.version` bump) and broke contracts on the next re-import.

### Fixed (orchestrator dispatch hardening — second pass)

- **Authoritative tool list + mandatory boot line at the top of `agents/orchestrator.md`.** The first dispatch-hardening pass (commit `c4f659f`) added a prose `Dispatch invariants` block telling the orchestrator that any "Task is unavailable" conclusion was wrong. It still hallucinated the same failure (`/gcp-costs` and a one-shot Excel ingest both froze with "no Task tool in my environment"). Root cause: the agent doesn't *inspect* its tools before acting — it reasons abstractly about Task from the system prompt. Fix: a new section **"Available tools in this invocation (authoritative)"** placed right after the role statement and before the existing invariants, that (1) enumerates the exact tools the harness injects (`Read, Edit, Write, Bash, Glob, Grep, Task, WebFetch, WebSearch, NotebookEdit`), declaring this list the single source of truth and shutting down all other forms of tool-availability reasoning, and (2) requires the orchestrator's very first output line to be a fixed boot string — `[orchestrator boot] tools confirmed: ...` — that anchors the tools list as observed fact instead of abstract claim. The redundancy with frontmatter is the point: the list lives in the prompt body, where the model reads it as content rather than metadata. The original `Dispatch invariants` block stays in place — the new section augments it with a concrete acknowledgment ritual rather than replacing it.

### Fixed (orchestrator dispatch hardening — first pass)

- **Orchestrator no longer falsely claims "no Task tool available".** Added a `Dispatch invariants` block at the top of `agents/orchestrator.md` (right after the role statement, before "Your Team"). Four runtime invariants the agent must treat as facts: (1) `Task` is always present (frontmatter-declared, harness-injected) — any conclusion that it isn't is wrong by definition; (2) the orchestrator is forbidden from substituting itself for a subagent (no "degraded mode" writing `01-architecture.md`, `02-implementation.md`, etc. by hand, even if the user authorises it); (3) on a real Task failure, retry once and report the **literal harness error** instead of paraphrasing; (4) user instructions like "no implementes todavía" / "muéstrame el plan primero" mean *run Design + Plan-Ratification then pause*, **not** *skip the architect*. Closes the failure mode where the orchestrator wrote a correct `00-task-intake.md`, then froze at Phase 1 claiming it could not dispatch the architect, and asked the user to choose between "retry / degraded research / reduced scope". The bug was a hallucinated tool-availability check; the fix is an explicit, non-negotiable invariant the agent reads before each phase transition.

### Added (verification suite for harness changes)

- **`tests/` folder.** First test suite for the repo. Covers the two surfaces that are testable without a live LLM: `hooks/policy-block.sh` (functional) and the structural integrity of the agent / skill / hook `.md` / `.json` files (cross-references, mandatory sections, frontmatter fields).
  - `tests/test_policy_block.sh` — ~48 cases over `rm` destructive vs safe (`/`, `~`, `$HOME`, `--`, wildcard), `git` destructive vs safe (`--force`, `--no-verify`, `reset --hard`, `clean -f`), SQL `DROP`/`TRUNCATE`, sensitive paths (`.env`, `.pem`, `.ssh/`, `.aws/credentials`, `secrets.*`), allow-list variants (`.env.example`/`.sample`/`.template`), malformed payloads (fail-open).
  - `tests/test_agent_structure.py` — ~98 assertions across 11 suites: tool allowlists per agent, the 5-column Roster matrix, new pipeline phases (1.5 / 2.5 / 3.5 / 3.6 / 4.5), the `tester` / `qa` / `reviewer` / `implementer` / `delivery` contracts, the `PreToolUse` wiring across windows/macos/linux, README cross-references.
  - `tests/run-all.sh` — wrapper, exit 0 iff all suites pass.
  - CLAUDE.md § 4 Golden Commands and § 9 Testing Conventions updated with how to run and what's covered.

### Fixed

- **`hooks/policy-block.sh` regex now matches `rm -rf -- /` and `rm -rf -- ~`.** The previous patterns required the destructive target to follow `rm -rf` directly; users who write `rm -rf -- /` (POSIX option terminator) bypassed the gate. Patterns updated to allow an optional `-- ` between the flags and the target. Caught by the new functional tests.

### Added (harness hardening — capability scoping, tracing, gates)

- **Tool allowlist per agent (capability scoping).** Every agent's frontmatter now declares a `tools:` allowlist, the runtime restricts the agent to that set. Read-only auditors (`architect`, `security`, `qa`, `acceptance-checker`) lose `Bash` entirely so they cannot mutate the host even by accident. Builders keep `Bash` but the harness gates destructive commands at `PreToolUse` (next entry). `agents/README.md` Roster table is now a 5-column matrix (Model + Effort + Tools + Role); a new "Earn the tools" principle joins "Earn the model and effort". Implements Anthropic's *"permission surface = agency boundary"*.
- **PreToolUse policy gate (`hooks/policy-block.sh`).** Cross-platform bash + python3 hook that reads tool call JSON from stdin and emits a hook decision. Hard runtime guardrail backing the prompt-level `NEVER` rules in agent definitions. Blocks: `rm -rf` targeting `/`, `~`, `$HOME`, or bare wildcard; `git push --force` / `-f` / `--force-with-lease`; `git reset --hard`; `git clean -f`; `--no-verify` on commit/rebase/push; `DROP TABLE/DATABASE/SCHEMA`, `TRUNCATE TABLE` via shell; writes to `.env` (any non-`.example`/`.sample`/`.template` variant), `*.pem`, `id_rsa*`/`id_ed25519*`/`id_ecdsa*`/`id_dsa*`, anything under `.ssh/`, `.aws/credentials`, `.aws/config`, `credentials.json`, `secrets.{yaml,yml,json,toml}`. Wired into `hooks/config.json` for windows/macos/linux. Documented in `hooks/README.md` § "Policy gate" with what it does, what it doesn't (it is not a sandbox), and how to scope an exception.
- **JSONL execution events trace (`00-execution-events.jsonl`).** Append-only, machine-readable log emitted by the orchestrator from each agent's status block. Schema: `pipeline.start/end`, `phase.start/end`, `gate.pass/fail` (Phase 1.5/3.5/3.6), `iteration.start`, `policy.deny`, `compaction.trigger` events, with fields `ts`, `event`, `feature`, `phase`, `agent`, `status`, `duration_ms`, `tokens_in`, `tokens_out`, `verdict`, `iteration`, `summary`, `extra`. Complements the existing markdown `00-execution-log.md` (human-readable) and `pipeline-metrics.json` (end-of-run aggregate). jq-friendly; survives compaction since it lives on disk. Implements Anthropic's *"wire tracing in on day one"*. Token fields enable cost tracking without SDK introspection — the orchestrator approximates from input/output sizes using the same heuristic as `tokens_estimated`.

### Added (pipeline gates and reconciliation)

- **Test-ratchet gate at Phase 3.5.** Tester's status block now reports `tests_count`, `tests_deleted`, and `tests_deleted_reason`. The orchestrator captures the baseline on the first iteration and compares on each subsequent iteration. Deletions with no reason or with forbidden patterns ("broken", "flaky", "couldn't make them pass") fail the gate and route back to `tester` with: "Restore the deleted tests and fix the underlying issue instead." Counts toward the max-3 iteration budget. Prevents the ICLR 2024 *"early victory problem"* where evaluators delete tests across iterations to make the suite green. Outcome recorded in `00-execution-events.jsonl` (`gate.pass` / `gate.fail` with `extra.tests_before` / `.tests_after` / `.tests_deleted`).
- **Phase 2.5 — Constraint Reconciliation (formalised).** The previous informal "orchestrator reconciles inline" behaviour for `[CONSTRAINT-DISCOVERED]` annotations now distinguishes trivial from non-trivial constraints. Trivial (cosmetic, semantic equivalents) keep the fast path. Non-trivial (changes to user-visible contract, behavioural promises, batch sizes that affect latency, or any constraint on a complex task) invoke `qa` in a new `reconcile` mode. `qa` decides per AC: keep / amend / drop, without rewriting AC itself. If 1+ AC drops, the orchestrator stops and confirms with the user before continuing — the mid-task requirement-change failure mode Cognition reported as dominant for Devin. New `qa` operating mode added to `agents/qa.md` parallel to `ratify-plan` and `define-ac`; output appends to `04-validation.md` under `## Reconciliation Decisions (Phase 2.5)`.
- **Phase 4.5 — Internal Review (advisory).** After Phase 4 (Delivery) and before Phase 5 (GitHub Update), the orchestrator invokes `reviewer` in a new `internal` mode that reviews the freshly-pushed diff locally and surfaces the top 3 highest-severity issues to the user. Does NOT publish to GitHub — verdict is advisory and never blocks delivery. Gated by diff size: skipped on diffs ≤50 lines AND ≤2 files, on hotfix single-file fixes; runs on complex / >50 lines / >2 files / security-sensitive. Cuts review-fatigue without replacing the human review (Cognition: *"the bottleneck shifted from writing code to reviewing it"*). New `reviewer` operating mode added alongside `fresh` / `update-body` / `reply`.

### Added (completion criteria, compaction, dispatch)

- **`done.yml` formal completion criteria.** Single, evaluable YAML file written by the orchestrator at three points (Phase 0b initial, Phase 3 fills tests/qa/security, Phase 3.5 fills AC counts and ratchet) and read by `delivery` at the top of Phase 4. Schema: `ac_count`, `ac_passed`, `tests_passing`, `tests_count`, `qa_verdict`, `security_findings_critical/high`, `all_ac_have_tests`, `test_ratchet_passed`, `acceptance_check_verdict`, `done` (computed), `done_reasons[]`. `delivery` aborts with `status: blocked` if `done == false`. Why not redundant with Phase 3.5: 3.5 is the runtime gate (does the pipeline progress?); `done.yml` is the durable record (audit, tooling, separate auditor). Both must agree — if 3.5 says proceed but `done.yml` evaluates to false, abort and surface the bug. Implements Anthropic's *"define completion criteria in external, testable files"*.
- **Mid-pipeline compaction trigger.** Phase 6's existing handoff prompt covers the inter-feature boundary; this adds the intra-feature boundary. When the cumulative orchestrator context (estimated cheaply from JSONL `tokens_in/out` + 5K overhead) exceeds ~40% of the effective window, the orchestrator expands `00-state.md` with a `## Rebuild Hints` section (current phase, iteration, hot context, session-doc pointers, exact next action) and prompts the user with `/compact` vs `/clear` options between phases — never mid-phase, never auto-deciding. Anti-spam: fires at most once per phase boundary; no re-prompt unless the budget grows by another 15 percentage points. Logged in `00-execution-events.jsonl` as `compaction.trigger`. Anchored to harness-design's finding that long-context scenarios collapse agent success past 40-50%.
- **`/background` skill for fire-and-forget dispatch.** New standalone skill (no orchestrator routing) for trivially scoped, fast-path tasks: typo fixes, version bumps, dependency upgrades, missing `loading.tsx`, copy changes. Eligibility gate (Phase 1) rejects anything that needs verification, has security surface, touches secrets/auth, requires tests to confirm, or has implicit AC. Phase 2 builds a single `claude -p ... --output-format stream-json --permission-mode acceptEdits --allowedTools "..." > /tmp/log 2>&1 &` command the user pastes into a new terminal or tmux pane. The skill does NOT run the command — the user owns the actual fire. The dispatched session inherits `~/.claude/` config including `policy-block.sh` PreToolUse hook, so destructive commands stay blocked even in the background. For multiple parallel tasks, `/tmux` remains the right tool.

### Added (Reviewability Contract — implementer + delivery + reviewer)

- **Reviewability Contract in `agents/implementer.md`.** Adds a new Non-Negotiable bullet alongside SOLID / Clean Code / DRY: functions ≤ 40 lines, ≤ 4 parameters, nesting depth ≤ 3; **golden-path structure** (validation/early returns up top, happy path linear, errors at the bottom); **one concern per commit** (no mixing refactor + feature, no mixing reformatting + functional change); comments only when the WHY is non-obvious (no comments that restate WHAT); test names describe behaviour (`returns_400_when_token_is_expired`, not `test_auth_1`). Phase 3 self-review gains a Reviewability sub-checklist mirroring the caps. The `02-implementation.md` template gains a `## Reviewability Exceptions` block: when a function legitimately needs to exceed a cap (long state machine, config builder where extraction would obscure intent), the reason is documented inline so the reviewer doesn't have to guess. Gate is "explained or under cap", not "under cap or hidden". Source: Cognition Devin 2025 review, ICLR 2024 cognitive-load research.
- **Reviewability size gate in `agents/delivery.md` (new Step 9d).** Before staging files, delivery checks the diff against the human-reviewer caps: `≤ 400 lines AND ≤ 8 files` passes silently; `400-1000 lines` or `8-20 files` requires a justification in `02-implementation.md` `## Reviewability Exceptions` (embedded in the PR body under `## Size justification`); `> 1000 lines` or `> 20 files` always aborts with a suggested split strategy (refactor first, feature second, each as its own PR).
- **Structured PR body in `agents/delivery.md` (Step 11.2 / 11.3).** Replaces the previous free-form template (Summary / Changes / Tests / Acceptance Matrix / DoD / Version) with a sectioned template optimised for the reviewer's mental model: **Main change** in the user's voice, **File map** grouped by intent, **How to review** with suggested reading order, **Risk and blast radius** with rollback plan, **Before / after** when behaviour visibly changes, **Acceptance Matrix** + **Definition of Done** + **Version** kept from the previous template, plus conditional sections for **Pre-PR Review** (paste from `04-internal-review.md` if Phase 4.5 ran) and **Size justification** (when Step 9d flagged the diff). Conditional sections are omitted entirely when not applicable — no empty headings. Devin reported this kind of restructuring as the difference between 34% and 67% merge rate.
- **Reviewability score block in `agents/reviewer.md`.** First thing the reviewer computes; goes at the top of `review_body` (in Spanish) before "Evaluación del Objetivo". Score tiers: **alta** (≤ 200 lines AND ≤ 4 files AND 0 functions over caps AND no refactor+feature mixing — 5-10 min review), **media** (200-400 lines OR 4-8 files OR 1-2 functions over caps OR minor mixing — 15-30 min), **baja** (> 400 lines OR > 8 files OR 3+ functions over caps OR significant mixing — 30-90 min, with an explicit "split before reviewing" recommendation). Score is informational — does NOT change `event` (APPROVE / REQUEST_CHANGES); a clean diff with low reviewability still merges, a tiny diff with one critical still gets REQUEST_CHANGES. Caps mirror the implementer's contract.

### Fixed (documentation drift)

- **Top-level `README.md`**: corrected counts ("18 agents, 30 skills" → "16 agents, 27 skills (3 of which are complex multi-file)"), added missing `acceptance-checker` row, broke out `gcp-cost-analyzer` into its own row instead of a generic "plus" footer, and updated the pipeline diagram to reflect Phase 1.5 (Plan Ratification), 3.5 (Acceptance Gate) and 3.6 (Acceptance Check).
- **`shared-knowledge/README.md`**: removed stale "to be built — see roadmap" caveat from the export/import flow; the tools live in `chromadb-mcp/` and are referenced consistently.
- **`hooks/README.md`**: removed leftover "binds three events" sentence — the default set is two events (Notification + PostToolUseFailure) since `Stop` was removed from the default.

### Added

- **Auto-verification gates before delivery.** The pipeline now has two redundant acceptance gates that prevent shipping when AC are not fully covered:
  - `agents/orchestrator.md` new **Phase 3.5 — Acceptance Gate**: between Verify and Delivery, the orchestrator re-reads `00-task-intake.md`, `03-testing.md`, `04-validation.md`, `04-security.md` and confirms every AC has both a passing test (in tester's AC Coverage) and a `PASS` (in qa's validation). On mismatch, routes back to implementer (still bounded by max 3 iterations) or aborts with `status: blocked` if AC counts diverge between docs.
  - `agents/delivery.md` new **Step 0 — Acceptance Gate**: re-verifies the same artifacts before any branch / commit. Aborts with `status: failed` if any AC is missing PASS, missing a test, or if security has unresolved Critical / High findings.
- **Definition of Done in delivery.** New `agents/delivery.md` Step 9b runs the project's quality gates (lint, typecheck, tests, build — discovered from CLAUDE.md or the project manifest) before staging files. Any failure aborts delivery.
- **Acceptance traceability matrix.** New `agents/delivery.md` Step 9c writes `session-docs/{feature-name}/acceptance-matrix.md` with one row per AC mapping to test (file:line), QA evidence (file:line) and security status. The matrix is embedded in the PR body (Step 11.2 / 11.3) so reviewers see acceptance coverage at a glance.

### Added (Anthropic harness-design principles applied)

- **Phase 1.5 — Plan Ratification (cheap loop guard).** New phase in `agents/orchestrator.md` between Design and Implementation. Invokes `qa` in new `ratify-plan` mode (added to `agents/qa.md`) with the AC list and the architect's Work Plan. The qa agent only checks coverage (does every AC map to at least one Work Plan step?), not code. If any AC is uncovered, routes back to architect before any code is written. Cost: ~3-5K tokens. Saves: an entire implementer + tester + qa + security iteration when the Work Plan was incomplete (~20-50K tokens). Skipped on `complexity: standard` with <4 AC. This is the "sprint contract" pattern from Anthropic's harness-design article.
- **Final-state handoff at end of Phase 6.** The orchestrator now writes a `## Final state — ready for handoff` block to `00-state.md` after KG save and surfaces a prompt instructing the user to run `/compact` or `/clear` before the next feature. Implements Anthropic's "context resets over compaction" pattern explicitly at feature boundaries. Without this, sessions running 3-4 features back-to-back accumulate 50-100K tokens of stale context.
- **Pipeline metrics expanded.** `pipeline-metrics.json` now includes per-phase `tokens_estimated`, `iterations.root_causes` with case classification (A/B/C/D), and `estimation_accuracy` (estimated vs actual minutes for planning-mode tasks). New phases (`ratify_plan`, `acceptance_gate`, `acceptance_check`) are tracked with their verdicts. Powers the "progressive harness simplification" workflow: lets you see, over time, which gates catch real bugs and which produce false alarms.

### Changed (cost-effectiveness gating)

- **Phase 3.6 (acceptance-checker) is now conditional.** Runs only when `complexity: complex`, when >3 files were touched across modules, when any verify iteration occurred, or when the user passes `--audit` explicitly. On simple changes (`complexity: standard`, ≤3 files, 0 iterations) it is skipped with a one-line log. Implements Anthropic's "evaluator is worth the cost only when the task sits beyond what the model does reliably solo" — for trivial fixes the existing Phase 3 + 3.5 gates are sufficient.
- **Agent-time sizing recalibrated for Opus 4.7 / Sonnet 4.6.** `agents/architect.md` (planning mode) tightens the XS/S/M/L bands (XS: 10-20 → 5-15 min, S: 20-45 → 15-30, M: 45-90 → 30-60, L: 90-180 → 60-150). Adds anti-sandbagging rules — explicit "default to LOW end", "do NOT add safety margins", "do NOT estimate as if you were a human team" — and named multipliers (×1.3 for new stack, ×1.5 for risky migration, ×2.0 for spike) that DO NOT stack. The pipeline-metrics `estimation_accuracy` field surfaces persistent over-estimation so the architect can self-correct over time.

### Changed (review-pr context hygiene)

- **`/review-pr` now reminds the user to run `/compact` after each review.** Each invocation accumulates 5-30K tokens in the main context (PR data, full diff, file lists from `gh` / `git` outputs, status blocks). Subagents die between PRs but the main context does not — successive reviews in the same session compound linearly. `skills/review-pr.md` Step 15 now includes a mandatory reminder block in the final response with an estimated token weight per review and an explicit `/compact` instruction. This is the cheapest way to keep multi-PR review sessions from bloating: zero infra, just discipline.

### Added (acceptance auditor)

- **New `acceptance-checker` agent (sonnet@medium).** Independent reviewer invoked between Phase 3.5 (orchestrator's acceptance gate) and Phase 4 (Delivery). Compares the **original spec** (the "Original Description" block written verbatim at intake) against the actually delivered artifacts (`02-implementation.md`, `03-testing.md`, `04-validation.md`, `04-security.md`). Catches three failure modes the existing gates can miss: (1) silent scope reduction (AC was rewritten to match what could be implemented, not what was asked), (2) implementation drift (code does what AC says but not what the user described in plain language), (3) coverage gaps in implicit non-functional requirements (perf, a11y, security). Returns a non-binding `verdict` (`pass` / `concerns` / `fail`) on its status block; the orchestrator decides whether to ship, iterate, or surface concerns to the user. Output: `session-docs/{feature-name}/06-acceptance-check.md`.
- **Phase 3.6 — Acceptance Check** added to `agents/orchestrator.md`. Runs once per pipeline (not per iteration), only after Phase 3.5 passes. The new agent is added to the team table, the roster in `agents/README.md`, and the canonical matrix enforced by `/lint` Check 7.

### Changed

- **Iteration routing now reads only `failure-brief.md`.** When Phase 3 verify fails, the orchestrator no longer re-reads `03-testing.md`, `04-validation.md`, or `04-security.md` in full (5-15K tokens each). Instead, `tester` / `qa` / `security` append a compact iteration entry to `session-docs/{feature-name}/failure-brief.md` as part of their Return Protocol when they fail. The orchestrator reads ONLY the brief to decide routing (Case A / B / C / D). Full session-docs remain available for debugging when the brief is unclear, but happy-path iteration touches only the brief.
- **Batch worktrees emit one-line events instead of copying `00-state.md`.** The Stop hook now writes `{task}|{status}|{summary}` (≤300 bytes) and PostToolUse writes `{task}|{phase}` (~50 bytes) to `/tmp/batch-results/`. Previously each event copied the entire `00-state.md` (5-15K tokens). The parent orchestrator's context now scales linearly at ~300 bytes per task instead of multiple kilobytes; if it needs more detail it opens the worktree's `00-state.md` on demand.

### Fixed

- **Phase 6 token-cost anti-pattern removed.** `agents/orchestrator.md` no longer calls `read_graph` from the Knowledge Save phase. The previous "Auto-consolidate check" loaded the entire knowledge graph (often 100K+ tokens) on every pipeline just to count entities — token cost scaled linearly with KG size. Dedup now relies exclusively on the targeted `search_nodes` call already done in step 2 (vector search, top-N, cheap regardless of graph size). Periodic whole-graph consolidation is surfaced to the user via `/memory consolidate` instead of running automatically.

### Added (earlier in this cycle)

- **Stack guardrails distilled from the knowledge graph.** Recurring pitfalls observed across past pipelines are now codified into the agent prompts so they are caught at design / implementation time, not at runtime:
  - `agents/implementer.md` Phase 0: NestJS + OpenTelemetry guardrail (SDK before `NestFactory.create()`, align the `@opentelemetry/*` family on upgrades, smoke-test runtime after major bumps, `Resource` removal in `@opentelemetry/resources` v2.x).
  - `agents/implementer.md` Phase 2 Frontend: Next.js + shadcn/ui + React guardrails (shadcn v3 vs v4 `asChild` → `render`, Next.js 16 `middleware.ts` deprecation, auto-fetching hook initial state, `next/dynamic({ ssr: false })` skeleton sizing, App Router `loading.tsx` per detail segment, Zustand selector reactivity).
  - `agents/tester.md` new "Common Testing Pitfalls (NestJS / Node)" section: TypeORM entity coverage cap, `setImmediate` mocking pattern, `error?.message || String(error)` branch coverage, env vars before `require()` in Koa/Express controller mocks, fake timers for `moment.utc()` and date-range boundary tests.
  - `agents/architect.md` new "Domain Heuristics" subsection: PostgreSQL high-volume time-series partitioning rules (no `synchronize: true`, partition key in every unique constraint, summary tables for full-history aggregations, TypeORM decimal transformer) and multi-currency / multi-country financial aggregation contract.
  - `agents/delivery.md` new Step 8c: API gateway re-sync notice for services behind Apigee / Kong / AWS API Gateway.

### Changed

- **Knowledge graph write policy hardened.** `agents/orchestrator.md` Phase 6 (Knowledge Save), `skills/memory.md` (consolidate / create paths), and `docs/kg-content-policy.md` now spell out concrete redaction rules with examples drawn from real past violations: no absolute paths with a user identifier (`C:/Users/<name>/...`), no PR / issue numbers, no developer names, `[project]` entities must be named after the bare repo. Each agent that can write to the KG runs a short pre-write checklist before calling `create_entities` / `add_observations`.
- **Earn the model AND the effort.** Reassigned the 15 agents along two dials: `model` (opus for analysis/coordination, sonnet for execution-against-plan) and `effort` (`max` for irreversible analysis, `high` for solid analytical work, `medium` as floor for everything else — `low` is forbidden by policy). Seven agents move to `sonnet` (`implementer`, `tester`, `delivery`, `diagrammer`, `d2-diagrammer`, `likec4-diagrammer`, `translator`); the other eight stay on `opus` with explicit effort levels. The canonical matrix lives in `agents/README.md` and is enforced by a new `/lint` check (Check 7).
- **`/lint` Check 7 added.** Validates that every agent's `model` + `effort` frontmatter matches the canonical matrix in `agents/README.md`, fails on `effort: low`, and warns on unknown agents.
- **`agent-builder.md` "Earn the model" section** rewritten to cover both `model` and `effort` dials and reference the canonical matrix.
- **Notifications default is now quiet.** Removed the `Stop` event from `hooks/config.json` (it fires on every Claude response and creates notification fatigue during active work). The default set is now `Notification` (idle / permission prompts) + `PostToolUseFailure` only. Developers who want a ping when long runs finish can opt in by following the "Opt-in: notify when Claude finishes a turn" section in `hooks/README.md`.

### Added

- **MIT License** (`LICENSE`) — repo is now under MIT, copyright 2026 Mario Gutierrez. `README.md` updated accordingly.
- Contributor README in each top-level system folder: `agents/`, `hooks/`, `skills/`, `chromadb-mcp/`. Each describes the file conventions, how to add or modify artifacts, and routing / runtime details. These READMEs are **not** copied into `~/.claude/` — the installer skips them.
- `chromadb-mcp/README.md` is now the **canonical reference** for every KG operation (view, edit, share, run the server, migrate), replacing scattered docs. Top-level `README.md` points to it.

### Changed

- `bin/install.py` now skips `README.md` files when copying, so contributor docs can live alongside the artifacts without polluting a developer's `~/.claude/`.

## [0.2.0] — 2026-04-22

### Added

- **Manifest-based safe updates.** The installer now writes `~/.claude/.claude-dev-team-manifest.json` tracking which files it installed and their hashes. On re-run, files whose current hash matches the manifest are safely overwritten with the new version (this is a clean update). Files modified locally are still reported as conflicts and left untouched. Adds an `updated` counter to the summary.
- **UTF-8 stdout** forced in `bin/install.py` so Unicode characters (em-dashes, etc.) render correctly in Windows terminals.

### Changed

- **Repo structure simplified.** Moved `hooks-config.json` → `hooks/config.json` (cohesion: all hooks material in one place). Removed `diagram.excalidraw` / `diagram_preview.png` (outdated visuals, will be redone in a future release). Removed `settings.json` from the repo (was personal to the original maintainer).
- **`README.md` rewritten** with installation instructions at the top, target OS and dependency requirements, and a tight overview of what the system ships. English throughout.
- **`docs/kg-content-policy.md` translated to English** to match the system-wide documentation convention.
- **`agents/README` removed** — redundant with `README.md` and out of date.

### Removed

- `settings.json` (personal) — also purged from git history.
- `diagram.excalidraw` and `diagram_preview.png` (obsolete).
- `agents/README` (redundant).

## [0.1.0] — 2026-04-22

Initial release of the `claude-dev-team` agent system distribution.

### Added

- **Installer.** Cross-platform Python installer at `bin/install.py` (PEP 723 inline metadata, zero third-party deps) with bootstrap scripts `bin/install.sh` (Unix / macOS) and `bin/install.ps1` (Windows). Copies agents, skills, hooks, and the ChromaDB MCP server into `~/.claude/`. Non-destructive: existing files with different hashes are reported as conflicts and never overwritten.
- **MCP registration.** Installer surgically merges `mcpServers.memory` and `mcpServers.context7` into `~/.claude.json` with a timestamped backup (`~/.claude.json.bak-YYYYMMDD-HHMMSS`). Prompts for `CONTEXT7_API_KEY` interactively or reads it from the environment.
- **Knowledge-graph MCP server** (`chromadb-mcp/`): stdio FastMCP server, optional SSE runner (`manage-server.sh`), web viewer (`viewer/app.py`), legacy migration tool (`migrate_knowledge.py`).
- **KG sharing.** `chromadb-mcp/export.py` dumps the local KG to JSON; `chromadb-mcp/import.py` merges a JSON into the local KG non-destructively (dedup observations, idempotent relations).
- **`shared-knowledge/` folder** as the agreed drop-off location for KG exports, with a README describing the workflow.
- **KG content policy** (`docs/kg-content-policy.md`) — technical memory only; no personal data, credentials, client/stakeholder info, or volatile references.
- **Policy filter in `orchestrator.md`** Phase 6 (Knowledge Save) enforcing the policy on every `create_entities` / `add_observations` call.
- **macOS notification hook** (`hooks/notify-mac.sh`) for parity with existing Linux and Windows hooks. `hooks-config.json` gained a `macos` section.

### Required dependencies

- `uv` — Python toolchain manager (runs installer and MCP server).
- `gh` — GitHub CLI (used by several skills).
- **context7 API key** — for library docs retrieval.

[Unreleased]: https://github.com/valianx/team-harness/compare/v3.20.5...HEAD
[3.20.5]: https://github.com/valianx/team-harness/compare/v3.20.4...v3.20.5
[3.10.0]: https://github.com/valianx/team-harness/compare/v3.9.0...v3.10.0
[2.138.0]: https://github.com/valianx/team-harness/compare/v2.137.0...v2.138.0
[2.131.0]: https://github.com/valianx/team-harness/compare/v2.130.1...v2.131.0
[2.15.1]: https://github.com/valianx/team-harness/compare/v2.15.0...v2.15.1
[2.15.0]: https://github.com/valianx/team-harness/compare/v2.14.0...v2.15.0
[2.14.0]: https://github.com/valianx/team-harness/compare/v2.13.1...v2.14.0
[2.13.1]: https://github.com/valianx/team-harness/compare/v2.13.0...v2.13.1
[2.13.0]: https://github.com/valianx/team-harness/compare/v2.12.1...v2.13.0
[2.12.1]: https://github.com/valianx/team-harness/compare/v2.12.0...v2.12.1
[2.12.0]: https://github.com/valianx/team-harness/compare/v2.11.1...v2.12.0
[2.11.1]: https://github.com/valianx/team-harness/compare/v2.11.0...v2.11.1
[2.11.0]: https://github.com/valianx/team-harness/compare/v2.10.2...v2.11.0
[2.10.2]: https://github.com/valianx/team-harness/compare/v2.10.1...v2.10.2
[2.10.1]: https://github.com/valianx/team-harness/compare/v2.10.0...v2.10.1
[2.10.0]: https://github.com/valianx/team-harness/compare/v2.9.4...v2.10.0
[2.9.4]: https://github.com/valianx/team-harness/compare/v2.9.3...v2.9.4
[2.9.3]: https://github.com/valianx/team-harness/compare/v2.9.2...v2.9.3
[2.9.2]: https://github.com/valianx/team-harness/compare/v2.9.1...v2.9.2
[2.9.1]: https://github.com/valianx/team-harness/compare/v2.9.0...v2.9.1
[2.9.0]: https://github.com/valianx/team-harness/compare/v2.8.0...v2.9.0
[2.8.0]: https://github.com/valianx/team-harness/compare/v2.7.0...v2.8.0
[2.7.0]: https://github.com/valianx/team-harness/compare/v2.6.0...v2.7.0
[2.6.0]: https://github.com/valianx/team-harness/compare/v2.5.1...v2.6.0
[2.5.1]: https://github.com/valianx/team-harness/compare/v2.5.0...v2.5.1
[2.5.0]: https://github.com/valianx/team-harness/compare/v2.4.1...v2.5.0
[2.4.1]: https://github.com/valianx/team-harness/compare/v2.4.0...v2.4.1
[2.4.0]: https://github.com/valianx/team-harness/compare/v2.3.0...v2.4.0
[2.3.0]: https://github.com/valianx/team-harness/compare/v2.2.0...v2.3.0
