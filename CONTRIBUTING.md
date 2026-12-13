# Contributing to Team Harness

Team Harness provides shared development workflows for the native agents of
Claude Code, Codex, OpenCode, and Pi. This guide covers how to propose a change.
Repository instructions live in
[`AGENTS.md`](./AGENTS.md), with publication rules in the
[working agreements](./docs/working-agreements.md). This document summarizes
them and shows you the contribution flow.

## Contributing with native tools

Team Harness workflows are optional contributor tools. The native general agent
can invoke the selected skill without a replacement output style. To contribute a change you only need
`git`, a GitHub account, and (recommended) the `gh` CLI. The free verification
suite runs with `bash`, `python3`, and `uv`.

## Fork-PR flow (outside contributors)

If you are not a collaborator on `valianx/team-harness`, contribute via a fork:

1. **Fork** `valianx/team-harness` to your own account (GitHub UI → "Fork", or
   `gh repo fork valianx/team-harness --clone`).
2. **Clone** your fork:
   `git clone https://github.com/<you>/team-harness.git`
3. **Add upstream** so you can stay in sync:
   `git remote add upstream https://github.com/valianx/team-harness.git`
4. **Branch** from an up-to-date `main` using the repo's naming convention:
   `git checkout main && git pull upstream main`
   `git switch -c feat/<kebab>` (or `fix/`, `chore/`, `docs/`, `refactor/`).
5. **Make your change** and commit with a
   [conventional-commit](https://www.conventionalcommits.org/) message:
   `git commit -m "feat(area): short description"`
6. **Push to your own fork:**
   `git push -u origin feat/<kebab>`
7. **Open a PR against upstream:**
   `gh pr create --repo valianx/team-harness --base main`
   (or use the GitHub UI "Compare & pull request" button).

> A direct `git push` to `valianx/team-harness` returns a 403 unless you are a
> collaborator — that is expected. The fork-PR flow above is the path for outside
> contributors.

**Collaborators** with write access may skip the fork and branch directly in the
upstream repo, but still open a PR — no one pushes to `main` directly.

## Working rules

These summarize [`AGENTS.md`](./AGENTS.md#working-here) and the
[working agreements](./docs/working-agreements.md).

- **Branch naming:** use a task branch, including the native host's `codex/` prefix or the repository's `feat/`, `fix/`, `chore/`, `docs/`, `refactor/` conventions.
- **Conventional commits:** `feat(area): …`, `fix(area): …`, `docs(area): …`, etc.
- **Never push to `main`** — every change ships via pull request.
- **Changelog:** write the versioned section in the implementation PR. Fragments
  remain available for explicitly grouped release batches.
- **Distributed-asset version bump:** if your change touches `agents/`, `skills/`,
  `hooks/`, or another distributed runtime input, bump the shared version
  across the sites listed in the [working agreements](./docs/working-agreements.md).
  Pure contributor documentation and governance changes keep the current version.
- **Tests green before you push:** run `bash tests/run-all.sh` — it must exit 0.
- **Never commit secrets** — tokens, API keys, `.env` files, certificates, private keys.

Follow [`AGENTS.md`](./AGENTS.md#validation-and-delivery) for validation and
delivery, and the [working agreements](./docs/working-agreements.md) for the
complete publication rules.

## Cross-runtime development

A shared workflow starts in [`skills/`](./skills), including its references and
scripts. Edit shared role semantics and model metadata in [`agents/`](./agents).
Use the runtime sources below for behavior specific to one client.

| Client | Where to edit runtime-specific behavior | Where to verify the result |
|---|---|---|
| Claude Code | Edit native plugin wiring in `.claude-plugin/` and retained TypeScript hooks in `hooks/`. The plugin reads the shared roles and skills directly. | Check the tagged plugin tree and the hook registration suite. [Lifecycle guide](./docs/lifecycle.md) |
| Codex | Edit role instructions in `runtime/codex/instructions/` and the roster in `runtime/schema/codex-agents.json`. Edit the authored skill overrides listed in `codexOverrides` in the plugin. | Check skills under `plugins/team-harness/skills/` and generated TOML under both `.codex/agents/` and the plugin's `skills/setup/assets/agents/`. [Codex checks](./docs/codex-runtime.md#verify) |
| OpenCode | Edit authored skill overrides listed in `opencodeOverrides` and native agent transformations in `cmd/install/manifest_registry.go`. | Check `installer-assets/opencode-skills/`, `installer-assets/opencode-resources.json`, and the installer tests. [OpenCode projection guide](./docs/opencode-distribution-roadmap.md#agent-and-skill-projection) |
| Pi | Edit skill body overrides under `runtime/pi/skill-overrides/` and the native extension in `runtime/pi/`. | Check `installer-assets/pi-skills/`, the worker catalog `runtime/pi/agents.json`, generated prompts under `installer-assets/pi-agents/`, and the Pi suites. [Pi verification](./docs/pi-runtime.md#provider-methods-and-verification) |

The [skill synchronizer](./tools/codex-runtime/sync-skills.mjs) builds the Codex,
OpenCode, and Pi skill trees while preserving the authored overrides. Use the
[synchronization commands](./AGENTS.md#validation-and-delivery) after changing its
inputs. For example, a shared change to
[`architecture-proposal`](./skills/architecture-proposal/SKILL.md) starts in its
source `SKILL.md`. The synchronizer writes `SKILL.md` and `canonical.md` in the
skill directory of each distribution, plus `agents/openai.yaml` for Codex.

For an installed Codex specialist, carry semantic changes into its role
instructions. After changing canonical role metadata, Codex role instructions,
or the Codex roster, run `$sync-codex-agents` in Codex, or use these commands.

```bash
node tools/codex-runtime/generate.mjs
node tools/codex-runtime/generate.mjs --check
node tools/codex-runtime/test_generate.mjs
```

Commit the generated Codex outputs. After changing a role used by Pi, run
`node tools/pi-runtime/generate.mjs` and repeat it with `--check`.

For opencode, most existing surfaces remain cross-harness with no extra work —
agents, skills, and rules (`AGENTS.md`, with native `CLAUDE.md` compatibility)
are read as documented by that runtime. Two rules apply when a change touches
its runtime-specific surfaces:

- **Retained context and observation remain a Claude Code surface.** Do not add
  a Team Harness policy-hook layer to Codex or OpenCode; use each host's native
  permissions and approvals instead. TypeScript remains canonical only for
  retained Claude runtime assets.
- **Project this repo's own assets between harness formats** with the repo-local
  `/harness-migrate <to-opencode|to-claude-code>` command (`tools/harness-migrate/`)
  — never by hand-editing frontmatter. It is a contributor tool, not a distributed
  asset.

Background and the per-asset-type process:
[`docs/opencode-migration-guide.md`](./docs/opencode-migration-guide.md).

## Agent and workflow changes

Follow the current selected skill and
[`AGENTS.md`](./AGENTS.md#purpose-and-workflows):

- Give delegated specialists bounded tasks, explicit ownership, and the selected workspace.
- Treat independent findings as evidence; the coordinator evaluates recommendations and verifies corrections.
- Keep canonical roles, runtime adapters, and affected workflow references consistent; generate distributed copies.

## Verifying your change

```
bash tests/run-all.sh
```

This runs the repository's structure and frontmatter suites. CI runs the same
command on every PR. See [`docs/testing.md`](./docs/testing.md) for the suite registry.

Before simplifying a workflow, check the [behavior baseline](./docs/benchmarks/behavior-baseline.md).
Update its affected contracts and tests together when behavior changes.

Before publishing a committed candidate, run the same release check as CI:

```bash
node tools/codex-runtime/version-preflight.mjs --base origin/main --head HEAD
```

Fetch the selected base first. Distributed inputs, including embedded OpenCode
payloads and published bootstrap scripts, require consistent increasing SemVer
in the publishable X.Y.Z format and a matching changelog. Installer testdata
fixtures alone require no bump. The check reads committed content and preserves local
completion without a PR.

### Verifying gh-fallback paths locally

To smoke-test the graceful degradation introduced in v2.10.0 without needing to actually uninstall `gh`:

1. Set `has_gh=false` in your test by temporarily running with a dummy `GH_TOKEN` and no `gh` auth (e.g., `GH_TOKEN="" gh auth logout --hostname github.com` in a scratch env).
2. In a Claude Code session, run `/issue #N` for a real issue number on a public GitHub repo — the skill should fetch the issue via the `curl` Tier A fallback and report "gh CLI unavailable. Fetched issue #N via the GitHub REST API instead."
3. For Tier B write paths, run `/deliver` on a feature branch — if `GH_TOKEN` is set, it should attempt a curl PR creation; if not, it should emit the compare URL and a body file, then report `blocked-manual-push`.
4. For Tier D (project board), verify the orchestrator logs "Project board update skipped — gh CLI unavailable" rather than erroring out.

This is a manual smoke test. No automated suite covers agent/skill prose — see README.md § "What gets a test" for why prose assertions are not registered.

## Release process

The release flow is operator-side. The coordinator's deterministic publication mechanics bump the declared version sites and add a `[X.Y.Z]` block to `CHANGELOG.md`; Delivery only drafts publication prose. Neither path runs `git tag` — the human decides when to publish.

After a PR merges:

```bash
git checkout main && git pull origin main
git tag -a vX.Y.Z -m "Release vX.Y.Z — short description"
git push origin vX.Y.Z
```

The tag push triggers `release.yml` (builds 5 cross-compiled binaries → GitHub Releases) and `pages.yml` (publishes the three bootstrap scripts to GitHub Pages on `release: published`).

Pre-requisite (one-time, repo-level): repo Settings → Pages → Source = **GitHub Actions** + an environment named `github-pages` configured to allow deployments from the relevant tags / branches.

## Reporting issues

- **Bugs / features / questions about the repo:** open a
  [GitHub issue](https://github.com/valianx/team-harness/issues/new/choose) using
  one of the templates.
- **Problems with the `th` plugin specifically** (an agent, a skill, a gate): the
  convenience path is `/th:report-issue <bug|feature|docs|question> "<summary>"`
  from inside Claude Code — it builds the issue with the right pattern and an
  environment block. Plain GitHub issues are equally welcome.

## Code of Conduct

This project follows the [Contributor Covenant](./CODE_OF_CONDUCT.md). By
participating you agree to uphold it.

## Security

Do not open public issues for security vulnerabilities. See
[`SECURITY.md`](./SECURITY.md) for private reporting.
