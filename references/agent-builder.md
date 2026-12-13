# Authoring skills and native agent instructions

Package a reusable user-facing action as a skill and its longer methods as
focused Markdown references. Write native agent instructions when the operator
asks to configure a separate agent in the target client.

## Design

1. Identify the user request, the expected outcome and relevant boundaries.
2. Read relevant examples and official native configuration documentation when
   creating a client-specific file. Respect the operator's selected model, tools
   and permissions.
3. Describe the steps, useful inputs, decision points and output. Keep optional
   examples and detailed methods in linked references.
4. Prefer one source for each shared method. Check for an existing skill before
   adding another discovery entry.
5. Validate target file placement, metadata, referenced paths and ordinary
   runtime discovery. Preserve existing settings and unrelated workflows.

## Evaluation

Use a representative request and an out-of-scope or ambiguous case. Inspect
actual output and effects. For a live comparison, explicitly select the
revisions, cases, runtime, model and trial count. Compare matched conditions.

## Return Protocol

Report the outcome, changed paths, verified behavior and material limits. Link
supporting instructions or evaluation evidence when useful.
