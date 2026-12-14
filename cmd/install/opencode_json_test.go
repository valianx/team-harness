package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBuildOpencodeMemoryEntry_EnvRef(t *testing.T) {
	entry := buildOpencodeMemoryEntry("https://mcp.example.com/mcp", tokenModeEnvRef, opencodeMCPSecrets{})
	if entry == nil {
		t.Fatal("buildOpencodeMemoryEntry returned nil")
	}
	headers := entry["headers"].(map[string]interface{})
	auth := headers["Authorization"].(string)
	if auth != "{env:MEMORY_MCP_BEARER}" {
		t.Errorf("Authorization = %q, want {env:MEMORY_MCP_BEARER} (AC-5)", auth)
	}
}

func TestBuildOpencodeContext7Entry_EnvRef(t *testing.T) {
	entry := buildOpencodeContext7Entry("https://mcp.context7.com/mcp", tokenModeEnvRef, opencodeMCPSecrets{})
	if entry == nil {
		t.Fatal("buildOpencodeContext7Entry returned nil")
	}
	headers := entry["headers"].(map[string]interface{})
	key := headers["CONTEXT7_API_KEY"].(string)
	if key != "{env:CONTEXT7_API_KEY}" {
		t.Errorf("CONTEXT7_API_KEY = %q, want {env:CONTEXT7_API_KEY} (AC-5)", key)
	}
}

func TestRegisterOpencodeMCP_EnvRef_WritesEnvRefs(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")

	_, err := registerOpencodeMCP(
		"https://mcp.example.com/mcp",
		"https://mcp.context7.com/mcp",
		docPath,
		tokenModeEnvRef,
		opencodeMCPSecrets{},
	)
	if err != nil {
		t.Fatalf("registerOpencodeMCP: %v", err)
	}

	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read opencode.json: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "{env:MEMORY_MCP_BEARER}") {
		t.Error("{env:MEMORY_MCP_BEARER} missing from opencode.json (AC-5)")
	}
	if !strings.Contains(content, "{env:CONTEXT7_API_KEY}") {
		t.Error("{env:CONTEXT7_API_KEY} missing from opencode.json (AC-5)")
	}
}

func TestBuildOpencodeMemoryEntry_Literal(t *testing.T) {
	secrets := opencodeMCPSecrets{MemoryBearer: "tok", Context7Key: "key"}
	entry := buildOpencodeMemoryEntry("https://mcp.example.com/mcp", tokenModeLiteral, secrets)
	if entry == nil {
		t.Fatal("buildOpencodeMemoryEntry returned nil")
	}
	headers := entry["headers"].(map[string]interface{})
	auth := headers["Authorization"].(string)
	if auth != "Bearer tok" {
		t.Errorf("Authorization = %q, want Bearer tok (AC-6)", auth)
	}
}

func TestBuildOpencodeContext7Entry_Literal(t *testing.T) {
	secrets := opencodeMCPSecrets{MemoryBearer: "tok", Context7Key: "key"}
	entry := buildOpencodeContext7Entry("https://mcp.context7.com/mcp", tokenModeLiteral, secrets)
	if entry == nil {
		t.Fatal("buildOpencodeContext7Entry returned nil")
	}
	headers := entry["headers"].(map[string]interface{})
	k := headers["CONTEXT7_API_KEY"].(string)
	if k != "key" {
		t.Errorf("CONTEXT7_API_KEY = %q, want key (AC-6)", k)
	}
}

func TestRegisterOpencodeMCP_Literal_WritesLiteralValues(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")

	secrets := opencodeMCPSecrets{MemoryBearer: "tok", Context7Key: "key"}
	_, err := registerOpencodeMCP(
		"https://mcp.example.com/mcp",
		"https://mcp.context7.com/mcp",
		docPath,
		tokenModeLiteral,
		secrets,
	)
	if err != nil {
		t.Fatalf("registerOpencodeMCP: %v", err)
	}

	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read opencode.json: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "Bearer tok") {
		t.Error("Bearer tok not found in opencode.json (AC-6)")
	}
	if !strings.Contains(content, `"key"`) {
		t.Error("literal key value not found in opencode.json (AC-6)")
	}
}

func TestRegisterOpencodeMCP_Literal_NotInTeamHarnessConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".team-harness.json")
	placer := newOpencodePlacerAt(dir)

	t.Setenv("MEMORY_MCP_BEARER", "fake-bearer-literal")
	t.Setenv("CONTEXT7_API_KEY", "fake-ctx7-literal")
	if err := writeOpencodeTeamHarnessConfig(cfgPath, placer); err != nil {
		t.Fatalf("writeOpencodeTeamHarnessConfig: %v", err)
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read .team-harness.json: %v", err)
	}
	content := string(data)

	// These synthetic token values must NEVER appear in .team-harness.json.
	for _, secret := range []string{"fake-bearer-literal", "fake-ctx7-literal"} {
		if strings.Contains(content, secret) {
			t.Errorf("secret %q found in .team-harness.json (AC-8 violated)", secret)
		}
	}

	// The file must be valid JSON.
	var check interface{}
	if err := json.Unmarshal(data, &check); err != nil {
		t.Errorf(".team-harness.json is invalid JSON: %v", err)
	}
}

func TestPrintOpencodeApplySummary_NoLiteralSecretInOutput(t *testing.T) {
	// Capture stdout.
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printOpencodeApplySummary()

	w.Close()
	os.Stdout = oldStdout

	buf := make([]byte, 65536)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	// These synthetic literal values must NOT appear in the summary.
	for _, secret := range []string{"fake-bearer-literal", "fake-ctx7-literal"} {
		if strings.Contains(output, secret) {
			t.Errorf("secret %q found in apply summary output (AC-8 / SEC-OC-R5 violated)", secret)
		}
	}
}

func TestRegisterOpencodeMCP_FileMode_EnvRef(t *testing.T) {
	if isWindows() {
		t.Skip("file mode bits are not enforced on Windows (AC-12 Windows clause)")
	}

	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")

	_, err := registerOpencodeMCP(
		"https://mcp.example.com/mcp",
		"https://mcp.context7.com/mcp",
		docPath,
		tokenModeEnvRef,
		opencodeMCPSecrets{},
	)
	if err != nil {
		t.Fatalf("registerOpencodeMCP (env-ref): %v", err)
	}

	info, err := os.Stat(docPath)
	if err != nil {
		t.Fatalf("stat opencode.json: %v", err)
	}
	// AC-12 binding contract: 0o600 UNCONDITIONALLY (not 0o644).
	if info.Mode().Perm() != 0o600 {
		t.Errorf("opencode.json mode = %o, want 0o600 (AC-12 env-ref path)", info.Mode().Perm())
	}
}

func TestRegisterOpencodeMCP_FileMode_Literal(t *testing.T) {
	if isWindows() {
		t.Skip("file mode bits are not enforced on Windows (AC-12 Windows clause)")
	}

	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")

	secrets := opencodeMCPSecrets{MemoryBearer: "tok", Context7Key: "key"}
	_, err := registerOpencodeMCP(
		"https://mcp.example.com/mcp",
		"https://mcp.context7.com/mcp",
		docPath,
		tokenModeLiteral,
		secrets,
	)
	if err != nil {
		t.Fatalf("registerOpencodeMCP (literal): %v", err)
	}

	info, err := os.Stat(docPath)
	if err != nil {
		t.Fatalf("stat opencode.json: %v", err)
	}
	// AC-12 binding contract: 0o600 UNCONDITIONALLY (both literal and env-ref paths).
	if info.Mode().Perm() != 0o600 {
		t.Errorf("opencode.json mode = %o, want 0o600 (AC-12 literal path)", info.Mode().Perm())
	}
}

func TestRegisterOpencodeMCP_FreshRun_ReturnsAdded(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")

	outcome, err := registerOpencodeMCP(
		"https://mcp.example.com/mcp",
		"https://mcp.context7.com/mcp",
		docPath,
		tokenModeEnvRef,
		opencodeMCPSecrets{},
	)
	if err != nil {
		t.Fatalf("registerOpencodeMCP: %v", err)
	}

	if outcome.Memory != MCPStatusAdded {
		t.Errorf("Memory outcome = %q, want %q (fresh run — fix: real per-run MCP state)", outcome.Memory, MCPStatusAdded)
	}
	if outcome.Context7 != MCPStatusAdded {
		t.Errorf("Context7 outcome = %q, want %q (fresh run — fix: real per-run MCP state)", outcome.Context7, MCPStatusAdded)
	}
}

func TestRegisterOpencodeMCP_IdempotentReRun_ReturnsAlreadyConfigured(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")

	// First run — writes the file.
	if _, err := registerOpencodeMCP(
		"https://mcp.example.com/mcp",
		"https://mcp.context7.com/mcp",
		docPath,
		tokenModeEnvRef,
		opencodeMCPSecrets{},
	); err != nil {
		t.Fatalf("first registerOpencodeMCP: %v", err)
	}

	// Second run — identical parameters, nothing should change.
	outcome, err := registerOpencodeMCP(
		"https://mcp.example.com/mcp",
		"https://mcp.context7.com/mcp",
		docPath,
		tokenModeEnvRef,
		opencodeMCPSecrets{},
	)
	if err != nil {
		t.Fatalf("second registerOpencodeMCP: %v", err)
	}

	if outcome.Memory != MCPStatusAlreadyConfigured {
		t.Errorf("Memory outcome = %q, want %q on idempotent re-run (fix: real per-run MCP state)", outcome.Memory, MCPStatusAlreadyConfigured)
	}
	if outcome.Context7 != MCPStatusAlreadyConfigured {
		t.Errorf("Context7 outcome = %q, want %q on idempotent re-run (fix: real per-run MCP state)", outcome.Context7, MCPStatusAlreadyConfigured)
	}
}

func TestRegisterOpencodeMCP_CustomNestedHeadersAreIdempotent(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")
	memURL := "https://mcp.example.com/mcp"
	contextURL := "https://mcp.context7.com/mcp"

	if _, err := registerOpencodeMCP(memURL, contextURL, docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err != nil {
		t.Fatalf("first registerOpencodeMCP: %v", err)
	}

	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read initial opencode.json: %v", err)
	}
	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("unmarshal initial opencode.json: %v", err)
	}
	mcp := config["mcp"].(map[string]interface{})
	for name, header := range map[string]string{
		"memory":   "X-Memory-Custom",
		"context7": "X-Context7-Custom",
	} {
		entry := mcp[name].(map[string]interface{})
		headers := entry["headers"].(map[string]interface{})
		headers[header] = "operator-owned"
	}
	mutated, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		t.Fatalf("marshal custom-header fixture: %v", err)
	}
	mutated = append(mutated, '\n')
	if err := os.WriteFile(docPath, mutated, 0o600); err != nil {
		t.Fatalf("write custom-header fixture: %v", err)
	}
	before, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read before rerun: %v", err)
	}

	outcome, err := registerOpencodeMCP(memURL, contextURL, docPath, tokenModeEnvRef, opencodeMCPSecrets{})
	if err != nil {
		t.Fatalf("second registerOpencodeMCP: %v", err)
	}
	if outcome.Memory != MCPStatusAlreadyConfigured || outcome.Context7 != MCPStatusAlreadyConfigured {
		t.Fatalf("custom nested headers caused an update: memory=%q context7=%q", outcome.Memory, outcome.Context7)
	}
	after, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read after rerun: %v", err)
	}
	if !bytes.Equal(after, before) {
		t.Fatal("matching nested header maps rewrote opencode.json")
	}
	backups, err := filepath.Glob(docPath + ".bak-*")
	if err != nil {
		t.Fatalf("glob backups: %v", err)
	}
	if len(backups) != 0 {
		t.Fatalf("matching nested header maps created backups: %v", backups)
	}
}

func TestRegisterOpencodeMCP_GenuineAbsence_ReturnsSkipped(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")

	// Empty URLs → both servers skipped.
	outcome, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{})
	if err != nil {
		t.Fatalf("registerOpencodeMCP: %v", err)
	}

	if outcome.Memory != MCPStatusSkipped {
		t.Errorf("Memory outcome = %q, want %q (absent URL — fix: real per-run MCP state)", outcome.Memory, MCPStatusSkipped)
	}
	if outcome.Context7 != MCPStatusSkipped {
		t.Errorf("Context7 outcome = %q, want %q (absent URL — fix: real per-run MCP state)", outcome.Context7, MCPStatusSkipped)
	}

	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read opencode.json: %v", err)
	}
	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("parse opencode.json: %v", err)
	}
	if _, exists := config["default_agent"]; exists {
		t.Error("fresh installation selected a default agent")
	}
	assertOpencodeWorkflowGuide(t, docPath)
}

func TestRegisterOpencodeMCP_DefaultAgentPreservesOtherConfig(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")
	seed := []byte(`{"default_agent":"build","model":"openai/example","share":"disabled"}`)
	if err := os.WriteFile(docPath, seed, 0o600); err != nil {
		t.Fatalf("seed opencode.json: %v", err)
	}

	if _, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err != nil {
		t.Fatalf("registerOpencodeMCP: %v", err)
	}
	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read opencode.json: %v", err)
	}
	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("parse opencode.json: %v", err)
	}
	if config["default_agent"] != "build" {
		t.Errorf("default_agent = %v, want build", config["default_agent"])
	}
	if config["model"] != "openai/example" || config["share"] != "disabled" {
		t.Errorf("operator config was not preserved: %v", config)
	}
}

func TestRegisterOpencodeMCP_GuidePreservesSelectionAndInstructions(t *testing.T) {
	for _, selected := range []string{"", "build", "custom-general", opencodeDefaultAgent} {
		t.Run(selected, func(t *testing.T) {
			docPath := filepath.Join(t.TempDir(), "opencode.json")
			seed := map[string]interface{}{"instructions": []string{"company.md", "https://example.com/team.md"}, "permission": map[string]string{"edit": "ask"}}
			if selected != "" {
				seed["default_agent"] = selected
			}
			if err := os.WriteFile(docPath, mustMarshalJSON(seed), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err != nil {
				t.Fatal(err)
			}
			raw, first, err := readSettingsDoc(docPath)
			if err != nil {
				t.Fatal(err)
			}
			var actual string
			_ = json.Unmarshal(raw["default_agent"], &actual)
			if actual != selected || (selected == "" && raw["default_agent"] != nil) {
				t.Fatal("default selection changed")
			}
			instructions, err := opencodeInstructions(raw)
			if err != nil || len(instructions) != 3 || instructions[0] != "company.md" || instructions[1] != "https://example.com/team.md" || instructions[2] != opencodeGuidePath(docPath) {
				t.Fatalf("instructions changed unexpectedly: %v, %v", instructions, err)
			}
			var permission map[string]string
			if json.Unmarshal(raw["permission"], &permission) != nil || permission["edit"] != "ask" || len(permission) != 1 {
				t.Fatal("permission changed")
			}
			assertOpencodeWorkflowGuide(t, docPath)
			backups, _ := filepath.Glob(docPath + ".bak-*")
			if _, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err != nil {
				t.Fatal(err)
			}
			_, second, err := readSettingsDoc(docPath)
			if err != nil || string(first) != string(second) {
				t.Fatal("repeated registration changed config")
			}
			afterBackups, _ := filepath.Glob(docPath + ".bak-*")
			if len(backups) != len(afterBackups) {
				t.Fatal("no-op registration created a backup")
			}
		})
	}
}

func TestRegisterOpencodeMCP_RejectsMalformedInstructionsBeforeWrite(t *testing.T) {
	for _, seed := range []string{`null`, `{"instructions":null}`, `{"instructions":"company.md"}`, `{"instructions":[1]}`, `{"instructions":["company.md",null]}`} {
		docPath := filepath.Join(t.TempDir(), "opencode.json")
		if err := os.WriteFile(docPath, []byte(seed), 0o600); err != nil {
			t.Fatal(err)
		}
		if validateOpencodeJSONFile(docPath) == nil {
			t.Fatalf("preflight accepted %s", seed)
		}
		if _, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err == nil {
			t.Fatalf("registration accepted %s", seed)
		}
		after, err := os.ReadFile(docPath)
		if err != nil || string(after) != seed {
			t.Fatal("invalid config changed")
		}
		backups, _ := filepath.Glob(docPath + ".bak-*")
		if len(backups) != 0 {
			t.Fatal("invalid config created backup")
		}
	}
}

func TestRegisterOpencodeMCP_DeduplicatesOnlyManagedGuide(t *testing.T) {
	docPath := filepath.Join(t.TempDir(), "opencode.json")
	guide := opencodeGuidePath(docPath)
	seed := map[string]interface{}{"default_agent": "build", "instructions": []string{"company.md", guide, "company.md", guide}}
	if err := os.WriteFile(docPath, mustMarshalJSON(seed), 0o600); err != nil {
		t.Fatal(err)
	}
	if configured, err := opencodeWorkflowGuideConfigured(docPath); err != nil || configured {
		t.Fatalf("duplicate association considered current: %t, %v", configured, err)
	}
	if _, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err != nil {
		t.Fatal(err)
	}
	raw, first, err := readSettingsDoc(docPath)
	if err != nil {
		t.Fatal(err)
	}
	instructions, err := opencodeInstructions(raw)
	if err != nil || len(instructions) != 3 || instructions[0] != "company.md" || instructions[1] != guide || instructions[2] != "company.md" {
		t.Fatalf("unexpected instructions: %v, %v", instructions, err)
	}
	if string(raw["default_agent"]) != `"build"` {
		t.Fatal("operator agent changed")
	}
	assertOpencodeWorkflowGuide(t, docPath)
	if _, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err != nil {
		t.Fatal(err)
	}
	_, second, err := readSettingsDoc(docPath)
	if err != nil || string(first) != string(second) {
		t.Fatal("repeat registration changed config")
	}
}

func TestRegisterOpencodeMCP_TightensExistingFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced on Windows")
	}
	dir := t.TempDir()
	docPath := filepath.Join(dir, "opencode.json")
	if err := os.WriteFile(docPath, []byte(`{"default_agent":"build"}`), 0o644); err != nil {
		t.Fatalf("seed opencode.json: %v", err)
	}
	if _, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err != nil {
		t.Fatalf("registerOpencodeMCP: %v", err)
	}
	info, err := os.Stat(docPath)
	if err != nil {
		t.Fatalf("stat opencode.json: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("opencode.json mode = %o, want 600", info.Mode().Perm())
	}
}

func TestRegisterOpencodeMCP_RejectsSymlinkLeaf(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink setup requires platform privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target.json")
	docPath := filepath.Join(dir, "opencode.json")
	if err := os.WriteFile(target, []byte(`{"default_agent":"build"}`), 0o600); err != nil {
		t.Fatalf("seed target: %v", err)
	}
	if err := os.Symlink(target, docPath); err != nil {
		t.Fatalf("create symlink: %v", err)
	}
	if _, err := registerOpencodeMCP("", "", docPath, tokenModeEnvRef, opencodeMCPSecrets{}); err == nil {
		t.Fatal("registerOpencodeMCP followed a symlink leaf")
	}
	backups, err := filepath.Glob(docPath + ".bak-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 0 {
		t.Fatalf("registerOpencodeMCP created a backup before rejecting the symlink: %v", backups)
	}
}

func TestPrintOpencodeApplySummary_ReRun_NoPerRunStateInOutput(t *testing.T) {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printOpencodeApplySummary()

	w.Close()
	os.Stdout = oldStdout

	buf := make([]byte, 65536)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	for _, absent := range []string{"already configured", "registered", "skipped"} {
		if strings.Contains(output, absent) {
			t.Errorf("summary contains per-run MCP state text %q (detail block must be absent):\n%s", absent, output)
		}
	}
	// The headline must still be present.
	if !strings.Contains(output, "Installed successfully") {
		t.Errorf("summary missing 'Installed successfully' headline:\n%s", output)
	}
}
