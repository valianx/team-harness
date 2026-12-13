# Update Team Harness in Pi

For a TH update, execute [selected TH dependency maintenance](../spec/references/dependency-maintenance.md)
from the validated resulting snapshot as an independent pass before the final report.
Use the consuming operator’s active project/host selections, not this repository’s
development dependencies. Keep dependency outcomes separate from native TH update
and activation evidence; continue independent authorized work after partial failure.

For the explicit `cloudflare-security` target, follow
[Cloudflare security](../cloudflare-security/SKILL.md) with the `update` operation
and requested scope. Complete this provider route before TH maintenance and
continue the TH flow only when TH update was also requested.

Maintain the selected Pi-owned TH package. Bind its existing source, scope,
absolute package root and active Pi agent directory from native discovery;
preserve unrelated packages, settings, authentication, model and thinking.
An explicit version/ref remains fixed for this operation.

Use `pi list` when the installation identity is not already known. For the
installed source, use Pi's targeted `pi update <installed-source>` command.
Do not run a bare `pi update` to update TH: that updates Pi itself. Avoid
all-package update flags for a TH-only request. A pinned Git tag/commit remains
pinned; reconciliation does not select a newer ref. Changing the selected ref
uses Pi's supported package-source maintenance at the same selected scope.
Keep the old source identity available for recovery until the replacement is
verified; do not register duplicate TH sources or remove unrelated entries.

Local packages are live directories. Their source owner prepares an authorized
revision in that checkout; a Pi update acknowledgement does not prove that a
local checkout advanced. Do not substitute a Go/Claude/Codex/OpenCode installer,
run another host's updater or silently migrate installation ownership.

From the validated resulting package root, under the selected Pi environment,
run:

```text
node <package-root>/runtime/pi/settings.mjs ensure --version <package-version>
```

Verify the returned settings path is `<native-agent-dir>/.team-harness.json`.
Maintenance preserves existing selectors, conflicts, destination IDs and
opaque values. Settings and sessions from the old TH worker feature remain on
disk. Pi owns model preferences and any separately enabled delegation.
Report invalid preferences and incomplete maintenance as diagnostics. The update
leaves remote Pages untouched.

When the operator selected an upstream provider update, use only its owner and
Pi route from [upstream tools](../spec/references/upstream-tools.md), preserving
its selected root/scope. Maintain only selected TH dependencies through the
shared maintenance pass; preserve unrelated providers. Check installed, discoverable and usable
states independently.

After the selected package is current, follow [Pi reload](../reload/SKILL.md).
Keep live activation observations in diagnostics. Report the actual version/source,
settings reconciliation and failed operations that need operator action. Ordinary
summaries omit activation-verification commentary and speculative restart advice.
After every successful update, including an already-current package on any OS,
include one reminder: `Remember to run /reload in other open Pi sessions before
continuing with TH.` No knowledge of other sessions is required; do not reload them.
