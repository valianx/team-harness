# Pi runtime

For Pi operators using Team Harness skills in their current session.

## Install and maintain

Use Pi 1.3.0 with Node 22.19 or newer. Install the Git package with
`pi install git:github.com/valianx/team-harness`, or a checked-out directory with
`pi install /absolute/path/to/team-harness`. Add `--local` for a project declaration;
Pi requires project trust before loading it. A Git tag or commit can pin the source.

Pi owns the package declaration and resource discovery. Use `/reload` to activate
changed resources, `pi update <source>` to reconcile that package, and
`pi remove <source>` to unregister it. Pinned references remain pinned.
Use `/skill:th-setup` only to customize TH preferences. Workflow names have the `th-` prefix,
for example `/skill:th-spec` and `/skill:th-review-pr`.

## Select the workspace

TH preferences live at `${PI_CODING_AGENT_DIR:-~/.pi/agent}/.team-harness.json`.
Pi and TH helpers use the same selected directory. Existing settings and unrelated
values are preserved by maintenance; reads do not rewrite the file.

`workspace-mode` accepts `local`, `obsidian` or `gpt-space`. Retained effort
bindings take precedence over later global changes. A Space effort remains beneath
its verified `workspace` container. Pi needs its own native Space capability:
another host's connection does not supply it. Missing access preserves the locator
and reports the unavailable operation; it does not create a local replacement.

## Native execution

The current session runs the skills with Pi's selected model, thinking level
and permissions. An explicitly chosen native extension can provide separate
execution when a task needs it.

Use the read-only `th_workspace_context` tool to inspect the retained binding
and workspace preference. Older TH worker commands and settings have been
retired. Existing worker history and settings remain available as local data.
Use Pi's native session commands to inspect prior conversations.

## Provider methods and verification

Selected TEA/BMAD and Superpowers methods keep their upstream ownership.
Setup checks their actual Pi discovery in the selected directory. A default-root
installation alone does not prove activation under `PI_CODING_AGENT_DIR`.

Workspace tests cover retained bindings and safe preferences. The native
package test uses an isolated Pi directory and exercises installation, discovery,
reload, update and removal with handled fixture commands. It makes no model
requests. See [testing](./testing.md).
