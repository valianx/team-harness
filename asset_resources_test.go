package teamharness

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestInstallerAssetBoundary(t *testing.T) {
	entries, err := embeddedAssets.ReadDir("installer-assets")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "opencode-") {
			t.Errorf("unexpected installer payload: %s", entry.Name())
		}
	}
	index, err := embeddedAssets.ReadFile("installer-assets/opencode-resources.json")
	if err != nil {
		t.Fatal(err)
	}
	var aliases map[string]string
	if err := json.Unmarshal(index, &aliases); err != nil {
		t.Fatal(err)
	}
	for key, source := range aliases {
		target := openCodeSkills + "/" + key
		if _, err := fs.Stat(embeddedAssets, target); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("expected no physical copy of %s, got %v", target, err)
		}
		want, err := embeddedAssets.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := fs.ReadFile(FS(), target); err != nil || !bytes.Equal(got, want) {
			t.Errorf("cannot resolve %s from %s: %v", target, source, err)
		}
	}
}

func TestSharedOpenCodeResources(t *testing.T) {
	const resource = "interactive-presentation/references/templates/package-lock.json"
	canonical, err := fs.ReadFile(embeddedAssets, "skills/"+resource)
	if err != nil {
		t.Fatal(err)
	}
	projection, err := fs.Sub(FS(), openCodeSkills)
	if err != nil {
		t.Fatal(err)
	}
	if err := fstest.TestFS(projection, resource, "th-find-bugs/SKILL.md"); err != nil {
		t.Fatal(err)
	}
	installed, err := fs.ReadFile(projection, resource)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(installed, canonical) {
		t.Fatal("projected resource differs from the canonical file")
	}
}
