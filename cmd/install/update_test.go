package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Tests: compareSemver
// ---------------------------------------------------------------------------

// TestCompareSemver_Table exercises the compareSemver helper across the full
// three-state domain: less-than, equal, greater-than, and the absent/unparseable
// edge cases that are mapped to -∞ (update-available behavior).
func TestCompareSemver_Table(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want int
	}{
		// Basic ordering.
		{"patch increment", "2.119.2", "2.119.3", -1},
		{"minor increment", "2.118.0", "2.119.0", -1},
		{"major increment", "1.0.0", "2.0.0", -1},
		{"equal", "2.119.3", "2.119.3", 0},
		{"greater patch", "2.119.4", "2.119.3", 1},
		{"greater minor", "2.120.0", "2.119.9", 1},
		{"greater major", "3.0.0", "2.999.999", 1},

		// Absent / unparseable → treated as update-available (-∞ < anything).
		{"a empty", "", "2.119.3", -1},
		{"b empty", "2.119.3", "", 1},
		{"both empty", "", "", 0},
		{"a unparseable", "not-semver", "2.119.3", -1},
		{"b unparseable", "2.119.3", "not-semver", 1},

		// Leading "v" prefix (defensive: stripping applied).
		{"v prefix on a", "v2.119.3", "2.119.3", 0},
		{"v prefix on b", "2.119.3", "v2.119.3", 0},

		// Partial versions (fewer than 3 segments).
		{"a has 2 segments", "2.119", "2.119.3", -1},
		{"b has 2 segments", "2.119.3", "2.119", 1},
		{"both 2 segments equal", "2.119", "2.119", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := compareSemver(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("compareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// TestCompareSemver_ThreeStateDispatch verifies that the three-state branch
// selection in runUpdateCommand matches the compareSemver contract:
//   - embedded > installed → "update available"
//   - embedded == installed → "already current"
//   - embedded < installed → "installed ahead"
//
// This test exercises compareSemver directly, not runUpdateCommand (which
// requires a full opencode config root and placer setup). It validates the
// decision logic by asserting the correct return value for each branch.
func TestCompareSemver_ThreeStateDispatch(t *testing.T) {
	embedded := "2.119.3"

	// Update-available branch (embedded > installed).
	if compareSemver(embedded, "2.118.0") <= 0 {
		t.Error("expected compareSemver(embedded, older) > 0 (update-available branch)")
	}

	// Already-current branch (embedded == installed).
	if compareSemver(embedded, embedded) != 0 {
		t.Error("expected compareSemver(embedded, embedded) == 0 (already-current branch)")
	}

	// Installed-ahead branch (embedded < installed).
	if compareSemver(embedded, "2.120.0") >= 0 {
		t.Error("expected compareSemver(embedded, newer) < 0 (installed-ahead branch)")
	}

	// Absent installed → treated as update-available (embedded > "").
	if compareSemver(embedded, "") <= 0 {
		t.Error("expected compareSemver(embedded, '') > 0 (absent=update-available)")
	}
}

// captureUpdateStdout runs an updater handler with stdout redirected to an
// in-process pipe. The update handlers are intentionally exercised directly so
// these tests cover the executable reporting path without starting a real
// runtime session or mutating a user's global configuration.
func captureUpdateStdout(t *testing.T, fn func()) string {
	t.Helper()
	original := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = original }()
	fn()
	if err := w.Close(); err != nil {
		t.Fatalf("close captured stdout: %v", err)
	}
	os.Stdout = original
	defer r.Close()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatalf("read captured stdout: %v", err)
	}
	return buf.String()
}

// isolatedUpdateHome keeps the Windows ownership guard focused on directories
// created by this test. The host's real profile directory may intentionally be
// owned by the Administrators group, while the updater requires its state root
// to be owned by the current user.
func isolatedUpdateHome(t *testing.T) string {
	t.Helper()
	home := filepath.Join(t.TempDir(), "home")
	if err := os.Mkdir(home, 0o700); err != nil {
		t.Fatalf("create isolated home: %v", err)
	}
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	return home
}

// TestRunCodexUpdate_ReportsRealStateWithoutRestartAdvice exercises both the
// changed and no-op updater paths against an isolated Codex root. The first
// run writes the managed agents; the second run sees the same files and must
// report that they are already current. Neither successful result should tell
// the operator to restart or reconnect a session.
func TestRunCodexUpdate_ReportsRealStateWithoutRestartAdvice(t *testing.T) {
	previousRuntime, previousNonInteractive := runtimeFlag, nonInteractiveFlag
	previousLedgerFilename := activeLedgerFilename
	previousLedgerConfigRoot, previousLedgerRoot := activeLedgerConfigRoot, activeLedgerRoot
	t.Cleanup(func() {
		runtimeFlag, nonInteractiveFlag = previousRuntime, previousNonInteractive
		activeLedgerFilename = previousLedgerFilename
		activeLedgerConfigRoot, activeLedgerRoot = previousLedgerConfigRoot, previousLedgerRoot
	})

	runtimeFlag = "codex"
	nonInteractiveFlag = true
	placer := newCodexPlacerAt(filepath.Join(isolatedUpdateHome(t), "codex"))
	configureLedger(placer)
	skipCodexLedgerWhenAncestorOwnershipUnavailable(t, placer.ConfigRoot())

	firstOutput := captureUpdateStdout(t, func() {
		if err := runCodexUpdate(placer); err != nil {
			diff, planErr := computeUpdatePlan(placer)
			if planErr != nil {
				t.Fatalf("first Codex update: %v (diagnostic plan: %v; config root=%q; ledger root=%q)", err, planErr, placer.ConfigRoot(), activeLedgerRoot)
			}
			t.Fatalf("first Codex update: %v (diagnostic ledger errors=%v; config root=%q; ledger root=%q)", err, diff.LedgerErrors, placer.ConfigRoot(), activeLedgerRoot)
		}
	})
	if !strings.Contains(firstOutput, "Codex agent files updated.") {
		t.Fatalf("changed Codex update did not report the applied result: %q", firstOutput)
	}
	assertUpdateOutputHasNoSessionAdvice(t, "changed Codex update", firstOutput)

	secondOutput := captureUpdateStdout(t, func() {
		if err := runCodexUpdate(placer); err != nil {
			t.Fatalf("no-op Codex update: %v", err)
		}
	})
	if !strings.Contains(secondOutput, "Codex agent files already current.") {
		t.Fatalf("no-op Codex update did not report the real state: %q", secondOutput)
	}
	assertUpdateOutputHasNoSessionAdvice(t, "no-op Codex update", secondOutput)
}

// TestApplyUpdateDiff_ReportsChangedOpenCodeWithoutRestartAdvice exercises the
// successful OpenCode apply path with an actual managed asset update in an
// isolated config root. The native /th-reload hint remains useful, while
// generic restart/reconnect advice does not belong in the updater output.
func TestApplyUpdateDiff_ReportsChangedOpenCodeWithoutRestartAdvice(t *testing.T) {
	previousRuntime, previousNonInteractive := runtimeFlag, nonInteractiveFlag
	previousLedgerFilename := activeLedgerFilename
	previousLedgerConfigRoot, previousLedgerRoot := activeLedgerConfigRoot, activeLedgerRoot
	t.Cleanup(func() {
		runtimeFlag, nonInteractiveFlag = previousRuntime, previousNonInteractive
		activeLedgerFilename = previousLedgerFilename
		activeLedgerConfigRoot, activeLedgerRoot = previousLedgerConfigRoot, previousLedgerRoot
	})

	runtimeFlag = "opencode"
	nonInteractiveFlag = true
	dir := filepath.Join(isolatedUpdateHome(t), "opencode")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("create isolated OpenCode root: %v", err)
	}
	placer := newOpencodePlacerAt(dir)
	configureLedger(placer)
	cfgPath := opencodeSettingsConfigPath(dir)
	seed := map[string]interface{}{
		"installed_version": "1.0.0",
		"format_version":    "1",
		"logs-mode":         "local",
	}
	seedBytes, err := json.Marshal(seed)
	if err != nil {
		t.Fatalf("marshal config seed: %v", err)
	}
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("write config seed: %v", err)
	}

	templatedPath := "{config_root}/" + opencodeGuideRelativePath
	diff := PlanDiff{ToCreate: []PlannedFile{{
		Component:    opencodeGuideComponent,
		TemplatedDst: templatedPath,
		ConcreteDst:  filepath.Join(dir, filepath.FromSlash(opencodeGuideRelativePath)),
		ConfigKeys:   []string{opencodeGuideOwnershipKey},
		OwnedFiles:   []string{templatedPath},
		SrcData:      []byte("native workflow guide fixture\n"),
	}}}

	output := captureUpdateStdout(t, func() {
		applyUpdateDiff(diff, cfgPath, placer)
	})
	if !strings.Contains(output, "Asset files updated on disk.") {
		t.Fatalf("changed OpenCode update did not report the applied result: %q", output)
	}
	if !strings.Contains(output, "/th-reload") {
		t.Fatalf("changed OpenCode update lost its concrete native reload hint: %q", output)
	}
	assertOpenCodeUpdateReminder(t, output)
	assertUpdateOutputHasNoSessionAdvice(t, "changed OpenCode update", output)
}

func TestPrintAlreadyCurrent_ReportsVersionAndNativeReload(t *testing.T) {
	output := captureUpdateStdout(t, func() { printAlreadyCurrent(version) })
	assertOpenCodeUpdateReminder(t, output)
}

func assertOpenCodeUpdateReminder(t *testing.T, output string) {
	t.Helper()
	if !strings.Contains(output, "Run /th-reload in your current session.") {
		t.Fatalf("successful terminal update lost the current-session reload hint: %q", output)
	}
	if strings.Count(output, "Remember to run /th-reload in other open OpenCode sessions before continuing with TH.") != 1 {
		t.Fatalf("successful terminal update must emit one other-session reminder: %q", output)
	}
	if regexp.MustCompile(`(?i)unverified|verify activation|could not verify|unable to verify`).MatchString(output) {
		t.Fatalf("successful terminal update contains activation-verification commentary: %q", output)
	}
}

func TestUpdateOpencodePS1_AlreadyCurrentReminder(t *testing.T) {
	var shell string
	for _, candidate := range []string{"pwsh", "powershell"} {
		if resolved, err := exec.LookPath(candidate); err == nil {
			shell = resolved
			break
		}
	}
	if shell == "" {
		t.Skip("PowerShell unavailable; native Windows installer CI covers this path")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "opencode"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "opencode", ".team-harness.json"), []byte(`{"installed_version":"9.9.9"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "bin", "update-opencode.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	quote := func(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }
	command := "$env:PROCESSOR_ARCHITECTURE='AMD64'; $env:OPENCODE_CONFIG_DIR=''; $env:APPDATA=" + quote(root) + `;
function Invoke-WebRequest {
    param([string]$Uri, [switch]$UseBasicParsing, [int]$TimeoutSec, [string]$ErrorAction)
    if (-not $Uri.EndsWith('/VERSION')) { throw 'unexpected download' }
    return @{ Content = '9.9.9' }
}
& ` + quote(script)
	output, err := exec.Command(shell, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", command).CombinedOutput()
	if err != nil {
		t.Fatalf("PowerShell already-current fixture: %v: %s", err, output)
	}
	assertOpenCodeUpdateReminder(t, string(output))
}

func assertUpdateOutputHasNoSessionAdvice(t *testing.T, label, output string) {
	t.Helper()
	// Match words in the message, not a test name embedded in a fixture path.
	if regexp.MustCompile(`(?i)\b(restart|reconnect)\b|new codex session`).MatchString(output) {
		t.Errorf("%s contains generic session advice: %q", label, output)
	}
}

// ---------------------------------------------------------------------------
// Tests: refreshManagedConfigKeys
// ---------------------------------------------------------------------------

// TestRefreshManagedConfigKeys_PreservesOperatorKeys verifies that
// refreshManagedConfigKeys overwrites only the three installer-managed keys and
// preserves every operator key byte-for-byte (AC-5 / SEC-OC-R4).
func TestRefreshManagedConfigKeys_PreservesOperatorKeys(t *testing.T) {
	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	// Seed with an operator-controlled key, a managed key (forged), and
	// an extra key that does not appear in any allowlist.
	seed := map[string]interface{}{
		"logs-mode":         "obsidian",
		"logs-path":         "/vault/work-logs",
		"logs-subfolder":    "team-harness",
		"my-custom-key":     "keep-me",
		"installed_version": "FORGED-1.0.0",
		"format_version":    "FORGED-99",
	}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	if err := refreshManagedConfigKeys(cfgPath, placer); err != nil {
		t.Fatalf("refreshManagedConfigKeys: %v", err)
	}

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// Operator keys must survive byte-for-byte.
	if result["logs-mode"] != "obsidian" {
		t.Errorf("logs-mode = %v, want obsidian (operator key clobbered)", result["logs-mode"])
	}
	if result["logs-path"] != "/vault/work-logs" {
		t.Errorf("logs-path = %v, want /vault/work-logs (operator key clobbered)", result["logs-path"])
	}
	if result["logs-subfolder"] != "team-harness" {
		t.Errorf("logs-subfolder = %v, want team-harness (operator key clobbered)", result["logs-subfolder"])
	}
	if result["my-custom-key"] != "keep-me" {
		t.Errorf("my-custom-key = %v, want keep-me (unknown operator key clobbered)", result["my-custom-key"])
	}

	// Managed keys must be overwritten with the binary's values.
	if result["installed_version"] != version {
		t.Errorf("installed_version = %v, want %v (managed key not bumped)", result["installed_version"], version)
	}
	if result["format_version"] != "1" {
		t.Errorf("format_version = %v, want 1 (managed key not bumped)", result["format_version"])
	}
	if _, ok := result["updated_at"]; !ok {
		t.Error("updated_at missing after refreshManagedConfigKeys")
	}
}

// TestRefreshManagedConfigKeys_AbsentFile verifies that when the config file is
// absent, refreshManagedConfigKeys creates it with only the managed keys (no
// panic, no error).
func TestRefreshManagedConfigKeys_AbsentFile(t *testing.T) {
	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	// No existing file.
	if err := refreshManagedConfigKeys(cfgPath, placer); err != nil {
		t.Fatalf("refreshManagedConfigKeys (absent): %v", err)
	}

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if result["installed_version"] != version {
		t.Errorf("installed_version = %v, want %v", result["installed_version"], version)
	}
	if result["format_version"] != "1" {
		t.Errorf("format_version = %v, want 1", result["format_version"])
	}
	if _, ok := result["updated_at"]; !ok {
		t.Error("updated_at missing from fresh config")
	}
}

// TestRefreshManagedConfigKeys_DoesNotForceLogs verifies that
// refreshManagedConfigKeys does NOT force logs-mode to "local" or delete
// logs-path / logs-subfolder — those are operator-owned on update (AC-5).
// This is the key difference from writeOpencodeTeamHarnessConfig.
func TestRefreshManagedConfigKeys_DoesNotForceLogs(t *testing.T) {
	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	seed := map[string]interface{}{
		"logs-mode":      "obsidian",
		"logs-path":      "/my/vault",
		"logs-subfolder": "proj",
	}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	if err := refreshManagedConfigKeys(cfgPath, placer); err != nil {
		t.Fatalf("refreshManagedConfigKeys: %v", err)
	}

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// Operator logs keys must be preserved unchanged.
	if result["logs-mode"] != "obsidian" {
		t.Errorf("logs-mode = %v, want obsidian — refreshManagedConfigKeys must NOT force 'local'", result["logs-mode"])
	}
	if result["logs-path"] != "/my/vault" {
		t.Errorf("logs-path = %v, want /my/vault — refreshManagedConfigKeys must NOT delete logs-path", result["logs-path"])
	}
	if result["logs-subfolder"] != "proj" {
		t.Errorf("logs-subfolder = %v, want proj — refreshManagedConfigKeys must NOT delete logs-subfolder", result["logs-subfolder"])
	}
}

// TestRefreshManagedConfigKeys_BackupWritten verifies that a timestamped backup
// is created alongside the config file before each write.
func TestRefreshManagedConfigKeys_BackupWritten(t *testing.T) {
	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	// Seed an existing file.
	seed := map[string]interface{}{"logs-mode": "local"}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	if err := refreshManagedConfigKeys(cfgPath, placer); err != nil {
		t.Fatalf("refreshManagedConfigKeys: %v", err)
	}

	// A backup file with the .bak-{timestamp} suffix must exist.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	bakFound := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".team-harness.json.bak-") {
			bakFound = true
			break
		}
	}
	if !bakFound {
		t.Error("expected a timestamped backup file (.team-harness.json.bak-*) but none found")
	}
}

// TestRefreshManagedConfigKeys_CorruptJSON_FailClosed verifies that when the
// existing .team-harness.json cannot be parsed (corrupt / partially-written),
// refreshManagedConfigKeys returns an error and does NOT overwrite the file
// (fail-closed — AC-5 byte-for-byte preservation guarantee).
//
// Before this fix the function silently discarded the parse error and started
// with an empty map, then wrote ONLY the three managed keys — dropping every
// operator key.
func TestRefreshManagedConfigKeys_CorruptJSON_FailClosed(t *testing.T) {
	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	// Truncated JSON — simulates a partially-written or disk-error-corrupted file.
	corrupt := []byte(`{"logs-mode": "obsidian", "installed_version": "FORGED-1.0.0"`)
	if err := os.WriteFile(cfgPath, corrupt, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	err := refreshManagedConfigKeys(cfgPath, placer)
	if err == nil {
		t.Error("expected an error for corrupt JSON input, got nil — fail-closed not enforced")
	}

	// The config file must be byte-identical to the corrupt seed; it must NOT
	// have been overwritten with only managed keys.
	afterBytes, readErr := os.ReadFile(cfgPath)
	if readErr != nil {
		t.Fatalf("read after: %v", readErr)
	}
	if !bytes.Equal(corrupt, afterBytes) {
		t.Error("config file was modified despite corrupt JSON — fail-closed (AC-5) was not applied")
	}
}

// TestRefreshManagedConfigKeys_BackupFailure_ReturnsError verifies that when
// the backup write fails (e.g. directory is read-only), refreshManagedConfigKeys
// returns an error and does NOT overwrite the config. The backup must succeed
// before the rewrite; without it there is no recovery copy if the main write
// were to leave the file partially written.
//
// Simulation: make the directory read-only so creating a new backup file
// (O_CREAT on a new entry) fails, while reading the existing config file
// still succeeds. On a read-only dir, the existing file can be stat'd and
// read but no new directory entries can be created.
func TestRefreshManagedConfigKeys_BackupFailure_ReturnsError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod-based backup-failure simulation does not apply on Windows — permissions model differs")
	}

	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	seed := map[string]interface{}{
		"logs-mode":         "obsidian",
		"installed_version": "1.0.0",
		"format_version":    "1",
	}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}
	originalBytes, _ := os.ReadFile(cfgPath)

	// Make the directory read + execute only — backup creation (new file in the
	// directory) will fail with EACCES; the existing config file can still be read.
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatalf("chmod dir read-only: %v", err)
	}
	// Restore directory permissions unconditionally so t.TempDir can clean up.
	defer func() { _ = os.Chmod(dir, 0o755) }()

	err := refreshManagedConfigKeys(cfgPath, placer)

	// Restore now so we can read the file for verification.
	_ = os.Chmod(dir, 0o755)

	if err == nil {
		t.Error("expected error when backup write fails, got nil — abort-on-backup-failure not enforced")
	}

	// The config must be unchanged: the main write must not have been attempted.
	afterBytes, readErr := os.ReadFile(cfgPath)
	if readErr != nil {
		t.Fatalf("read after: %v", readErr)
	}
	if !bytes.Equal(originalBytes, afterBytes) {
		t.Error("config file was modified despite backup failure — the config must remain unchanged when the backup cannot be written")
	}
}

// ---------------------------------------------------------------------------
// Tests: already-current short-circuit produces zero writes
// ---------------------------------------------------------------------------

// TestAlreadyCurrent_ZeroWrites_Decision verifies the zero-write guarantee for
// the already-current case at two levels (AC-2):
//
//   - Part A (decision gate): compareSemver returns 0 when installed == embedded,
//     satisfying the condition that gates the early return in runUpdateCommand.
//
//   - Part B (write boundary): applyUpdateDiff called with a zero-change diff
//     writes ONLY the config file (managed keys) and its backup — NO asset files.
//
// Boundary note: in runUpdateCommand the already-current path returns BEFORE
// calling applyUpdateDiff when delta==0 and the plan diff has no action entries.
// That early-return short-circuit is validated by Part A together with
// TestCompareSemver_ThreeStateDispatch. Part B drives applyUpdateDiff directly
// so the test fails if the write path regresses — not merely reconstructing the
// production decision logic as a local variable.
func TestAlreadyCurrent_ZeroWrites_Decision(t *testing.T) {
	// This test exercises the update write boundary directly. Keep every
	// data-home lookup inside the disposable test environment even if a future
	// apply path starts consulting installer state.
	clearDataHomeEnv(t)
	ResetDataHomeCache()
	t.Cleanup(ResetDataHomeCache)

	// This unit test drives the write boundary directly. Force the same
	// non-interactive mode used by headless update runs so an interactive test
	// process does not block in confirmApply waiting on the operator's TTY.
	previousNonInteractive := nonInteractiveFlag
	nonInteractiveFlag = true
	t.Cleanup(func() { nonInteractiveFlag = previousNonInteractive })

	// Part A — decision gate.
	if compareSemver(version, version) != 0 {
		t.Fatalf("compareSemver(version, version) must be 0 (already-current gate); got %d", compareSemver(version, version))
	}

	// Part B — write boundary: drive applyUpdateDiff with a zero-change diff
	// against a real temp config root.
	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	seed := map[string]interface{}{
		"installed_version": version,
		"format_version":    "1",
		"logs-mode":         "local",
	}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	// Zero-change diff: no ToCreate, ToUpdate, or ToRemove entries.
	diff := PlanDiff{
		ToCreate:        nil,
		ToUpdate:        nil,
		ToSkipHashMatch: []PlannedFile{{Component: "test", ConcreteDst: filepath.Join(dir, "agents", "test.md")}},
		ToRemove:        nil,
		LedgerErrors:    nil,
	}

	applyUpdateDiff(diff, cfgPath, placer)

	// Only managed configuration files may exist in the root; no asset files
	// must be created (zero-change diff = zero asset writes).
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	for _, e := range entries {
		name := e.Name()
		if name == ".team-harness.json" || name == "opencode.json" || strings.HasPrefix(name, ".team-harness.json.bak-") {
			continue
		}
		t.Errorf("unexpected file in config root after zero-change applyUpdateDiff: %q", name)
	}

	// Managed keys must be bumped by applyUpdateDiff.
	raw, readErr := os.ReadFile(cfgPath)
	if readErr != nil {
		t.Fatalf("read after: %v", readErr)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if result["installed_version"] != version {
		t.Errorf("installed_version = %v, want %v (managed key not bumped by applyUpdateDiff)", result["installed_version"], version)
	}
	assertOpencodeWorkflowGuide(t, placer.SettingsDocPath())
}

// ---------------------------------------------------------------------------
// Tests: update-opencode.ps1 static verify — AC-10
// ---------------------------------------------------------------------------

// TestUpdateOpencodePS1_StaticVerify asserts that bin/update-opencode.ps1
// contains the security-critical patterns required by AC-10:
//   - Exact-field asset-name match using -eq (SEC-002).
//   - .ToLowerInvariant() hash normalization (SEC-001).
//   - -UseBasicParsing and -TimeoutSec on download calls (SEC-003).
//   - Direct-run shape via ProcessStartInfo (not ShellExecuteEx path).
//   - Neutral temp binary filename: none of "update"/"install"/"setup"/"patch"
//     in the filename (UAC heuristic avoidance — AC-10).
//   - $args forwarding.
func TestUpdateOpencodePS1_StaticVerify(t *testing.T) {
	psPath := filepath.Join("..", "..", "bin", "update-opencode.ps1")
	content, err := os.ReadFile(psPath)
	if err != nil {
		t.Fatalf("could not read bin/update-opencode.ps1: %v", err)
	}
	src := string(content)

	checks := []struct {
		name    string
		pattern string
	}{
		// SEC-002: exact-field split and -eq comparison.
		{"exact-field-split: -split '\\s+'", `-split '\s+'`},
		{"exact-field-eq: -eq $Asset", `-eq $Asset`},
		// SEC-001: case-insensitive hash normalization.
		{"hash-normalization: ToLowerInvariant", `ToLowerInvariant()`},
		// SEC-003: -UseBasicParsing and -TimeoutSec on downloads.
		{"sums-download: UseBasicParsing", `-UseBasicParsing`},
		{"sums-download: TimeoutSec", `-TimeoutSec`},
		// Direct-run shape via ProcessStartInfo (mirrors install-opencode.ps1).
		{"direct-run: psi.FileName", `$psi.FileName`},
		{"direct-run: UseShellExecute=$false", `UseShellExecute = $false`},
		// $args forwarding.
		{"extra-args: $args", `$args`},
		// update subcommand passed to binary.
		{"update subcommand", `update --runtime opencode`},
	}

	for _, chk := range checks {
		if !strings.Contains(src, chk.pattern) {
			t.Errorf("update-opencode.ps1 missing required pattern (%s): %q", chk.name, chk.pattern)
		}
	}

	// Negative check (UAC heuristic avoidance — AC-10): the actual temp binary
	// filename must not contain any of the four Windows installer-detection trigger
	// words as a case-insensitive SUBSTRING (e.g. "foo-update.exe" would also
	// violate the heuristic).
	// Extract the filename from the $UpdaterPath assignment line.
	const updaterLinePrefix = `$UpdaterPath = Join-Path $TmpDir "`
	if uidx := strings.Index(src, updaterLinePrefix); uidx == -1 {
		t.Error("update-opencode.ps1 missing '$UpdaterPath = Join-Path $TmpDir' assignment (AC-10)")
	} else {
		rest := src[uidx+len(updaterLinePrefix):]
		if qidx := strings.Index(rest, `"`); qidx == -1 {
			t.Error("update-opencode.ps1: could not extract temp filename from $UpdaterPath assignment (AC-10)")
		} else {
			tempFilename := strings.ToLower(rest[:qidx])
			for _, trigger := range []string{"update", "install", "setup", "patch"} {
				if strings.Contains(tempFilename, trigger) {
					t.Errorf("update-opencode.ps1 temp binary filename %q contains UAC trigger word %q — Windows installer-detection heuristic violated (AC-10)", rest[:qidx], trigger)
				}
			}
		}
	}

	// Confirm the neutral filename is present.
	if !strings.Contains(src, "th-opencode-bootstrap.exe") {
		t.Error("update-opencode.ps1 missing neutral temp binary filename 'th-opencode-bootstrap.exe' (AC-10)")
	}

	// Negative check: Select-String must not be used for asset name lookup (SEC-002).
	if strings.Contains(src, "Select-String $Asset") || strings.Contains(src, "Select-String $asset") {
		t.Error("update-opencode.ps1 uses Select-String for asset lookup (SEC-002 violated: use exact-field -eq)")
	}
}

// TestUpdateOpencodePS1_NeutralTempFilename is a focused assertion that the
// Windows temp binary filename used by update-opencode.ps1 contains NONE of
// the four UAC-triggering words (AC-10 / Windows installer-detection heuristic).
//
// The filename "th-opencode-bootstrap.exe" is the expected neutral name.
// This test directly asserts the filename constant is clean — the ps1 static
// verify test (TestUpdateOpencodePS1_StaticVerify) confirms the file uses it.
func TestUpdateOpencodePS1_NeutralTempFilename(t *testing.T) {
	// The expected neutral temp binary filename (must be present in the ps1 file
	// and must contain none of the UAC trigger words).
	const neutralFilename = "th-opencode-bootstrap.exe"

	// Assert the filename itself contains no trigger words.
	for _, trigger := range []string{"update", "install", "setup", "patch"} {
		if strings.Contains(neutralFilename, trigger) {
			t.Errorf("neutral temp filename %q unexpectedly contains UAC trigger word %q (AC-10)", neutralFilename, trigger)
		}
	}

	// Assert the ps1 file uses this neutral filename.
	psPath := filepath.Join("..", "..", "bin", "update-opencode.ps1")
	content, err := os.ReadFile(psPath)
	if err != nil {
		t.Fatalf("could not read bin/update-opencode.ps1: %v", err)
	}
	if !strings.Contains(string(content), neutralFilename) {
		t.Errorf("update-opencode.ps1 must use neutral temp filename %q (AC-10)", neutralFilename)
	}
}

// ---------------------------------------------------------------------------
// Tests: installed-ahead no-downgrade guarantee (AC-3)
// ---------------------------------------------------------------------------

// TestInstalledAhead_VersionReadAndNoDowngradeGuarantee verifies the installed-ahead
// branch of runUpdateCommand (AC-3):
//   - readInstalledVersion correctly reads a version that is ahead of the binary.
//   - compareSemver(version, aheadVersion) < 0 — the correct gate for the branch.
//
// No-write structural guarantee: the installed-ahead branch in runUpdateCommand
// executes only fmt.Println calls and then returns immediately — there are no
// calls to applyUpdateDiff or refreshManagedConfigKeys on that path. The
// guarantee is enforced by the code structure, not by a runtime assertion, so
// this test validates the two real functions (readInstalledVersion, compareSemver)
// that determine whether the branch is entered.
func TestInstalledAhead_VersionReadAndNoDowngradeGuarantee(t *testing.T) {
	dir := t.TempDir()
	cfgPath := opencodeSettingsConfigPath(dir)

	// Seed with an installed_version that is AHEAD of the running binary.
	aheadVersion := "99.999.999"
	seed := map[string]interface{}{
		"installed_version": aheadVersion,
		"format_version":    "1",
		"logs-mode":         "obsidian",
		"logs-path":         "/my/vault",
	}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	// readInstalledVersion must correctly read the ahead version from the config.
	got := readInstalledVersion(cfgPath)
	if got != aheadVersion {
		t.Errorf("readInstalledVersion = %q, want %q", got, aheadVersion)
	}

	// The installed-ahead branch gate: compareSemver(embedded, installed) < 0.
	// If this fails, the no-downgrade branch would never be entered.
	delta := compareSemver(version, got)
	if delta >= 0 {
		t.Fatalf("installed-ahead branch condition not met: compareSemver(%q, %q) = %d, want < 0", version, got, delta)
	}
}

// ---------------------------------------------------------------------------
// Tests: applyUpdateDiff write behavior (AC-2, AC-5, partial AC-7)
// ---------------------------------------------------------------------------

// TestApplyUpdateDiff_NonInteractive_BumpsConfigAndNoAssets verifies that
// applyUpdateDiff with a zero-change PlanDiff (no ToCreate/ToUpdate/ToRemove):
//   - Bumps ONLY the installer-managed config keys (AC-5 / SEC-OC-R4 reused).
//   - Preserves ALL operator-owned keys byte-for-byte.
//   - Produces NO asset file writes (empty diff → zero asset entries — AC-2 / AC-7).
//   - Writes a timestamped backup before updating the config.
//
// In a test environment hasInteractiveInput() returns false (no controlling TTY),
// so the confirm gate is not reached and applyUpdateDiff proceeds directly to
// the write path — mirroring the non-interactive (CI / headless) execution path.
//
// Boundary note (AC-12 / decline-confirm = zero writes): the TTY-interactive
// confirm path (operator answers "n") cannot be exercised in unit tests because
// confirmApply() opens /dev/tty directly and there is no controlling terminal
// in the test harness. The zero-write guarantee for the decline path is
// structurally enforced by the early return in applyUpdateDiff before the
// ApplyPlan and refreshManagedConfigKeys calls.
func TestApplyUpdateDiff_NonInteractive_BumpsConfigAndNoAssets(t *testing.T) {
	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	// Seed with an old version and a mix of operator keys.
	seed := map[string]interface{}{
		"installed_version": "1.0.0",
		"format_version":    "1",
		"logs-mode":         "obsidian",
		"logs-path":         "/vault/work",
		"logs-subfolder":    "th",
		"my-custom-key":     "preserve-me",
	}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	// Call applyUpdateDiff with a zero-change diff (no ToCreate/ToUpdate/ToRemove).
	// This exercises the code path reached in runUpdateCommand when:
	//   (a) delta == 0 but files diverged from the recorded version, OR
	//   (b) delta > 0 (update-available) and ComputePlan returns an empty diff.
	// In both cases applyUpdateDiff is the write gate — it bumps config and
	// writes zero asset files.
	diff := PlanDiff{
		ToCreate:        nil,
		ToUpdate:        nil,
		ToSkipHashMatch: nil,
		ToRemove:        nil,
		LedgerErrors:    nil,
	}
	applyUpdateDiff(diff, cfgPath, placer)

	// Managed keys must be overwritten with binary's values.
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read after: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if result["installed_version"] != version {
		t.Errorf("installed_version = %v, want %v (managed key not bumped)", result["installed_version"], version)
	}
	if result["format_version"] != "1" {
		t.Errorf("format_version = %v, want 1 (managed key not correct)", result["format_version"])
	}
	if _, ok := result["updated_at"]; !ok {
		t.Error("updated_at missing after applyUpdateDiff")
	}

	// Operator keys must survive byte-for-byte (SEC-OC-R4 / AC-5).
	if result["logs-mode"] != "obsidian" {
		t.Errorf("logs-mode = %v, want obsidian (operator key clobbered)", result["logs-mode"])
	}
	if result["logs-path"] != "/vault/work" {
		t.Errorf("logs-path = %v, want /vault/work (operator key clobbered)", result["logs-path"])
	}
	if result["logs-subfolder"] != "th" {
		t.Errorf("logs-subfolder = %v, want th (operator key clobbered)", result["logs-subfolder"])
	}
	if result["my-custom-key"] != "preserve-me" {
		t.Errorf("my-custom-key = %v, want preserve-me (unknown operator key clobbered)", result["my-custom-key"])
	}

	// Confirm ZERO asset files were created (empty diff = no asset writes).
	// The config root must contain only managed configuration and its backup.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	for _, e := range entries {
		name := e.Name()
		if name == ".team-harness.json" || name == "opencode.json" || strings.HasPrefix(name, ".team-harness.json.bak-") {
			continue
		}
		t.Errorf("unexpected file in config root after empty-diff apply: %q (zero asset writes expected)", name)
	}

	// Confirm the backup was written (timestamped .bak- suffix present).
	bakFound := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".team-harness.json.bak-") {
			bakFound = true
			break
		}
	}
	if !bakFound {
		t.Error("expected a timestamped backup (.team-harness.json.bak-*) but none found")
	}
	assertOpencodeWorkflowGuide(t, placer.SettingsDocPath())
}

func assertOpencodeWorkflowGuide(t *testing.T, path string) {
	t.Helper()
	configured, err := opencodeWorkflowGuideConfigured(path)
	if err != nil {
		t.Fatalf("inspect workflow instructions: %v", err)
	}
	if !configured {
		t.Error("native TH workflow guide is not registered")
	}
}

// ---------------------------------------------------------------------------
// Tests: persistResolvedTierProvider / applyUpdateDiff tier-provider persistence
// ---------------------------------------------------------------------------

// TestApplyUpdateDiff_PersistsResolvedTierProvider_Issue442 is the regression
// guard for the PR #442 review finding: an "update --opencode-tier
// <newprovider>" run must persist the NEW resolved provider into
// .team-harness.json's opencode.cost_tier_provider key, not leave the stale
// old provider in place. Without the fix, a later flag-less `update` would
// resolve the stale persisted value (via resolveActiveTierProvider's
// persisted-config fallback) and silently regenerate agent files back to the
// old provider.
//
// A synthetic second curated provider is registered for this test only — the
// shipped curated map has only "anthropic" today, but the persistence bug is
// about the provider SWITCH, not about any specific provider's content.
func TestApplyUpdateDiff_PersistsResolvedTierProvider_Issue442(t *testing.T) {
	origFamily := providerTierFamily
	defer func() { providerTierFamily = origFamily }()
	providerTierFamily = map[string]map[string]string{
		"anthropic":    origFamily["anthropic"],
		"other-vendor": {"default": "other-model"},
	}

	prevRuntime, prevFlag, prevFlagSet := runtimeFlag, opencodeTierFlag, opencodeTierFlagSet
	defer func() { runtimeFlag, opencodeTierFlag, opencodeTierFlagSet = prevRuntime, prevFlag, prevFlagSet }()
	runtimeFlag = "opencode"
	opencodeTierFlag = "other-vendor"
	opencodeTierFlagSet = true

	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	seed := map[string]interface{}{
		"installed_version":           "1.0.0",
		"format_version":              "1",
		"logs-mode":                   "local",
		"opencode.cost_tier_provider": "anthropic",
	}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	applyUpdateDiff(PlanDiff{}, cfgPath, placer)

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read after: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if result["opencode.cost_tier_provider"] != "other-vendor" {
		t.Errorf("opencode.cost_tier_provider = %v, want %q (new provider must be persisted, not the stale old one)", result["opencode.cost_tier_provider"], "other-vendor")
	}

	// The silent-revert regression: a LATER flag-less update must resolve the
	// NEW persisted provider, not the stale one.
	opencodeTierFlag = ""
	opencodeTierFlagSet = false
	got, err := resolveActiveTierProvider(placer)
	if err != nil {
		t.Fatalf("resolveActiveTierProvider: %v", err)
	}
	if got != "other-vendor" {
		t.Errorf("a later flag-less update resolved %q, want %q (silent-revert regression)", got, "other-vendor")
	}
}

// TestApplyUpdateDiff_TierProviderClearedWhenFlagEmpty verifies that an
// explicit "--opencode-tier=" (clear back to baseline) during update persists
// the cleared state — the opencode.cost_tier_provider key is removed, not left
// at its prior persisted value.
func TestApplyUpdateDiff_TierProviderClearedWhenFlagEmpty(t *testing.T) {
	prevRuntime, prevFlag, prevFlagSet := runtimeFlag, opencodeTierFlag, opencodeTierFlagSet
	defer func() { runtimeFlag, opencodeTierFlag, opencodeTierFlagSet = prevRuntime, prevFlag, prevFlagSet }()
	runtimeFlag = "opencode"
	parseDispatchFlags([]string{"--opencode-tier="})

	dir := t.TempDir()
	placer := newOpencodePlacerAt(dir)
	cfgPath := opencodeSettingsConfigPath(dir)

	seed := map[string]interface{}{
		"installed_version":           "1.0.0",
		"format_version":              "1",
		"logs-mode":                   "local",
		"opencode.cost_tier_provider": "anthropic",
	}
	seedBytes, _ := json.Marshal(seed)
	if err := os.WriteFile(cfgPath, seedBytes, 0o644); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	applyUpdateDiff(PlanDiff{}, cfgPath, placer)

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read after: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if _, ok := result["opencode.cost_tier_provider"]; ok {
		t.Errorf("opencode.cost_tier_provider = %v, want absent (explicit empty flag must clear the persisted provider)", result["opencode.cost_tier_provider"])
	}
}

// ---------------------------------------------------------------------------
// Tests: update-opencode.sh static verify — AC-9 / AC-10
// ---------------------------------------------------------------------------

// TestUpdateOpencodesSH_StaticVerify asserts that bin/update-opencode.sh
// contains the security- and correctness-critical patterns required by AC-9
// and AC-10:
//
//   - AC-9: cheap VERSION pre-check fetches releases/latest/download/VERSION;
//     exits 0 without downloading the binary when installed == latest.
//   - AC-10: SHA256 verification uses the anchored exact-asset-name match
//     (awk $2==a, not grep/substring), sha256sum/shasum tool selection with
//     fail-closed fallback, and dispatches `update --runtime opencode`.
//
// The shell script is not executed — this is a static content analysis
// (mirrors TestUpdateOpencodePS1_StaticVerify for the Unix bootstrap).
func TestUpdateOpencodesSH_StaticVerify(t *testing.T) {
	shPath := filepath.Join("..", "..", "bin", "update-opencode.sh")
	content, err := os.ReadFile(shPath)
	if err != nil {
		t.Fatalf("could not read bin/update-opencode.sh: %v", err)
	}
	src := string(content)

	checks := []struct {
		name    string
		pattern string
	}{
		// AC-9: VERSION pre-check present.
		{"version-precheck: VERSION asset fetch", `BASE_URL}/VERSION`},
		// AC-9: already-current short-circuit exits 0 without downloading.
		{"already-current: exit 0 branch", `exit 0`},
		// AC-10: anchored exact-asset-name match (awk field-2 equality, not substring).
		{"exact-field-awk: $2==a", `$2==a`},
		// AC-10: sha256sum tool selection with shasum fallback.
		{"hash-tool: sha256sum check", `sha256sum`},
		{"hash-tool: shasum fallback", `shasum`},
		// AC-10: fail-closed when neither hash tool is available.
		{"hash-tool: fail-closed exit", `no sha256sum or shasum`},
		// AC-10: update subcommand dispatched to binary.
		{"update subcommand", `update --runtime opencode`},
		// AC-10: $@ forwarding for --opencode-dir / --non-interactive.
		{"extra-args: $@", `"$@"`},
	}

	for _, chk := range checks {
		if !strings.Contains(src, chk.pattern) {
			t.Errorf("update-opencode.sh missing required pattern (%s): %q", chk.name, chk.pattern)
		}
	}

	// Negative check (AC-10): must NOT use grep/substring for asset-name lookup
	// (exact-field awk is required).
	if strings.Contains(src, "grep $ASSET") || strings.Contains(src, "grep ${ASSET}") {
		t.Error("update-opencode.sh uses grep for asset lookup (AC-10 violated: use anchored awk $2==a)")
	}
}
