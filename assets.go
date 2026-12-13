// Package teamharness provides the embedded filesystem of skills, guides and
// hooks for the Team Harness installer binary.
package teamharness

import (
	"embed"
	"io/fs"
)

// Embed references with underscore-prefixed paths such as references/_shared.
//
//go:embed all:references skills hooks runtime/schema/runtime-docs.json docs/*.md
//go:embed installer-assets/opencode-commands installer-assets/opencode-skills installer-assets/opencode-resources.json
var embeddedAssets embed.FS

var installerAssets = withSharedOpenCodeResources(embeddedAssets)

// FS returns the read-only embedded filesystem containing runtime assets.
// Imported by the installer binary (cmd/install) as the canonical
// byte source; the binary is fully self-contained and does not require a repo
// clone at runtime.
func FS() fs.FS {
	return installerAssets
}
