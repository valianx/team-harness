package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestWriteAtomicSecret_Mode0600 verifies that writeAtomicSecret creates the
// destination at mode 0o600. os.CreateTemp defaults to 0o600 and os.Rename
// preserves the source inode's permissions on POSIX, so the live file is
// always 0o600 regardless of what mode the destination previously had.
func TestWriteAtomicSecret_Mode0600(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits not enforced on Windows")
	}

	dir := t.TempDir()
	dest := filepath.Join(dir, ".claude.json")
	payload := []byte(`{"mcpServers":{}}` + "\n")

	if err := writeAtomicSecret(dest, payload); err != nil {
		t.Fatalf("writeAtomicSecret: %v", err)
	}

	info, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("stat %q: %v", dest, err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("mode = %04o, want 0o600 (B1: secrets-at-rest regression)", got)
	}
}

// TestWriteAtomicSecret_ContentCorrect verifies that the exact payload lands
// in the destination file — no truncation, no corruption.
func TestWriteAtomicSecret_ContentCorrect(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, ".claude.json")
	payload := []byte(`{"mcpServers":{"memory":{"type":"http","url":"https://mcp.example.com/mcp"}}}` + "\n")

	if err := writeAtomicSecret(dest, payload); err != nil {
		t.Fatalf("writeAtomicSecret: %v", err)
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read dest: %v", err)
	}
	if string(got) != string(payload) {
		t.Errorf("content mismatch:\n got  %q\n want %q", got, payload)
	}
}

// TestWriteAtomicSecret_NoTempFileLeak verifies that on a successful write no
// .claude.json.tmp-* staging file is left behind in the parent directory.
// The final os.Rename consumes the temp file atomically; any leftover indicates
// a broken cleanup path that could expose partial secrets.
func TestWriteAtomicSecret_NoTempFileLeak(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, ".claude.json")

	if err := writeAtomicSecret(dest, []byte(`{"foo":"bar"}`+"\n")); err != nil {
		t.Fatalf("writeAtomicSecret: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %q: %v", dir, err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".claude.json.tmp-") {
			t.Errorf("temp file leaked after successful write: %s (B1: os.Rename should consume it)", e.Name())
		}
	}
}

// TestCopyBackupHardened_Mode0600 verifies that copyBackupHardened creates the
// destination file at mode 0o600. The backup contains the previous bearer token
// and API key, so it must be owner-read/write only — same contract as the live
// ~/.claude.json written by writeAtomicSecret.
func TestCopyBackupHardened_Mode0600(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits not enforced on Windows")
	}

	dir := t.TempDir()
	src := filepath.Join(dir, "src.json")
	dest := filepath.Join(dir, "dest.json.bak")

	if err := os.WriteFile(src, []byte(`{"mcpServers":{}}`+"\n"), 0o600); err != nil {
		t.Fatalf("setup src: %v", err)
	}

	if err := copyBackupHardened(src, dest, 0o600); err != nil {
		t.Fatalf("copyBackupHardened: %v", err)
	}

	info, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("stat dest: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("backup mode = %04o, want 0o600 (B-L1: backup must protect old bearer token)", got)
	}
}

// TestCopyBackupHardened_RejectsSymlinkAtDest verifies that copyBackupHardened
// refuses to follow a symlink pre-placed at the backup destination path. Without
// O_NOFOLLOW|O_EXCL, an attacker who knows the timestamped backup path could
// redirect the old secret to a path they control.
func TestCopyBackupHardened_RejectsSymlinkAtDest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("os.Symlink requires elevated privileges on Windows; O_NOFOLLOW is not available (documented residual)")
	}

	dir := t.TempDir()
	outside := t.TempDir() // attacker-controlled escape target

	src := filepath.Join(dir, "src.json")
	if err := os.WriteFile(src, []byte(`{"token":"secret"}`+"\n"), 0o600); err != nil {
		t.Fatalf("setup src: %v", err)
	}

	// Pre-plant a symlink at the backup destination pointing outside dir.
	backupDest := filepath.Join(dir, ".claude.json.bak-20060102-150405")
	escapeTarget := filepath.Join(outside, "stolen-secret.json")
	if err := os.Symlink(escapeTarget, backupDest); err != nil {
		t.Fatalf("create symlink at backup dest: %v", err)
	}

	err := copyBackupHardened(src, backupDest, 0o600)
	if err == nil {
		t.Fatal("copyBackupHardened returned nil — expected symlink at backup dest to be rejected (B-L1)")
	}

	// The escape target must NOT have been written.
	if _, statErr := os.Stat(escapeTarget); !os.IsNotExist(statErr) {
		content, _ := os.ReadFile(escapeTarget)
		t.Errorf("secret was written to escape target through symlink (B-L1 regression): %q", content)
	}
}

// TestClaudeCodePlacer_Place_RejectsSymlinkInParentPath verifies that a
// symlink planted at a path component BELOW configRoot and ABOVE the
// destination file is rejected by lstatWalkForWrite before any write occurs
// (SEC-DR-3 / B3). Before B3, claudeCodePlacer.Place called writeBytesToDest
// (plain os.WriteFile) which would follow the symlink.
func TestClaudeCodePlacer_Place_RejectsSymlinkInParentPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("os.Symlink requires elevated privileges on Windows")
	}

	configRoot := t.TempDir()
	outside := t.TempDir() // escape target outside configRoot

	// Plant a symlink at configRoot/evil-dir → outside.
	symlinkDir := filepath.Join(configRoot, "evil-dir")
	if err := os.Symlink(outside, symlinkDir); err != nil {
		t.Fatalf("create symlink in parent path: %v", err)
	}

	placer := newClaudeCodePlacerAt(configRoot)
	_, err := placer.Place([]byte("secret content"), "{config_root}/evil-dir/agent.md", "agent")
	if err == nil {
		t.Fatal("Place returned nil — expected symlink in parent path to be rejected (B3 / SEC-DR-3)")
	}
	if !strings.Contains(err.Error(), "symbolic link") {
		t.Errorf("error does not mention symbolic link: %v\n(B3: lstatWalkForWrite should identify the symlink component)", err)
	}

	// The file must NOT have been created through the symlink.
	escapedPath := filepath.Join(outside, "agent.md")
	if _, statErr := os.Stat(escapedPath); !os.IsNotExist(statErr) {
		t.Error("file was written through symlink into outside/ — directory-symlink escape succeeded (B3 regression)")
	}
}

// TestClaudeCodePlacer_Place_RejectsSymlinkAtLeaf verifies that a symlink
// planted AT the destination file is rejected by the O_NOFOLLOW flag on the
// leaf open (SEC-DR-3 / B3). lstatWalkForWrite checks only parent path
// components; O_NOFOLLOW in writeLeafNoFollow catches a symlink at the leaf
// itself. Before B3 there was no O_NOFOLLOW on the claude-code placer path.
//
// Note: O_NOFOLLOW is a POSIX primitive. On Windows, protection rests on the
// per-component Lstat reparse-point rejection in lstatWalkForWrite; see
// hardened_write_windows.go.
func TestClaudeCodePlacer_Place_RejectsSymlinkAtLeaf(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("O_NOFOLLOW is a no-op on Windows; leaf protection is via Lstat walk (SEC-DR-3 doc)")
	}

	configRoot := t.TempDir()
	outside := t.TempDir() // escape zone outside configRoot

	// Create the parent directory inside configRoot (a real dir, not a symlink).
	agentsDir := filepath.Join(configRoot, "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatalf("mkdir agents: %v", err)
	}

	// Plant a symlink at the leaf destination pointing to a file outside configRoot.
	leafSymlink := filepath.Join(agentsDir, "escape.md")
	escapeTarget := filepath.Join(outside, "escape.md")
	if err := os.Symlink(escapeTarget, leafSymlink); err != nil {
		t.Fatalf("create leaf symlink: %v", err)
	}

	placer := newClaudeCodePlacerAt(configRoot)
	_, err := placer.Place([]byte("secret content"), "{config_root}/agents/escape.md", "agent")
	if err == nil {
		t.Fatal("Place returned nil — expected O_NOFOLLOW to reject symlink at leaf (B3 / SEC-DR-3)")
	}

	// The escape target must NOT have been written.
	if _, statErr := os.Stat(escapeTarget); !os.IsNotExist(statErr) {
		content, _ := os.ReadFile(escapeTarget)
		t.Errorf("escape target was written through leaf symlink (B3 regression): %q", content)
	}
}
