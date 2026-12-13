# codex-runtime-parity Specification

## Purpose
Use Team Harness workflows through Codex with native model selection, permissions and activation. Keep installed skills and their resources usable across supported platforms.

## Requirements

### Requirement: Generated package synchronization removes retired owned assets
Synchronization SHALL remove obsolete files from wholly generated package projections and its check mode SHALL report their presence. Cleanup SHALL remain confined to generated ownership and preserve unrelated operator content.

#### Scenario: A canonical skill or reference is removed
- **WHEN** its previous generated copy remains in the packaged projection
- **THEN** check mode reports drift and synchronization removes that stale copy.

### Requirement: Sandbox diagnosis distinguishes shadowing from stale sessions
When an actual workspace access fails, TH SHALL identify the target and use available native configuration or host evidence to distinguish project configuration, permission refusal and stale activation. It SHALL NOT infer a required policy value or restart solely from missing evidence, a directory's absence or a different operator preference.

#### Scenario: A pre-#601 tree shadows the global roots
- **WHEN** available evidence shows project configuration shadows an intended workspace permission
- **THEN** TH reports that concrete cause and a scoped native remedy without rewriting global policy or entering a restart loop

#### Scenario: Activation evidence is unavailable
- **WHEN** the host cannot prove whether a changed setting is active
- **THEN** TH reports activation as unverified and does not prescribe restart without a demonstrated need

### Requirement: Codex uses native execution permissions
The Codex plugin SHALL ship no TH PreToolUse permission interceptor or exclusive guard launcher. Setup, update and reload SHALL consider retired hook assets unnecessary and SHALL preserve the operator's native permission settings, configured models and native agents. Documentation SHALL NOT claim the native policy is identical to the removed TH checks.

#### Scenario: A tool call runs with the updated plugin
- **WHEN** Codex evaluates a tool call after loading the updated distribution
- **THEN** native runtime permissions decide execution without a TH guard response

#### Scenario: Installation verification checks the updated release
- **WHEN** no retired hook manifest or launcher exists
- **THEN** verification succeeds based on retained components and does not request a repair or restart for removed assets

### Requirement: Setup discovers skills with native defaults

#### Scenario: Fresh installation
- **WHEN** the operator configures a newly installed plugin
- **THEN** workflows load in the current chat with the native settings and skill resources

#### Scenario: Upgrade from a managed roster
- **WHEN** setup or update finds unchanged Team Harness role files from a recognized release in the active Codex home
- **THEN** the migration removes the matching files while preserving custom roles and configuration

### Requirement: Setup preserves native policy and workspace preferences
Ordinary Codex setup and generated project configuration SHALL leave global sandbox,
approval, network and writable-root decisions to the operator and native runtime.
TH SHALL retain skill discovery, voice, language and workspace/Obsidian preferences. Workspace
selection SHALL preserve structured settings and resolve through the shared
three-mode workspace mechanism; writing remains subject to native permissions.
Only authorized setup SHALL persist the active runtime's native preferences and
non-secret `workspace-space-id` and `workspace-container-page-id`, after actual
native destination verification. Remote setup SHALL validate the whole selected
destination and SHALL report configured, accessible, readable and writable results
separately, including partial readiness when a remote result exists but local
persistence fails. It SHALL preserve unrelated settings, native policy, runtime
roots and existing import authorization. Update SHALL change owned metadata
without contacting Pages or moving context.

Remote mode SHALL require the delivering release and a host with actual native
Space capability. Unsupported hosts SHALL retain its configuration and identity
and report unavailable capability. TH SHALL NOT claim that older readers support
the new selector or that another host has working activation, read, write or
continuation without evidence.

#### Scenario: Setup runs with custom native policy
- **WHEN** setup saves collaboration preferences
- **THEN** it preserves native execution-policy values, including absent values, and does not add cache or vault roots to global permissions

#### Scenario: Obsidian is selected
- **WHEN** the operator configures an existing vault and a valid TH subfolder
- **THEN** TH retains that destination and creates workflow artifacts there only through an authorized native write without requiring a global policy rewrite

#### Scenario: Native remote setup verifies its destination
- **WHEN** authorized setup selects `gpt-space`
- **THEN** Main verifies the actual Space root, container ID/title/parent/membership and observed access through native operations before persisting both opaque IDs in active-runtime settings, and reports configuration and access/read/write results separately

#### Scenario: Remote destination data is incomplete or invalid
- **WHEN** the selected remote configuration lacks either required ID or fails whole-destination validation
- **THEN** setup reports the missing or invalid destination and leaves existing configuration bytes unchanged rather than silently selecting local

#### Scenario: Update encounters remote settings
- **WHEN** update or metadata convergence runs with a remote preference, conflict or incomplete destination
- **THEN** it preserves the selection, IDs and unrelated nested settings, diagnoses the state and neither contacts Pages nor moves context

#### Scenario: A host or older installation cannot use remote mode
- **WHEN** the runtime lacks current native Space capability or predates the delivering release
- **THEN** TH states the minimum release and capability boundary, preserves existing remote identity on supported readers and makes no older-reader forward-support or unverified cross-host execution claim

### Requirement: An independent review uses a separate native assignment

For a requested independent local review, use the relevant instructions in a
native read-only assignment when available. Preserve the selected model and
reasoning settings. Report unavailable independent coverage and distinguish it
from verification performed by the current chat.

### Requirement: Shared setup asset checks respect native filesystem modes
Skill synchronization SHALL compare shared setup asset content on every supported platform. It SHALL check the executable mode on POSIX filesystems and SHALL NOT report stale assets solely because native Windows does not expose that POSIX mode.

#### Scenario: Matching content on Windows
- **WHEN** the distributed setup asset has the expected bytes on native Windows
- **THEN** the check succeeds without requiring POSIX executable bits

#### Scenario: Changed content
- **WHEN** a distributed setup asset differs from its canonical bytes
- **THEN** the check reports drift on both Windows and POSIX

#### Scenario: Wrong executable mode on POSIX
- **WHEN** a matching distributed setup asset loses its expected executable mode on POSIX
- **THEN** the check reports mode drift

#### Scenario: A checkout has a group-writable umask
- **WHEN** matching source and distributed setup assets retain their owner-executable bit with mode 0775 rather than 0755
- **THEN** synchronization and its check mode accept them without changing ownership or requiring exact permission equality
