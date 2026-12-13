package main

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
)

func TestEmbeddedAssets_ShipsGuidesWithoutAgentManifests(t *testing.T) {
	embedded := EmbeddedAssets()
	for _, path := range []string{"references/architect.md", "references/_shared/native-workflow-guide.md"} {
		data, err := fs.ReadFile(embedded, path)
		if err != nil || len(data) == 0 {
			t.Fatalf("cannot load guide %s: %v", path, err)
		}
	}
	for _, path := range []string{"agents", ".codex/agents"} {
		if _, err := fs.Stat(embedded, path); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("installer embeds an agent directory %s: %v", path, err)
		}
	}
}

// TestEmbeddedAssets_SkillsPresent asserts that skills/ has at least 1 .md file.
// The exact count is intentionally loose here — skills are updated more
// frequently than agents and an exact count would require this test to change
// every time a new skill is added.
func TestEmbeddedAssets_SkillsPresent(t *testing.T) {
	embedded := EmbeddedAssets()
	var skillFiles []string
	err := fs.WalkDir(embedded, "skills", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			skillFiles = append(skillFiles, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir skills: %v", err)
	}
	if len(skillFiles) == 0 {
		t.Error("no .md files found under skills/ in embedded FS")
	}
}

// TestEmbeddedAssets_HooksPresent asserts that hooks/ contains at least one .sh
// file (the hook scripts).
func TestEmbeddedAssets_HooksPresent(t *testing.T) {
	embedded := EmbeddedAssets()
	var hookFiles []string
	err := fs.WalkDir(embedded, "hooks", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".sh") {
			hookFiles = append(hookFiles, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir hooks: %v", err)
	}
	if len(hookFiles) == 0 {
		t.Error("no .sh files found under hooks/ in embedded FS")
	}
}

// TestEmbeddedAssets_HooksConfigJSONRetired asserts that hooks/config.json —
// the Go installer's CC wiring template — no longer exists in the embedded
// FS. The CC install path was retired in the hook Bash->TS cutover (#446):
// the marketplace plugin's .claude-plugin/hooks.json is the only CC wiring
// path now, and config.json is not rewired to it.
func TestEmbeddedAssets_HooksConfigJSONRetired(t *testing.T) {
	embedded := EmbeddedAssets()

	if _, err := fs.ReadFile(embedded, "hooks/config.json"); err == nil {
		t.Fatal("hooks/config.json still present in embedded FS — the Go installer's CC path was retired and this file should have been deleted")
	}
}
