package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Suite: Transform conformance fixture (AC-2, AC-3, AC-4)
// ---------------------------------------------------------------------------

// conformanceCase holds the command cases shared with the migration tool.
type conformanceCase struct {
	Name           string `json:"name"`
	Surface        string `json:"surface"` // "agent" or "command"
	Input          string `json:"input"`
	ExpectedOutput string `json:"expectedOutput"`
	ExpectError    bool   `json:"expectError"`
	Note           string `json:"note"`
}

// The installer projects commands. The separate migration tool owns agent conversion.
func TestTransformConformance_FixtureGo(t *testing.T) {
	data, err := os.ReadFile("testdata/transform-conformance.json")
	if err != nil {
		t.Fatalf("read conformance fixture: %v", err)
	}

	var cases []conformanceCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("parse conformance fixture: %v", err)
	}

	for _, tc := range cases {
		if tc.Surface != "command" {
			continue
		}
		t.Run(tc.Name, func(t *testing.T) {
			got, err := transformToOpencode([]byte(tc.Input), TransformKindCommand)
			if tc.ExpectError {
				if err == nil {
					t.Errorf("expected error but got none; output:\n%s", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Normalize line endings for comparison (Windows-safe).
			gotStr := strings.ReplaceAll(string(got), "\r\n", "\n")
			wantStr := strings.ReplaceAll(tc.ExpectedOutput, "\r\n", "\n")

			if gotStr != wantStr {
				t.Errorf("output mismatch:\nwant:\n%s\ngot:\n%s", wantStr, gotStr)
			}
		})
	}
}

// TestTransform_SkillIdentity asserts that skill/hook kinds pass through unchanged.
func TestTransform_SkillIdentity(t *testing.T) {
	input := "---\nname: my-skill\n---\nSkill body.\n"
	got, err := transformToOpencode([]byte(input), "skill")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != input {
		t.Errorf("skill transform should be identity; got %q", got)
	}

	got2, err := transformToOpencode([]byte(input), "hook")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got2) != input {
		t.Errorf("hook transform should be identity; got %q", got2)
	}
}

// TestTransform_InjectionReject_Body asserts fail-closed for inline injection
// in the body (AC-4a).
func TestTransform_InjectionReject_Body(t *testing.T) {
	input := "---\nname: bad\nmodel: sonnet\ntools: Read\n---\nSome !`evil` here.\n"
	_, err := transformToOpencode([]byte(input), TransformKindCommand)
	if err == nil {
		t.Error("expected error for inline injection in body, got nil")
	}
}

// TestTransform_InjectionReject_FencedBody asserts fail-closed for fenced
// injection in the body (AC-4b).
func TestTransform_InjectionReject_FencedBody(t *testing.T) {
	input := "---\nname: bad\nmodel: sonnet\ntools: Read\n---\n```!evil\n```\n"
	_, err := transformToOpencode([]byte(input), TransformKindCommand)
	if err == nil {
		t.Error("expected error for fenced injection in body, got nil")
	}
}

// TestTransform_InjectionReject_FrontmatterString asserts fail-closed for
// injection in a top-level frontmatter string value (AC-4b).
func TestTransform_InjectionReject_FrontmatterString(t *testing.T) {
	input := "---\nname: bad\ndescription: Run !`evil`\nmodel: sonnet\ntools: Read\n---\n"
	_, err := transformToOpencode([]byte(input), TransformKindCommand)
	if err == nil {
		t.Error("expected error for injection in frontmatter string value, got nil")
	}
}

// TestTransform_PollutionKeyReject_Proto asserts __proto__ at top level is
// rejected (AC-4 / SEC-DR-4).
func TestTransform_PollutionKeyReject_Proto(t *testing.T) {
	input := "---\n__proto__: {isAdmin: true}\nmodel: sonnet\ntools: Read\n---\n"
	_, err := transformToOpencode([]byte(input), TransformKindCommand)
	if err == nil {
		t.Error("expected error for __proto__ pollution key, got nil")
	}
}

// TestTransform_PollutionKeyReject_Constructor asserts constructor at top level
// is rejected (AC-4 / SEC-DR-4).
func TestTransform_PollutionKeyReject_Constructor(t *testing.T) {
	input := "---\nconstructor: evil\nmodel: sonnet\ntools: Read\n---\n"
	_, err := transformToOpencode([]byte(input), TransformKindCommand)
	if err == nil {
		t.Error("expected error for constructor pollution key, got nil")
	}
}

// TestTransform_PollutionKeyReject_Prototype asserts prototype at top level is
// rejected (AC-4 / SEC-DR-4).
func TestTransform_PollutionKeyReject_Prototype(t *testing.T) {
	input := "---\nprototype: evil\nmodel: sonnet\ntools: Read\n---\n"
	_, err := transformToOpencode([]byte(input), TransformKindCommand)
	if err == nil {
		t.Error("expected error for prototype pollution key, got nil")
	}
}

// TestTransform_ThOriginPresent asserts that the th-origin marker is set to
// "opencode" in every agent transform output.
func TestTransform_ThOriginPresent(t *testing.T) {
	input := "---\nname: architect\nmodel: opus\ntools: Read\n---\nBody.\n"
	got, err := transformToOpencode([]byte(input), TransformKindCommand)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(got), "th-origin: opencode") {
		t.Error("th-origin: opencode not present in transform output")
	}
}

// TestTransform_CommandArgumentHintDropped asserts that argument-hint is not
// carried forward in the command transform (no opencode equivalent).
func TestTransform_CommandArgumentHintDropped(t *testing.T) {
	input := "---\nname: cmd\nmodel: sonnet\nargument-hint: '<branch>'\nallowed-tools: Bash\n---\nBody.\n"
	got, err := transformToOpencode([]byte(input), TransformKindCommand)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(string(got), "argument-hint") {
		t.Error("argument-hint must be dropped in command transform (no opencode equivalent)")
	}
}
