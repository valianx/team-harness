package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// ---------------------------------------------------------------------------
// AC-2: plan writes nothing
// ---------------------------------------------------------------------------

// TestComputePlan_WritesNothing verifies AC-2: ComputePlan returns a PlanDiff
// but does not create, modify, or delete any files under the placer's config
// root, and does not modify the ledger file.
func TestComputePlan_WritesNothing(t *testing.T) {
	dataDir, cleanup := ledgerTestEnv(t)
	defer cleanup()

	configRoot := t.TempDir()

	// Build a small in-memory FS with the source file.
	mockFS := fstest.MapFS{
		"agents/test.md": &fstest.MapFile{
			Data:    []byte("# Test agent\n"),
			ModTime: time.Now(),
		},
	}

	m := ModuleManifest{
		SchemaVersion:  1,
		Module:         "test-mod",
		Description:    "test",
		DefaultInstall: "always",
		Components:     []string{"test-comp"},
	}
	c := ComponentManifest{
		SchemaVersion: 1,
		Component:     "test-comp",
		Module:        "test-mod",
		Kind:          "agent",
		Source:        "agents/test.md",
		Cost:          "low",
		Stability:     "stable",
		Emits: OwnershipTags{
			Files:      []string{"{config_root}/agents/test.md"},
			ConfigKeys: []string{},
		},
	}

	placer := newClaudeCodePlacerAt(configRoot)

	// Snapshot config root before plan.
	beforeEntries, _ := os.ReadDir(configRoot)

	// Snapshot ledger mtime before plan.
	ledgerPath := filepath.Join(dataDir, ledgerFilename)
	var ledgerMtimeBefore time.Time
	if fi, err := os.Stat(ledgerPath); err == nil {
		ledgerMtimeBefore = fi.ModTime()
	}

	diff, err := ComputePlan([]ModuleManifest{m}, []ComponentManifest{c}, []string{"test-comp"}, placer, mockFS, nil)
	if err != nil {
		t.Fatalf("ComputePlan: %v", err)
	}

	// Verify the diff result (file is absent → ToCreate).
	if len(diff.ToCreate) != 1 {
		t.Errorf("expected 1 ToCreate, got %d", len(diff.ToCreate))
	}

	// Verify no files were created under config root.
	afterEntries, _ := os.ReadDir(configRoot)
	if len(afterEntries) != len(beforeEntries) {
		t.Errorf("ComputePlan created files under config root: before=%d entries, after=%d entries", len(beforeEntries), len(afterEntries))
	}

	// Verify ledger was not modified.
	if fi, err := os.Stat(ledgerPath); err == nil {
		if !fi.ModTime().Equal(ledgerMtimeBefore) {
			t.Error("ComputePlan modified the ledger file — it must write nothing")
		}
	}
}

func TestComputePlan_RejectsLinkedNativeGuideHashMatch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink setup requires platform privileges on Windows")
	}
	for _, linkedParent := range []bool{false, true} {
		_, cleanup := ledgerTestEnv(t)
		defer cleanup()
		placer := newOpencodePlacerAt(t.TempDir())
		modules, components, err := buildOpencodeManifests()
		if err != nil {
			t.Fatal(err)
		}
		initial, err := ComputePlan(modules, components, []string{opencodeGuideComponent}, placer, EmbeddedAssets(), opencodeRuntimeTransform)
		if err != nil || len(initial.ToCreate) != 1 {
			t.Fatalf("initial plan: %+v, %v", initial, err)
		}
		guide := initial.ToCreate[0]
		externalDir := t.TempDir()
		externalFile := filepath.Join(externalDir, "native-workflow-guide.md")
		if err := os.WriteFile(externalFile, guide.SrcData, 0o644); err != nil {
			t.Fatal(err)
		}
		link, target := guide.ConcreteDst, externalFile
		if linkedParent {
			link, target = filepath.Dir(guide.ConcreteDst), externalDir
		}
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if _, err := ComputePlan(modules, components, []string{opencodeGuideComponent}, placer, EmbeddedAssets(), opencodeRuntimeTransform); err == nil {
			t.Fatal("hash-matching linked guide was accepted")
		}
		if _, err := os.Lstat(link); err != nil {
			t.Fatal("planning changed the linked file")
		}
	}
}

// TestComputePlan_HashMatchBucket verifies that a file whose on-disk hash
// matches the source is bucketed to ToSkipHashMatch.
func TestComputePlan_HashMatchBucket(t *testing.T) {
	_, cleanup := ledgerTestEnv(t)
	defer cleanup()

	configRoot := t.TempDir()
	srcData := []byte("# Agent content\n")

	// Pre-create the destination with identical content.
	destDir := filepath.Join(configRoot, "agents")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatal(err)
	}
	destPath := filepath.Join(destDir, "test.md")
	if err := os.WriteFile(destPath, srcData, 0o644); err != nil {
		t.Fatal(err)
	}

	mockFS := fstest.MapFS{
		"agents/test.md": &fstest.MapFile{Data: srcData},
	}

	m := ModuleManifest{SchemaVersion: 1, Module: "m", DefaultInstall: "always", Components: []string{"c"}}
	c := ComponentManifest{
		SchemaVersion: 1, Component: "c", Module: "m", Kind: "agent",
		Source: "agents/test.md", Cost: "low", Stability: "stable",
		Emits: OwnershipTags{Files: []string{"{config_root}/agents/test.md"}, ConfigKeys: []string{}},
	}

	placer := newClaudeCodePlacerAt(configRoot)
	diff, err := ComputePlan([]ModuleManifest{m}, []ComponentManifest{c}, []string{"c"}, placer, mockFS, nil)
	if err != nil {
		t.Fatalf("ComputePlan: %v", err)
	}

	if len(diff.ToSkipHashMatch) != 1 {
		t.Errorf("expected 1 ToSkipHashMatch, got %d (ToCreate=%d, ToUpdate=%d)",
			len(diff.ToSkipHashMatch), len(diff.ToCreate), len(diff.ToUpdate))
	}
}

// TestComputePlan_UpdateBucket verifies that a file whose on-disk content
// differs from the source is bucketed to ToUpdate.
func TestComputePlan_UpdateBucket(t *testing.T) {
	_, cleanup := ledgerTestEnv(t)
	defer cleanup()

	configRoot := t.TempDir()

	// Pre-create the destination with DIFFERENT content.
	destDir := filepath.Join(configRoot, "agents")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatal(err)
	}
	destPath := filepath.Join(destDir, "test.md")
	if err := os.WriteFile(destPath, []byte("old content"), 0o644); err != nil {
		t.Fatal(err)
	}

	mockFS := fstest.MapFS{
		"agents/test.md": &fstest.MapFile{Data: []byte("new content")},
	}

	m := ModuleManifest{SchemaVersion: 1, Module: "m", DefaultInstall: "always", Components: []string{"c"}}
	c := ComponentManifest{
		SchemaVersion: 1, Component: "c", Module: "m", Kind: "agent",
		Source: "agents/test.md", Cost: "low", Stability: "stable",
		Emits: OwnershipTags{Files: []string{"{config_root}/agents/test.md"}, ConfigKeys: []string{}},
	}

	placer := newClaudeCodePlacerAt(configRoot)
	diff, err := ComputePlan([]ModuleManifest{m}, []ComponentManifest{c}, []string{"c"}, placer, mockFS, nil)
	if err != nil {
		t.Fatalf("ComputePlan: %v", err)
	}

	if len(diff.ToUpdate) != 1 {
		t.Errorf("expected 1 ToUpdate, got %d", len(diff.ToUpdate))
	}
}

// TestComputePlan_ToRemove verifies that ledger-owned components not in the
// selected set are bucketed to ToRemove.
func TestComputePlan_ToRemove(t *testing.T) {
	dataDir, cleanup := ledgerTestEnv(t)
	defer cleanup()

	configRoot := t.TempDir()

	// Pre-populate the ledger with an entry for comp-old.
	oldLine := `{"ts":"2026-06-18T00:00:00Z","op":"install","component":"hook-plugin-entry","owns":{"files":["{config_root}/plugins/team-harness.ts"],"configKeys":[]},"schemaVersion":1}`
	writeLedgerLines(t, dataDir, []string{oldLine})

	mockFS := fstest.MapFS{}

	m := ModuleManifest{SchemaVersion: 1, Module: "m", DefaultInstall: "always", Components: []string{}}
	placer := newClaudeCodePlacerAt(configRoot)

	// selected = empty — comp-old is ledger-owned but not selected → ToRemove.
	diff, err := ComputePlan([]ModuleManifest{m}, []ComponentManifest{}, []string{}, placer, mockFS, nil)
	if err != nil {
		t.Fatalf("ComputePlan: %v", err)
	}

	if len(diff.ToRemove) != 1 || diff.ToRemove[0].Component != "hook-plugin-entry" {
		t.Errorf("expected comp-old in ToRemove, got %v", diff.ToRemove)
	}
}

// TestComputePlan_OpencodeRetiresRenamedInitAgent covers the v3.4.2 -> v3.6.1+
// update path. v3.4.2 recorded agent-init in the OpenCode ledger; the agent was
// later renamed to init-project, so the old managed file must be removable.
func TestComputePlan_OpencodeRetiresRenamedInitAgent(t *testing.T) {
	dataDir, cleanup := ledgerTestEnv(t)
	defer cleanup()

	configRoot := t.TempDir()
	placer := newOpencodePlacerAt(configRoot)
	configureLedger(placer)
	defer setActiveLedgerContext(ledgerFilename, "")

	oldEntry := LedgerEntry{
		TS:            "2026-07-31T00:00:00Z",
		Op:            "install",
		Component:     "agent-init",
		Owns:          OwnershipTags{Files: []string{"{config_root}/agents/init.md"}, ConfigKeys: []string{}},
		SchemaVersion: 1,
		ConfigRoot:    configRoot,
	}
	oldLine, err := json.Marshal(oldEntry)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, ledgerFilenameOpencode), append(oldLine, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	diff, err := ComputePlan(nil, nil, nil, placer, fstest.MapFS{}, nil)
	if err != nil {
		t.Fatalf("ComputePlan: %v", err)
	}
	if len(diff.LedgerErrors) != 0 {
		t.Fatalf("unexpected ledger errors: %v", diff.LedgerErrors)
	}
	if len(diff.ToRemove) != 1 || diff.ToRemove[0].Component != "agent-init" {
		t.Fatalf("expected agent-init in ToRemove, got %v", diff.ToRemove)
	}
	wantPath := filepath.Join(configRoot, "agents", "init.md")
	if len(diff.ToRemove[0].Files) != 1 || diff.ToRemove[0].Files[0] != wantPath {
		t.Fatalf("retired file = %v, want %q", diff.ToRemove[0].Files, wantPath)
	}
}

func TestComputePlan_UnknownAgentStillFailsClosed(t *testing.T) {
	dataDir, cleanup := ledgerTestEnv(t)
	defer cleanup()

	configRoot := t.TempDir()
	oldLine := `{"ts":"2026-07-31T00:00:00Z","op":"install","component":"agent-unknown","owns":{"files":["{config_root}/agents/unknown.md"],"configKeys":[]},"schemaVersion":1}`
	writeLedgerLines(t, dataDir, []string{oldLine})

	diff, err := ComputePlan(nil, nil, nil, newClaudeCodePlacerAt(configRoot), fstest.MapFS{}, nil)
	if err != nil {
		t.Fatalf("ComputePlan: %v", err)
	}
	if len(diff.ToRemove) != 0 {
		t.Fatalf("unknown component was scheduled for removal: %v", diff.ToRemove)
	}
	if len(diff.LedgerErrors) != 1 || !strings.Contains(diff.LedgerErrors[0].Reason, "neither currently managed") {
		t.Fatalf("expected fail-closed ledger error, got %v", diff.LedgerErrors)
	}
}

func TestOpenCodeRetiresOwnedLegacyFilesOnly(t *testing.T) {
	_, cleanup := ledgerTestEnv(t)
	defer cleanup()
	placer := newOpencodePlacerAt(t.TempDir())
	configureLedger(placer)
	defer setActiveLedgerContext(ledgerFilename, "")

	var entries []LedgerEntry
	// Exercise legacy roles and helpers from three releases.
	for component, rel := range map[string]string{
		"skill-review-pr-scripts-review-context-py":       "skills/review-pr/scripts/review_context.py",
		"skill-review-pr-references-snapshot-md":          "skills/review-pr/references/snapshot.md",
		"skill-pipeline-scripts-bounded-command-mjs":      "skills/pipeline/scripts/bounded-command.mjs",
		"skill-pipelines-SKILL-md":                        "skills/pipelines/SKILL.md",
		"reference-docs-pipeline-lanes-md":                "th-references/docs/pipeline-lanes.md",
		"reference-ref-pipeline-md":                       "th-references/agents/ref-pipeline.md",
		"agent-pr-review-verifier":                        "agents/pr-review-verifier.md",
		"agent-orchestrator":                              "agents/orchestrator.md",
		"agent-implementer":                               "agents/implementer.md",
		"skill-spec-SKILL-md":                             "skills/spec/SKILL.md",
		"skill-spec-canonical-md":                         "skills/spec/canonical.md",
		"skill-spec-assets-plan-md":                       "skills/spec/assets/plan.md",
		"skill-spec-references-author-review-md":          "skills/spec/references/author-review.md",
		"skill-spec-references-dependency-maintenance-md": "skills/spec/references/dependency-maintenance.md",
		"skill-spec-references-development-phases-md":     "skills/spec/references/development-phases.md",
		"skill-spec-references-quality-runner-md":         "skills/spec/references/quality-runner.md",
		"skill-spec-references-upstream-tools-md":         "skills/spec/references/upstream-tools.md",
		"reference-ref-intake-flows-md":                   "th-references/agents/ref-intake-flows.md",
	} {
		file := filepath.Join(placer.ConfigRoot(), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("retired"), 0o600); err != nil {
			t.Fatal(err)
		}
		entries = append(entries, LedgerEntry{Op: "install", Component: component, Owns: OwnershipTags{
			Files: []string{"{config_root}/" + rel},
		}})
	}
	for _, rel := range []string{"agents/architect.md", "skills/review-pr/draft.md", "skills/pipeline/local-notes.md", "skills/spec/local-notes.md", "skills/company-workflow/SKILL.md", "planning/keep.md"} {
		file := filepath.Join(placer.ConfigRoot(), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("operator-owned"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := appendLedger(entries); err != nil {
		t.Fatal(err)
	}
	settings := []byte(`{"default_agent":"TH-orchestrator","model":"operator/model","instructions":["company.md"]}`)
	if err := os.WriteFile(placer.SettingsDocPath(), settings, 0o600); err != nil {
		t.Fatal(err)
	}
	plan, err := ComputePlan(nil, nil, nil, placer, fstest.MapFS{}, nil)
	if err != nil || len(plan.LedgerErrors) != 0 || len(plan.ToRemove) != len(entries) {
		t.Fatalf("plan should retire only known assets: removals=%+v errors=%v err=%v", plan.ToRemove, plan.LedgerErrors, err)
	}
	if err := ApplyPlan(plan, placer); err != nil {
		t.Fatal(err)
	}
	config := detectExistingConfig(placer.SettingsDocPath())
	instructions, err := opencodeInstructions(config)
	if _, present := config["default_agent"]; present || extractStringFromRaw(config, "model") != "operator/model" ||
		err != nil || len(instructions) != 1 || instructions[0] != "company.md" {
		t.Fatalf("legacy selection was not cleared, or operator settings changed: %v", config)
	}
	for _, entry := range entries {
		file := resolveTemplatedPath(entry.Owns.Files[0], placer)
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Fatalf("retired component still present: %s, stat=%v", file, err)
		}
	}
	for _, rel := range []string{"agents/architect.md", "skills/review-pr/draft.md", "skills/pipeline/local-notes.md", "skills/spec/local-notes.md", "skills/company-workflow/SKILL.md", "planning/keep.md"} {
		got, err := os.ReadFile(filepath.Join(placer.ConfigRoot(), filepath.FromSlash(rel)))
		if string(got) != "operator-owned" || err != nil {
			t.Fatalf("operator file %s changed: %q, %v", rel, got, err)
		}
	}
	again, err := ComputePlan(nil, nil, nil, placer, fstest.MapFS{}, nil)
	if err != nil || len(again.LedgerErrors)+len(again.ToRemove) != 0 {
		t.Fatalf("repeated update is not converged: %+v err=%v", again, err)
	}
}

func TestComputePlan_RetiredAgentOwnershipMustMatchHistory(t *testing.T) {
	dataDir, cleanup := ledgerTestEnv(t)
	defer cleanup()

	configRoot := t.TempDir()
	forgedLine := `{"ts":"2026-07-31T00:00:00Z","op":"install","component":"agent-init","owns":{"files":["{config_root}/agents/init.md"],"configKeys":["logs-mode"]},"schemaVersion":1}`
	writeLedgerLines(t, dataDir, []string{forgedLine})

	diff, err := ComputePlan(nil, nil, nil, newClaudeCodePlacerAt(configRoot), fstest.MapFS{}, nil)
	if err != nil {
		t.Fatalf("ComputePlan: %v", err)
	}
	if len(diff.ToRemove) != 0 || len(diff.LedgerErrors) != 1 {
		t.Fatalf("forged historical ownership did not fail closed: removals=%v errors=%v", diff.ToRemove, diff.LedgerErrors)
	}
}

// TestComputePlan_LedgerErrorsSurfaced verifies that ledger parse errors are
// carried into the diff (SEC-06 binding).
func TestComputePlan_LedgerErrorsSurfaced(t *testing.T) {
	dataDir, cleanup := ledgerTestEnv(t)
	defer cleanup()

	configRoot := t.TempDir()
	writeLedgerLines(t, dataDir, []string{"NOT VALID JSON"})

	m := ModuleManifest{SchemaVersion: 1, Module: "m", DefaultInstall: "always", Components: []string{}}
	placer := newClaudeCodePlacerAt(configRoot)

	diff, err := ComputePlan([]ModuleManifest{m}, []ComponentManifest{}, []string{}, placer, fstest.MapFS{}, nil)
	if err != nil {
		t.Fatalf("ComputePlan: %v", err)
	}

	if len(diff.LedgerErrors) == 0 {
		t.Error("expected ledger errors to be surfaced in PlanDiff, got none")
	}
}
