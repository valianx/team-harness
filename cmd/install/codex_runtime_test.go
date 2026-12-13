package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCodexPlacerWritesUnderConfigRoot(t *testing.T) {
	root := t.TempDir()
	p := newCodexPlacerAt(root)
	dest, err := p.Place([]byte("name = \"tester\"\n"), "{config_root}/agents/tester.toml", "config")
	if err != nil {
		t.Fatal(err)
	}
	if dest != filepath.Join(root, "agents", "tester.toml") {
		t.Fatalf("dest=%q", dest)
	}
	if p.Runtime() != "codex" {
		t.Fatalf("runtime=%q", p.Runtime())
	}
}

func TestCodexInstallerDoesNotProvisionAgents(t *testing.T) {
	modules, components, err := loadDefaultManifests("codex")
	if err != nil || len(modules) != 0 || len(components) != 0 {
		t.Fatalf("Codex marketplace owns plugin installation: modules=%v, components=%v, err=%v", modules, components, err)
	}
}

func TestCodexRuntimeSelectsOwnLedger(t *testing.T) {
	original := runtimeFlag
	defer func() { runtimeFlag = original }()
	runtimeFlag = "codex"
	if got := selectLedgerFilename(); got != ledgerFilenameCodex {
		t.Fatalf("ledger=%q want %q", got, ledgerFilenameCodex)
	}
}

// skipCodexLedgerWhenAncestorOwnershipUnavailable keeps the runtime tests
// honest on Windows hosts whose profile ancestry is managed by Administrators
// (or another service account). Production still fails closed in that case;
// the fixture cannot manufacture a current-user-owned profile root safely.
func skipCodexLedgerWhenAncestorOwnershipUnavailable(t *testing.T, root string) {
	t.Helper()
	if err := lstatWalkPreResolution(filepath.Join(root, "team-harness")); err != nil {
		homeDir, homeErr := os.UserHomeDir()
		homeMismatch := homeErr == nil && strings.Contains(err.Error(), fmt.Sprintf("path component %q ownership check failed", filepath.Clean(homeDir)))
		if homeMismatch {
			t.Skipf("unsupported Windows ACL fixture: Codex ledger ancestry is not owned by the current user: %v", err)
		}
		t.Fatalf("Codex ledger path precondition failed: %v", err)
	}
}

func TestCodexLedgerLivesUnderCodexRoot(t *testing.T) {
	root := t.TempDir()
	skipCodexLedgerWhenAncestorOwnershipUnavailable(t, root)
	p := newCodexPlacerAt(root)
	configureLedger(p)
	t.Cleanup(func() {
		activeLedgerRoot = ""
		activeLedgerConfigRoot = ""
		activeLedgerFilename = ledgerFilename
	})

	got, err := activeLedgerDataHome()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "team-harness")
	if got != want {
		t.Fatalf("ledger root=%q want %q", got, want)
	}
}

func TestParseCodexDirAndSelectPlacer(t *testing.T) {
	originalRuntime, originalScope, originalDir := runtimeFlag, scopeFlag, codexDirFlag
	t.Cleanup(func() { runtimeFlag, scopeFlag, codexDirFlag = originalRuntime, originalScope, originalDir })
	runtimeFlag = "claude-code"
	root := t.TempDir()
	remaining := parseDispatchFlags([]string{"plan", "--runtime=codex", "--scope=project", "--codex-dir", root})
	if len(remaining) != 1 || remaining[0] != "plan" {
		t.Fatalf("remaining=%v", remaining)
	}
	p, err := selectPlacer()
	if err != nil {
		t.Fatal(err)
	}
	if p.Runtime() != "codex" || p.ConfigRoot() != filepath.Clean(root) {
		t.Fatalf("placer=%s root=%q", p.Runtime(), p.ConfigRoot())
	}
}

func TestCodexDirRejectsFilesystemRoot(t *testing.T) {
	if _, err := newCodexPlacer("project", string(filepath.Separator)); err == nil ||
		(!strings.Contains(err.Error(), "filesystem or volume root") && !strings.Contains(err.Error(), "must be absolute")) {
		t.Fatalf("filesystem root was accepted: %v", err)
	}
}

func TestCodexRootDetectorRecognizesOnlyRoots(t *testing.T) {
	if !isFilesystemRoot(string(filepath.Separator)) {
		t.Fatal("POSIX filesystem root was not recognized")
	}
	nested := filepath.Join(string(filepath.Separator), "tmp", "team-harness-codex")
	if isFilesystemRoot(nested) {
		t.Fatalf("nested config path was classified as a filesystem root: %q", nested)
	}
}

func TestCodexLifecyclePreservesConfigAndForeignAgents(t *testing.T) {
	root := t.TempDir()
	skipCodexLedgerWhenAncestorOwnershipUnavailable(t, root)
	placer := newCodexPlacerAt(root)
	config := []byte("# operator comment\nmodel = \"operator-model\"\n[agents]\nmax_threads = 9\n")
	configPath := filepath.Join(root, "config.toml")
	if err := os.WriteFile(configPath, config, 0o640); err != nil {
		t.Fatal(err)
	}
	originalInfo, err := os.Stat(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "agents"), 0o755); err != nil {
		t.Fatal(err)
	}

	foreignPath := filepath.Join(root, "agents", "architect.toml")
	retiredPath := filepath.Join(root, "agents", "tester.toml")
	for _, path := range []string{foreignPath, retiredPath} {
		if err := os.WriteFile(path, []byte("existing agent\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	configureLedger(placer)
	t.Cleanup(func() { setActiveLedgerContext(ledgerFilename, "") })
	if err := appendLedger([]LedgerEntry{{
		Op: "install", Component: "codex-agent-tester",
		Owns: OwnershipTags{Files: []string{"{config_root}/agents/tester.toml"}},
	}}); err != nil {
		t.Fatal(err)
	}

	for _, expectedRemovals := range []int{1, 0} {
		diff, err := ComputePlan(nil, nil, nil, placer, EmbeddedAssets(), nil)
		if err != nil || len(diff.LedgerErrors) != 0 || len(diff.ToRemove) != expectedRemovals || len(diff.ToCreate)+len(diff.ToUpdate) != 0 {
			t.Fatalf("unexpected retirement diff: %+v, %v", diff, err)
		}
		if err := ApplyPlan(diff, placer); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(retiredPath); !os.IsNotExist(err) {
		t.Fatalf("legacy managed agent remains: %v", err)
	}
	if got, err := os.ReadFile(foreignPath); err != nil || string(got) != "existing agent\n" {
		t.Fatalf("unowned same-name agent changed: %q, %v", got, err)
	}
	if got, err := os.ReadFile(configPath); err != nil || !bytes.Equal(got, config) {
		t.Fatalf("operator config changed: %q, %v", got, err)
	}
	if info, err := os.Stat(configPath); err != nil || info.Mode().Perm() != originalInfo.Mode().Perm() {
		t.Fatalf("operator config permissions changed: %v", err)
	}
}

func TestCodexRefusesUnownedSameNameAgent(t *testing.T) {
	root := t.TempDir()
	p := newCodexPlacerAt(root)
	originalRuntime := runtimeFlag
	runtimeFlag = "codex"
	configureLedger(p)
	t.Cleanup(func() {
		runtimeFlag = originalRuntime
		activeLedgerRoot = ""
		activeLedgerConfigRoot = ""
		activeLedgerFilename = ledgerFilename
	})
	components := []ComponentManifest{{
		Component: "codex-agent-architect", Source: "fixture", Kind: "agent",
		Emits: OwnershipTags{Files: []string{"{config_root}/agents/architect.toml"}},
	}}
	conflict := resolveTemplatedPath(components[0].Emits.Files[0], p)
	if err := os.MkdirAll(filepath.Dir(conflict), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(conflict, []byte("operator owned\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := ComputePlan(nil, components, allComponentIDs(components), p, fstest.MapFS{"fixture": {Data: []byte("managed")}}, nil)
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite unowned Codex agent") {
		t.Fatalf("err=%v", err)
	}
	got, readErr := os.ReadFile(conflict)
	if readErr != nil || string(got) != "operator owned\n" {
		t.Fatalf("conflict changed: err=%v got=%q", readErr, got)
	}
}

func TestCodexUninstallRejectsCrossRuntimeLedger(t *testing.T) {
	root := t.TempDir()
	p := newCodexPlacerAt(root)
	originalRuntime := runtimeFlag
	runtimeFlag = "codex"
	configureLedger(p)
	t.Cleanup(func() {
		runtimeFlag = originalRuntime
		activeLedgerRoot = ""
		activeLedgerConfigRoot = ""
		activeLedgerFilename = ledgerFilename
	})
	managed := filepath.Join(root, "agents", "architect.toml")
	if err := os.MkdirAll(filepath.Dir(managed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(managed, []byte("must remain\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ledgerRoot := filepath.Join(root, "team-harness")
	if err := os.Mkdir(ledgerRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	foreign := LedgerEntry{
		SchemaVersion: 1,
		Op:            "install",
		Component:     "agent-architect",
		ConfigRoot:    root,
		Owns:          OwnershipTags{Files: []string{"{config_root}/agents/architect.md"}},
	}
	line, err := json.Marshal(foreign)
	if err != nil {
		t.Fatal(err)
	}
	line = append(line, '\n')
	if err := os.WriteFile(filepath.Join(ledgerRoot, ledgerFilenameCodex), line, 0o600); err != nil {
		t.Fatal(err)
	}

	report, err := Uninstall([]string{"codex-agent-architect"}, p)
	if err != nil {
		t.Fatal(err)
	}
	if report.LedgerIntegrityWarning == "" || len(report.LedgerErrors) != 1 {
		t.Fatalf("cross-runtime ledger was not rejected: %+v", report)
	}
	if got, err := os.ReadFile(managed); err != nil || string(got) != "must remain\n" {
		t.Fatalf("managed file changed despite invalid ledger: err=%v got=%q", err, got)
	}
}

func TestCodexPlanRejectsUnrecognizedLegacyAgent(t *testing.T) {
	placer := newCodexPlacerAt(t.TempDir())
	skipCodexLedgerWhenAncestorOwnershipUnavailable(t, placer.ConfigRoot())
	configureLedger(placer)
	t.Cleanup(func() { setActiveLedgerContext(ledgerFilename, "") })
	if err := appendLedger([]LedgerEntry{{
		Op: "install", Component: "codex-agent-user-defined",
		Owns: OwnershipTags{Files: []string{"{config_root}/agents/user-defined.toml"}},
	}}); err != nil {
		t.Fatal(err)
	}
	diff, err := ComputePlan(nil, nil, nil, placer, EmbeddedAssets(), nil)
	if err != nil || len(diff.LedgerErrors) != 1 || len(diff.ToRemove) != 0 {
		t.Fatalf("unrecognized agent could be removed: %+v, %v", diff, err)
	}
}
