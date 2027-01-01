package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// PlannedFile is a file action in the computed diff.
type PlannedFile struct {
	Component    string // component id that owns this file
	TemplatedDst string // {config_root}-prefixed destination path
	ConcreteDst  string // resolved concrete destination path
	ConfigKeys   []string
	OwnedFiles   []string
	SrcData      []byte // embedded source bytes
	SrcHash      string // sha256 of src bytes
	DstHash      string // sha256 of on-disk bytes (empty when absent)
}

// OwnedItem is a ledger-owned item scheduled for removal.
type OwnedItem struct {
	Component  string
	Files      []string // concrete paths
	ConfigKeys []string // bare dotted key names
}

// PlanDiff is the pure, write-nothing diff produced by ComputePlan.
type PlanDiff struct {
	ToCreate        []PlannedFile // file absent at dest
	ToUpdate        []PlannedFile // file present, hash differs
	ToSkipHashMatch []PlannedFile // file present, hash matches (idempotent skip)
	ToRemove        []OwnedItem   // ledger-owned components not in selected set
	ToRecord        []PlannedFile // unchanged component whose ownership metadata needs repair
	LedgerErrors    []ledgerError // surfaced for operator review (SEC-06)
}

// ComputePlan reads manifests and the ledger, then buckets each file into
// to-create / to-update / to-skip-hash-match / to-remove. It writes nothing.
// LedgerErrors from readLedger are carried into the diff so the operator sees
// integrity problems in the dry-run (SEC-06 binding).
//
// The optional runtime transform runs before comparison so plan and apply
// operate on the exact same bytes.
func ComputePlan(
	modules []ModuleManifest,
	components []ComponentManifest,
	selected []string,
	placer Placer,
	embeddedFS fs.FS,
	transform func(src []byte, kind, sourcePath string) ([]byte, error),
) (PlanDiff, error) {
	selectedSet := make(map[string]bool, len(selected))
	for _, s := range selected {
		selectedSet[s] = true
	}

	// Build a quick lookup for components by id.
	compByID := make(map[string]ComponentManifest, len(components))
	for _, c := range components {
		compByID[c.Component] = c
	}

	var diff PlanDiff

	// Read the ledger; collect errors for the diff surface (SEC-06).
	ledgerEntries, ledgerErrs := readLedger()
	diff.LedgerErrors = ledgerErrs

	// Compute ToRemove: ledger-owned components no longer in the selected set.
	// Use the LAST install/update entry per component as the authoritative owner.
	lastOwned := latestOwnership(ledgerEntries)
	for compID, owned := range lastOwned {
		if selectedSet[compID] {
			continue // still selected — not a removal candidate
		}
		if !isRetirableLedgerComponent(compID, owned, placer) {
			diff.LedgerErrors = append(diff.LedgerErrors, ledgerError{Line: 0, Reason: fmt.Sprintf("ledger component %q is neither currently managed nor an explicitly retired plugin component", compID)})
			continue
		}
		item := OwnedItem{Component: compID}
		for _, tpl := range owned.Files {
			item.Files = append(item.Files, resolveTemplatedPath(tpl, placer))
		}
		item.ConfigKeys = owned.ConfigKeys
		diff.ToRemove = append(diff.ToRemove, item)
	}

	// Compute ToCreate / ToUpdate / ToSkipHashMatch for selected components.
	for _, compID := range selected {
		c, ok := compByID[compID]
		if !ok {
			return PlanDiff{}, fmt.Errorf("plan: selected component %q has no manifest", compID)
		}

		// Read source bytes from embedded FS.
		srcData, err := fs.ReadFile(embeddedFS, c.Source)
		if err != nil {
			return PlanDiff{}, fmt.Errorf("plan: cannot read source %q for component %q: %w", c.Source, compID, err)
		}

		if transform != nil {
			srcData, err = transform(srcData, c.Kind, c.Source)
			if err != nil {
				return PlanDiff{}, fmt.Errorf("plan: transform component %q (source %q): %w", compID, c.Source, err)
			}
		}

		srcHash := hashBytes(srcData)
		var firstPlanned *PlannedFile
		componentChanged := false

		for _, tpl := range c.Emits.Files {
			dst := resolveTemplatedPath(tpl, placer)
			pf := PlannedFile{
				Component:    compID,
				TemplatedDst: tpl,
				ConcreteDst:  dst,
				ConfigKeys:   c.Emits.ConfigKeys,
				OwnedFiles:   c.Emits.Files,
				SrcData:      srcData,
				SrcHash:      srcHash,
			}
			if firstPlanned == nil {
				copy := pf
				firstPlanned = &copy
			}

			var dstHash string
			if compID == opencodeGuideComponent {
				// A matching hash must not adopt a linked native instruction file.
				err = lstatWalkForWrite(dst, placer.ConfigRoot())
				if err == nil {
					var data []byte
					data, err = readLeafNoFollow(dst)
					dstHash = hashBytes(data)
				}
			} else {
				dstHash, err = hashFile(dst)
			}
			if os.IsNotExist(err) {
				diff.ToCreate = append(diff.ToCreate, pf)
				componentChanged = true
				continue
			}
			if err != nil {
				return PlanDiff{}, fmt.Errorf("plan: cannot hash destination %q: %w", dst, err)
			}
			pf.DstHash = dstHash
			if dstHash == srcHash {
				diff.ToSkipHashMatch = append(diff.ToSkipHashMatch, pf)
			} else {
				// A same-name Codex custom agent that is not proven as ours by this
				// runtime/root's ledger belongs to the operator. Refuse to replace it.
				if placer.Runtime() == "codex" {
					owned, wasOwned := lastOwned[compID]
					if !wasOwned || !ownershipTagsEqual(owned, c.Emits) {
						return PlanDiff{}, fmt.Errorf("plan: refusing to overwrite unowned Codex agent %q; move or rename the conflicting file, then retry", dst)
					}
				}
				diff.ToUpdate = append(diff.ToUpdate, pf)
				componentChanged = true
			}
		}
		if !componentChanged && firstPlanned != nil && !ownershipTagsEqual(lastOwned[compID], c.Emits) {
			diff.ToRecord = append(diff.ToRecord, *firstPlanned)
		}
	}

	return diff, nil
}

func isRetirableLedgerComponent(component string, owned OwnershipTags, placer Placer) bool {
	if component == "agent-init" {
		// Renamed to agent-init-project in v3.6.1.
		return ownershipTagsEqual(owned, OwnershipTags{Files: []string{"{config_root}/agents/init.md"}})
	}
	if placer.Runtime() == "opencode" {
		if retiredPath, retired := retiredOpencodeComponents[component]; retired {
			return ownershipTagsEqual(owned, OwnershipTags{Files: []string{"{config_root}/" + retiredPath}})
		}
	}
	if placer.Runtime() == "codex" && strings.HasPrefix(component, "codex-agent-") {
		role := strings.TrimPrefix(component, "codex-agent-")
		return retiredCodexRoles[role] && ownershipTagsEqual(owned, OwnershipTags{Files: []string{"{config_root}/agents/" + role + ".toml"}})
	}
	return strings.HasPrefix(component, "hook-plugin-")
}

// The old native Codex installer emitted these agent files.
var retiredCodexRoles = map[string]bool{
	"architect":             true,
	"cleaner":               true,
	"delivery":              true,
	"implementer":           true,
	"inline-reviewer":       true,
	"qa":                    true,
	"security":              true,
	"tester":                true,
	"pipeline-architect":    true,
	"pipeline-cleaner":      true,
	"pipeline-delivery":     true,
	"pipeline-implementer":  true,
	"pipeline-qa":           true,
	"pipeline-security":     true,
	"pipeline-tester":       true,
	"pr-review-qa":          true,
	"pr-review-security":    true,
	"pr-review-verifier":    true,
	"reviewer-consolidator": true,
	"reviewer":              true,
}

// Match the exact historical destinations before scheduling a retirement.
// Absent component IDs alone cannot establish ownership.
var retiredOpencodeComponents = func() map[string]string {
	retired := map[string]string{
		runtimeDocumentComponent("pipeline-lanes.md"): "th-references/docs/pipeline-lanes.md",
		"agent-reviewer":              "agents/reviewer.md",
		"agent-pr-review-qa":          "agents/pr-review-qa.md",
		"agent-pr-review-security":    "agents/pr-review-security.md",
		"agent-pr-review-verifier":    "agents/pr-review-verifier.md",
		"agent-reviewer-consolidator": "agents/reviewer-consolidator.md",
	}
	for _, role := range strings.Fields(`adversary agent-builder architect cleaner code-researcher d2-diagrammer delivery diagrammer documenter gcp-cost-analyzer gcp-infra implementer init-project inline-reviewer likec4-diagrammer mentor orchestrator plan-reviewer qa research-consolidator researcher security tester translator ux-reviewer`) {
		retired["agent-"+role] = "agents/" + role + ".md"
	}
	replacer := strings.NewReplacer("/", "-", ".", "-", "_", "-")
	for _, rel := range []string{
		"pipeline/SKILL.md",
		"pipeline/canonical.md",
		"pipeline/openspec-policy.json",
		"pipeline/scripts/bounded-command.mjs",
		"pipeline/scripts/cli-entrypoint.mjs",
		"pipeline/scripts/code-hygiene.mjs",
		"pipeline/scripts/commit-integrity.mjs",
		"pipeline/scripts/control-plane.mjs",
		"pipeline/scripts/control-plane-specialist.mjs",
		"pipeline/scripts/herdr-message.mjs",
		"pipeline/scripts/openspec-events.mjs",
		"pipeline/scripts/quality-lib.mjs",
		"pipeline/scripts/quality-runner.mjs",
		"pipeline/scripts/review-surface.mjs",
		"pipeline/scripts/test-transition.mjs",
		"pipeline/scripts/workspace-identity.mjs",
		"pipeline/scripts/workspace-preflight.mjs",
		"pipeline/scripts/worktree-dependencies.mjs",
		"pipelines/SKILL.md",
		"pipelines/canonical.md",
		"review-pr/references/coordination.md",
		"review-pr/references/snapshot.md",
		"review-pr/references/verification.md",
		"review-pr/scripts/regression-evidence.mjs",
		"review-pr/scripts/review_context.py",
		"review-pr/scripts/windows_artifact_fs.py",
		"setup/references/worker-models.md",
		"setup/scripts/worker-model-profiles.json",
		"setup/scripts/worker-models.mjs",
		"spec/SKILL.md",
		"spec/canonical.md",
		"spec/assets/plan.md",
		"spec/references/author-review.md",
		"spec/references/dependency-maintenance.md",
		"spec/references/development-phases.md",
		"spec/references/lifecycle.md",
		"spec/references/quality-runner.md",
		"spec/references/upstream-tools.md",
	} {
		retired["skill-"+replacer.Replace(rel)] = "skills/" + rel
	}
	for _, rel := range []string{
		"_shared/gate-contract.md",
		"_shared/orchestrator-state.md",
		"_shared/plan-consolidation.md",
		"ref-direct-modes.md",
		"ref-intake-flows.md",
		"ref-pipeline.md",
	} {
		retired["reference-"+strings.TrimPrefix(replacer.Replace(rel), "-")] = "th-references/agents/" + rel
	}
	return retired
}()

func ownershipTagsEqual(a, b OwnershipTags) bool {
	return stringSlicesEqual(a.Files, b.Files) && stringSlicesEqual(a.ConfigKeys, b.ConfigKeys)
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// PrintPlan writes a human-readable summary of the PlanDiff to w.
func PrintPlan(d PlanDiff, w io.Writer) {
	fmt.Fprintf(w, "Plan:\n")
	fmt.Fprintf(w, "  to create:    %d\n", len(d.ToCreate))
	fmt.Fprintf(w, "  to update:    %d\n", len(d.ToUpdate))
	fmt.Fprintf(w, "  to skip:      %d\n", len(d.ToSkipHashMatch))
	fmt.Fprintf(w, "  to remove:    %d\n", len(d.ToRemove))
	if len(d.LedgerErrors) > 0 {
		fmt.Fprintf(w, "  ledger errors: %d (see below)\n", len(d.LedgerErrors))
	}

	for _, pf := range d.ToCreate {
		fmt.Fprintf(w, "  + create  [%s] %s\n", pf.Component, pf.ConcreteDst)
	}
	for _, pf := range d.ToUpdate {
		fmt.Fprintf(w, "  ~ update  [%s] %s\n", pf.Component, pf.ConcreteDst)
	}
	for _, pf := range d.ToSkipHashMatch {
		fmt.Fprintf(w, "  = skip    [%s] %s\n", pf.Component, pf.ConcreteDst)
	}
	for _, item := range d.ToRemove {
		for _, f := range item.Files {
			fmt.Fprintf(w, "  - remove  [%s] %s\n", item.Component, f)
		}
		for _, k := range item.ConfigKeys {
			fmt.Fprintf(w, "  - remove  [%s] config key: %s\n", item.Component, k)
		}
	}
	for _, le := range d.LedgerErrors {
		fmt.Fprintf(w, "  ! ledger error: %s\n", le.Error())
	}
}

// latestOwnership returns a map of componentID → OwnershipTags reflecting the
// most recent install or update ledger entry for each component. Remove entries
// are excluded (they signal the component is no longer owned).
func latestOwnership(entries []LedgerEntry) map[string]OwnershipTags {
	owned := make(map[string]OwnershipTags)
	for _, e := range entries {
		switch e.Op {
		case "install", "update":
			owned[e.Component] = e.Owns
		case "remove":
			delete(owned, e.Component)
		}
	}
	return owned
}
