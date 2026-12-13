package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ApplyPlan executes the diff produced by ComputePlan:
//   - Writes ToCreate and ToUpdate files via the placer.
//   - Deletes files in ToRemove.
//   - Appends install/update/remove ledger entries EXCLUSIVELY via appendLedger
//     (the single SEC-04 choke-point — no direct JSONL writes here).
//
// Idempotent: a PlanDiff whose buckets are all ToSkipHashMatch produces zero
// writes and zero ledger appends.
func ApplyPlan(diff PlanDiff, placer Placer) error {
	if len(diff.LedgerErrors) > 0 {
		return fmt.Errorf("apply: refusing plan with %d ledger error(s)", len(diff.LedgerErrors))
	}

	// Process creates and updates, grouped by component for ledger efficiency.
	installEntries := componentInstallEntries(diff.ToCreate, "install", placer)
	updateEntries := componentInstallEntries(diff.ToUpdate, "update", placer)
	recordEntries := componentInstallEntries(diff.ToRecord, "update", placer)

	// Append install entries through the single choke-point.
	if len(installEntries) > 0 {
		if err := appendLedger(installEntries); err != nil {
			return fmt.Errorf("apply: append install ledger entries: %w", err)
		}
	}
	if len(recordEntries) > 0 {
		if err := appendLedger(recordEntries); err != nil {
			return fmt.Errorf("apply: repair ownership ledger entries: %w", err)
		}
	}

	// Write created files after ownership is durable.
	for _, pf := range diff.ToCreate {
		if _, err := placer.Place(pf.SrcData, pf.TemplatedDst, ""); err != nil {
			return fmt.Errorf("apply: create %q: %w", pf.ConcreteDst, err)
		}
	}

	// Append update entries through the single choke-point.
	if len(updateEntries) > 0 {
		if err := appendLedger(updateEntries); err != nil {
			return fmt.Errorf("apply: append update ledger entries: %w", err)
		}
	}

	// Write updated files after ownership is durable.
	for _, pf := range diff.ToUpdate {
		if _, err := placer.Place(pf.SrcData, pf.TemplatedDst, ""); err != nil {
			return fmt.Errorf("apply: update %q: %w", pf.ConcreteDst, err)
		}
	}

	// Remove files for ToRemove components.
	var removeEntries []LedgerEntry
	for _, item := range diff.ToRemove {
		if placer.Runtime() == "opencode" && item.Component == "agent-orchestrator" {
			// Clear a selection that would point to the managed file being removed.
			if err := deleteConfigKeys(placer.SettingsDocPath(), []string{"default_agent"}, &RemovedComponent{}); err != nil {
				return fmt.Errorf("apply: clear retired OpenCode default agent: %w", err)
			}
		}
		for _, f := range item.Files {
			if err := removeManagedFile(f, placer.ConfigRoot()); err != nil {
				return fmt.Errorf("apply: remove %q: %w", f, err)
			}
		}
		removeEntries = append(removeEntries, LedgerEntry{
			Op:        "remove",
			Component: item.Component,
			Owns: OwnershipTags{
				Files:      templatedFilePaths(item, placer),
				ConfigKeys: item.ConfigKeys,
			},
		})
	}

	// Append remove entries through the single choke-point.
	if len(removeEntries) > 0 {
		if err := appendLedger(removeEntries); err != nil {
			return fmt.Errorf("apply: append remove ledger entries: %w", err)
		}
	}

	return nil
}

// componentInstallEntries groups PlannedFiles by component and produces one
// LedgerEntry per distinct component with op=install or op=update.
func componentInstallEntries(files []PlannedFile, op string, placer Placer) []LedgerEntry {
	// Collect file paths per component.
	byComp := make(map[string][]string)
	keysByComp := make(map[string][]string)
	for _, pf := range files {
		if len(pf.OwnedFiles) > 0 {
			byComp[pf.Component] = pf.OwnedFiles
		} else {
			byComp[pf.Component] = append(byComp[pf.Component], pf.TemplatedDst)
		}
		keysByComp[pf.Component] = pf.ConfigKeys
	}
	// Preserve deterministic order.
	seen := make(map[string]bool)
	var order []string
	for _, pf := range files {
		if !seen[pf.Component] {
			order = append(order, pf.Component)
			seen[pf.Component] = true
		}
	}

	entries := make([]LedgerEntry, 0, len(order))
	for _, compID := range order {
		entries = append(entries, LedgerEntry{
			Op:        op,
			Component: compID,
			Owns: OwnershipTags{
				Files:      byComp[compID],
				ConfigKeys: keysByComp[compID],
			},
		})
	}
	return entries
}

// templatedFilePaths reconstructs the {config_root}-prefixed paths for a
// ToRemove item (concrete paths → templated form for the ledger, SEC-05).
func templatedFilePaths(item OwnedItem, placer Placer) []string {
	// The OwnedItem.Files already contains concrete paths; we need to recover
	// the {config_root}-templated form for the ledger (SEC-05 requires the token).
	// Use filepath.Rel rather than a string prefix: Windows paths can differ in
	// separator and drive-root spelling while still naming the same tree.
	configRoot := filepath.Clean(placer.ConfigRoot())
	result := make([]string, 0, len(item.Files))
	for _, f := range item.Files {
		rel, err := filepath.Rel(configRoot, filepath.Clean(f))
		if err == nil && rel != "." && !filepath.IsAbs(rel) && rel != ".." &&
			!strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			// Ledger paths use the portable manifest separator even when the
			// concrete placer is running on Windows.
			result = append(result, "{config_root}/"+filepath.ToSlash(rel))
			continue
		}
		// Preserve an out-of-root path so the ledger structural gate rejects it
		// rather than accidentally granting ownership to an unrelated file.
		result = append(result, f)
	}
	return result
}
