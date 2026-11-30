package teamharness

import (
	"bytes"
	"io/fs"
	"testing"
	"testing/fstest"
)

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
