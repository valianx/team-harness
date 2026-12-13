package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// opencodeCopyableSkillExt is the fail-closed allowlist for skill asset
// extensions (layer c — SEC-DR-2 hardening). Only these extensions are copied
// into .opencode/skills/; any other extension (binaries, .exe, .pyd, .wasm,
// extension-less files) is skipped with a logged note.
//
// The list is derived from the real skills/**/references/ trees:
// .md, .txt, .toml, .html, .py (render_excalidraw.py), .json, .yaml/.yml,
// .svg, .png, .mjs (deterministic skill helpers), and the
// interactive-presentation scaffold sources (.ts/.tsx/.css/.js plus .lock for
// the uv/npm lockfiles that pin the scaffold's dependency versions).
// .vue preserves Slidev addon source; .tgz preserves its inert, project-owned
// npm archive. Installation copies the archive without unpacking or executing it.
//
// Note: .py is on the allowlist because render_excalidraw.py is a legitimate
// first-party skill asset. .venv Python files share the .py extension but are
// blocked by layers (a) and (b) on their dot-segment path before this check.
var opencodeCopyableSkillExt = map[string]bool{
	".md":   true,
	".txt":  true,
	".toml": true,
	".html": true,
	".py":   true,
	".json": true,
	".yaml": true,
	".yml":  true,
	".svg":  true,
	".png":  true,
	".mjs":  true,
	".ts":   true,
	".tsx":  true,
	".css":  true,
	".js":   true,
	".lock": true,
	".vue":  true,
	".tgz":  true,
}

// buildSkillComponents returns one ComponentManifest per projected opencode
// skill file, mirroring the buildHookSubdirComponents pattern (one component
// per file). The installer-assets projection is the complete OpenCode source;
// it keeps native adapters and shared references under one explicit root.
//
// Source: installer-assets/opencode-skills/<rel>
// Emit:   {config_root}/skills/<rel>  (preserves the subfolder path verbatim)
func buildSkillComponents(embeddedFS fs.FS) ([]ComponentManifest, error) {
	var components []ComponentManifest
	appendComponent := func(source, rel string) {
		compIDBase := strings.NewReplacer(
			"/", "-",
			".", "-",
			"_", "-",
		).Replace(rel)
		compIDBase = strings.Trim(compIDBase, "-")
		components = append(components, ComponentManifest{
			SchemaVersion:  1,
			Component:      "skill-" + compIDBase,
			Module:         "opencode-harness",
			Kind:           "skill",
			Source:         source,
			Cost:           "low",
			Stability:      "stable",
			DefaultInstall: true,
			Emits: OwnershipTags{
				Files:      []string{"{config_root}/skills/" + rel},
				ConfigKeys: []string{},
			},
		})
	}

	err := fs.WalkDir(embeddedFS, "installer-assets/opencode-skills", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(p, "installer-assets/opencode-skills/")
		if !isCopyableProjectedSkillPath(rel) {
			return nil
		}
		appendComponent(p, rel)
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("walk projected opencode skills: %w", err)
	}

	return components, nil
}

func isCopyableProjectedSkillPath(rel string) bool {
	segments := strings.Split(rel, "/")
	if len(segments) < 2 || segments[0] == "" {
		return false
	}
	for _, segment := range segments {
		if strings.HasPrefix(segment, ".") || strings.HasPrefix(segment, "_") {
			return false
		}
	}
	return opencodeCopyableSkillExt[strings.ToLower(path.Ext(rel))]
}

// buildCommandComponents returns one ComponentManifest per .md file in
// installer-assets/opencode-commands/. Each file is emitted as a `command` kind
// component to {config_root}/commands/<name>.md.
//
// The source directory is installer-assets/ (not skills/) because these files
// are shipped installer payload. Changes belong to the installer release
// review and may require the appropriate release/version update.
//
// The command surface undergoes the standard transformToOpencode command
// transform (kind == "command"), which projects the frontmatter into the
// opencode command shape and applies the anti-injection gate.
func buildCommandComponents(embeddedFS fs.FS) ([]ComponentManifest, error) {
	const srcDir = "installer-assets/opencode-commands"

	entries, err := fs.ReadDir(embeddedFS, srcDir)
	if err != nil {
		return nil, fmt.Errorf("read dir %q: %w", srcDir, err)
	}

	var components []ComponentManifest
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}

		name := strings.TrimSuffix(e.Name(), ".md")

		// Derive a safe kebab component ID.
		compIDBase := strings.NewReplacer(".", "-", "_", "-").Replace(name)
		compID := "command-" + compIDBase

		components = append(components, ComponentManifest{
			SchemaVersion:  1,
			Component:      compID,
			Module:         "opencode-harness",
			Kind:           "command",
			Source:         srcDir + "/" + e.Name(),
			Cost:           "low",
			Stability:      "stable",
			DefaultInstall: true,
			Emits: OwnershipTags{
				Files:      []string{"{config_root}/commands/" + e.Name()},
				ConfigKeys: []string{},
			},
		})
	}

	return components, nil
}

// buildOpencodeManifests lists the native commands, skills and inert references.
func buildOpencodeManifests() ([]ModuleManifest, []ComponentManifest, error) {
	embeddedFS := EmbeddedAssets()

	// Collect skill components (closes the skills-copy drift).
	skillComponents, err := buildSkillComponents(embeddedFS)
	if err != nil {
		return nil, nil, fmt.Errorf("build skill components: %w", err)
	}

	// Collect command components (the /th-update command and any future commands).
	commandComponents, err := buildCommandComponents(embeddedFS)
	if err != nil {
		return nil, nil, fmt.Errorf("build command components: %w", err)
	}

	// Collect agent reference documents (runtime-read, non-dispatchable).
	referenceComponents, err := buildReferenceComponents(embeddedFS)
	if err != nil {
		return nil, nil, fmt.Errorf("build reference components: %w", err)
	}
	documentComponents, err := buildRuntimeDocumentComponents(embeddedFS)
	if err != nil {
		return nil, nil, fmt.Errorf("build runtime document components: %w", err)
	}

	allComponents := make([]ComponentManifest, 0,
		len(skillComponents)+len(commandComponents)+len(referenceComponents)+len(documentComponents))
	allComponents = append(allComponents, skillComponents...)
	allComponents = append(allComponents, commandComponents...)
	allComponents = append(allComponents, referenceComponents...)
	allComponents = append(allComponents, documentComponents...)

	// Build the module manifest listing all component IDs AFTER assembling the
	// full component slice (keeps orphan-check safe).
	componentIDs := make([]string, 0, len(allComponents))
	for _, c := range allComponents {
		componentIDs = append(componentIDs, c.Component)
	}

	module := ModuleManifest{
		SchemaVersion:  1,
		Module:         "opencode-harness",
		Description:    "Team Harness skills and commands for OpenCode",
		DefaultInstall: "always",
		Components:     componentIDs,
	}

	return []ModuleManifest{module}, allComponents, nil
}

func isCopyableReferencePath(rel string) bool {
	segments := strings.Split(rel, "/")
	for _, seg := range segments {
		if seg == "" || strings.HasPrefix(seg, ".") {
			return false
		}
	}
	return strings.HasSuffix(rel, ".md") && path.Base(rel) != "README.md"
}

// Keep the established installed reference path so native guide registrations
// survive upgrades. OpenCode only registers agents below its agents directory.
func buildReferenceComponents(embeddedFS fs.FS) ([]ComponentManifest, error) {
	var components []ComponentManifest

	err := fs.WalkDir(embeddedFS, "references", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(p, "references/")
		if !isCopyableReferencePath(rel) {
			return nil
		}
		compIDBase := strings.NewReplacer(
			"/", "-",
			".", "-",
			"_", "-",
		).Replace(rel)
		compIDBase = strings.Trim(compIDBase, "-")
		configKeys := []string{}
		if "th-references/agents/"+rel == opencodeGuideRelativePath {
			configKeys = []string{opencodeGuideOwnershipKey}
		}
		components = append(components, ComponentManifest{
			SchemaVersion:  1,
			Component:      "reference-" + compIDBase,
			Module:         "opencode-harness",
			Kind:           "reference",
			Source:         p,
			Cost:           "low",
			Stability:      "stable",
			DefaultInstall: true,
			Emits: OwnershipTags{
				Files:      []string{"{config_root}/th-references/agents/" + rel},
				ConfigKeys: configKeys,
			},
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk workflow references: %w", err)
	}

	return components, nil
}

func opencodeRuntimeTransform(src []byte, kind, _ string) ([]byte, error) {
	return transformToOpencode(src, kind)
}
