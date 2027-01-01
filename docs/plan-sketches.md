# Plan sketches

The [sketch skill](../skills/sketch/SKILL.md) owns applicability and delivery.
Present a data model before database changes and a wireframe before frontend
implementation in every workflow. Reuse accurate previews and existing
authorization. Other views are selected by the question or the user's request.

The data model covers affected entities, fields, relationships and constraints,
including data-only migrations. Explain the requirement, producer and consumer
of each proposed field, reuse or derivation alternatives, and migration effects.
The wireframe shows affected screens, interactions and relevant states.
Implementation and validation compare the delivered surface with these decisions.

Keep text sketches in the bound Page or workspace. File workspaces may use
Markdown tables, examples and Mermaid. A low-fidelity UI preview can use
self-contained semantic HTML with inline grayscale styles and no scripts or
external resources. Link useful sketches from the existing plan and retain
material decisions there. A sketch-only request ends at design.

## Repository conventions

Workspace preview formats do not determine product file formats. Preserve each
repository's established filenames, structure and conventions. An existing
OpenAPI file retains its JSON or YAML format. API examples in a workspace sketch
are decision aids and do not replace the repository's maintained contract.

## Earlier workspaces

Historical classification booleans, fixed sketch sets, seed artifacts and gate
procedures are retired. Read useful existing previews without rebuilding those
mechanisms. Earlier definitions remain in
[Git history](https://github.com/valianx/team-harness/blob/bcad7b609c78f2fd29913de89374c200bf94db52/docs/plan-sketches.md).
