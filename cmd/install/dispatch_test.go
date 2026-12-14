package main

// Tests for the opencode apply path: --memory-url flag parsing, URL validation,
// optional-skip-if-absent behavior, and the bearer-unset warning being non-blocking.
//
import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Suite -- --memory-url flag parsing (AC-2c)
// ---------------------------------------------------------------------------

// TestParseDispatchFlags_MemoryURLFlag_SpaceSeparated verifies that --memory-url
// followed by a value (space-separated form) is consumed by parseDispatchFlags
// and stored in memoryURLFlag. Without this, the flag falls into `remaining`
// and is silently dropped -- AC-2c requires the flag to be live.
func TestParseDispatchFlags_MemoryURLFlag_SpaceSeparated(t *testing.T) {
	orig := memoryURLFlag
	defer func() { memoryURLFlag = orig }()
	memoryURLFlag = ""

	remaining := parseDispatchFlags([]string{"--memory-url", "https://example.com/mcp", "apply"})

	if memoryURLFlag != "https://example.com/mcp" {
		t.Errorf("memoryURLFlag = %q, want %q", memoryURLFlag, "https://example.com/mcp")
	}
	if len(remaining) != 1 || remaining[0] != "apply" {
		t.Errorf("remaining = %v, want [apply]", remaining)
	}
}

// TestParseDispatchFlags_MemoryURLFlag_EqualsSeparated verifies the --flag=value
// form is also consumed (mirrors existing --runtime=value handling).
func TestParseDispatchFlags_MemoryURLFlag_EqualsSeparated(t *testing.T) {
	orig := memoryURLFlag
	defer func() { memoryURLFlag = orig }()
	memoryURLFlag = ""

	remaining := parseDispatchFlags([]string{"--memory-url=https://example.com/mcp", "apply"})

	if memoryURLFlag != "https://example.com/mcp" {
		t.Errorf("memoryURLFlag = %q, want %q", memoryURLFlag, "https://example.com/mcp")
	}
	if len(remaining) != 1 || remaining[0] != "apply" {
		t.Errorf("remaining = %v, want [apply]", remaining)
	}
}

// TestParseDispatchFlags_MemoryURLFlag_NotDroppedAsUnknown is the key regression
// guard for AC-2c: without the --memory-url case in the switch, the flag and its
// value land in `remaining` and memoryURLFlag stays "". This test would fail if
// the case were removed.
func TestParseDispatchFlags_MemoryURLFlag_NotDroppedAsUnknown(t *testing.T) {
	orig := memoryURLFlag
	defer func() { memoryURLFlag = orig }()
	memoryURLFlag = ""

	remaining := parseDispatchFlags([]string{"--memory-url", "https://mcp.example.com/mcp"})

	// The flag must NOT appear in remaining (it was consumed).
	for _, r := range remaining {
		if strings.Contains(r, "--memory-url") || r == "https://mcp.example.com/mcp" {
			t.Errorf("--memory-url was not consumed; it appeared in remaining: %v", remaining)
		}
	}
	// And the value must have been captured.
	if memoryURLFlag != "https://mcp.example.com/mcp" {
		t.Errorf("memoryURLFlag not set: got %q", memoryURLFlag)
	}
}

// ---------------------------------------------------------------------------
// Suite -- resolveOpencodeMemoryURL (AC-2, AC-2c)
// ---------------------------------------------------------------------------

// TestResolveOpencodeMemoryURL_FromFlag verifies that the --memory-url flag
// value takes priority over the MEMORY_MCP_URL env var.
func TestResolveOpencodeMemoryURL_FromFlag(t *testing.T) {
	orig := memoryURLFlag
	defer func() { memoryURLFlag = orig }()
	memoryURLFlag = "https://flag.example.com/mcp"

	t.Setenv("MEMORY_MCP_URL", "https://env.example.com/mcp")

	got := selectedOpencodeMCP().MemoryURL
	if got != "https://flag.example.com/mcp" {
		t.Errorf("selectedOpencodeMCP().MemoryURL = %q, want flag value", got)
	}
}

func TestOptionalServersRequireExplicitFlags(t *testing.T) {
	originalURL, originalContext := memoryURLFlag, context7Flag
	defer func() { memoryURLFlag, context7Flag = originalURL, originalContext }()
	memoryURLFlag, context7Flag = "", false
	t.Setenv("MEMORY_MCP_URL", "https://env.example.com/mcp")
	t.Setenv("CONTEXT7_API_KEY", "present")
	if selectedOpencodeMCP() != (opencodeMCPValues{}) {
		t.Fatal("ambient environment enabled an integration")
	}
	parseDispatchFlags([]string{"--context7"})
	if selectedOpencodeMCP() != (opencodeMCPValues{Context7Enabled: true}) {
		t.Fatal("expected only Context7")
	}
}

// TestResolveOpencodeMemoryURL_FlagWhitespaceIsTrimmed verifies that a flag
// value with leading/trailing whitespace is trimmed (defensive: shell quoting).
func TestResolveOpencodeMemoryURL_FlagWhitespaceIsTrimmed(t *testing.T) {
	orig := memoryURLFlag
	defer func() { memoryURLFlag = orig }()
	memoryURLFlag = "  https://flag.example.com/mcp  "

	got := selectedOpencodeMCP().MemoryURL
	if got != "https://flag.example.com/mcp" {
		t.Errorf("selectedOpencodeMCP().MemoryURL = %q, want trimmed value", got)
	}
}

// TestResolveOpencodeMemoryURL_AbsentReturnsEmpty verifies that when neither
// --memory-url flag nor MEMORY_MCP_URL env is set, resolveOpencodeMemoryURL
// returns "" (skip-if-absent -- no os.Exit). The caller decides whether the
// empty value means "skip registration" or "error on invalid provided URL".
func TestResolveOpencodeMemoryURL_AbsentReturnsEmpty(t *testing.T) {
	orig := memoryURLFlag
	defer func() { memoryURLFlag = orig }()
	memoryURLFlag = ""

	t.Setenv("MEMORY_MCP_URL", "")

	got := selectedOpencodeMCP().MemoryURL
	if got != "" {
		t.Errorf("selectedOpencodeMCP().MemoryURL = %q, want empty string when absent", got)
	}
}

// ---------------------------------------------------------------------------
// Suite -- validateMCPURL scheme validation (AC-2b)
// ---------------------------------------------------------------------------

// TestValidateMCPURL_AcceptsHTTP verifies that http:// is accepted.
func TestValidateMCPURL_AcceptsHTTP(t *testing.T) {
	if err := validateMCPURL("http://example.com/mcp"); err != nil {
		t.Errorf("validateMCPURL(http) = %v, want nil", err)
	}
}

// TestValidateMCPURL_AcceptsHTTPS verifies that https:// is accepted.
func TestValidateMCPURL_AcceptsHTTPS(t *testing.T) {
	if err := validateMCPURL("https://example.com/mcp"); err != nil {
		t.Errorf("validateMCPURL(https) = %v, want nil", err)
	}
}

// TestValidateMCPURL_RejectsFileScheme verifies that file:// is rejected (AC-2b).
func TestValidateMCPURL_RejectsFileScheme(t *testing.T) {
	if err := validateMCPURL("file:///etc/passwd"); err == nil {
		t.Error("validateMCPURL(file://) should return an error, got nil")
	}
}

// TestValidateMCPURL_RejectsFTPScheme verifies that ftp:// is rejected (AC-2b).
func TestValidateMCPURL_RejectsFTPScheme(t *testing.T) {
	if err := validateMCPURL("ftp://example.com/mcp"); err == nil {
		t.Error("validateMCPURL(ftp://) should return an error, got nil")
	}
}

// TestValidateMCPURL_RejectsJavascriptScheme verifies that javascript: is
// rejected (AC-2b -- the plan explicitly names this as a test case).
func TestValidateMCPURL_RejectsJavascriptScheme(t *testing.T) {
	if err := validateMCPURL("javascript:alert(1)"); err == nil {
		t.Error("validateMCPURL(javascript:) should return an error, got nil")
	}
}

// TestValidateMCPURL_RejectsWhitespaceOnly verifies that an all-whitespace value
// is treated as an invalid scheme (it starts with neither http:// nor https://).
func TestValidateMCPURL_RejectsWhitespaceOnly(t *testing.T) {
	if err := validateMCPURL("   "); err == nil {
		t.Error("validateMCPURL(whitespace) should return an error, got nil")
	}
}

// TestValidateMCPURL_RejectsEmpty verifies that an empty string is rejected.
func TestValidateMCPURL_RejectsEmpty(t *testing.T) {
	if err := validateMCPURL(""); err == nil {
		t.Error("validateMCPURL(\"\") should return an error, got nil")
	}
}

// ---------------------------------------------------------------------------
// Suite -- --runtime first-wins (SEC-001)
// ---------------------------------------------------------------------------

// TestParseDispatchFlags_RuntimeFirstWins verifies that the first --runtime
// occurrence wins and a later --runtime does NOT override it. This is the
// SEC-001 guard: bin/install-opencode.sh pins "--runtime opencode" first; an
// operator-supplied "--runtime claude-code" appended via "$@" must be ignored.
func TestParseDispatchFlags_RuntimeFirstWins(t *testing.T) {
	orig := runtimeFlag
	defer func() { runtimeFlag = orig }()
	runtimeFlag = "claude-code" // reset to default before parsing

	// Simulate: install apply --runtime opencode --scope global --memory-url <url> --runtime claude-code
	// The second --runtime must be ignored.
	parseDispatchFlags([]string{"--runtime", "opencode", "--runtime", "claude-code"})

	if runtimeFlag != "opencode" {
		t.Errorf("first-wins violated: runtimeFlag = %q, want %q", runtimeFlag, "opencode")
	}
}

// TestParseDispatchFlags_RuntimeFirstWins_EqualsSeparated verifies the same
// first-wins behaviour when the second occurrence uses the --flag=value form.
func TestParseDispatchFlags_RuntimeFirstWins_EqualsSeparated(t *testing.T) {
	orig := runtimeFlag
	defer func() { runtimeFlag = orig }()
	runtimeFlag = "claude-code" // reset to default before parsing

	parseDispatchFlags([]string{"--runtime=opencode", "--runtime=claude-code"})

	if runtimeFlag != "opencode" {
		t.Errorf("first-wins (equals form) violated: runtimeFlag = %q, want %q", runtimeFlag, "opencode")
	}
}

// TestParseDispatchFlags_RuntimeFirstWins_MixedForms verifies first-wins
// holds when the two occurrences use different separator forms.
func TestParseDispatchFlags_RuntimeFirstWins_MixedForms(t *testing.T) {
	orig := runtimeFlag
	defer func() { runtimeFlag = orig }()
	runtimeFlag = "claude-code"

	parseDispatchFlags([]string{"--runtime", "opencode", "--runtime=claude-code"})

	if runtimeFlag != "opencode" {
		t.Errorf("first-wins (mixed forms) violated: runtimeFlag = %q, want %q", runtimeFlag, "opencode")
	}
}

// ---------------------------------------------------------------------------
// Suite -- registerOpencodeMCPFromValues (refactored sink; AC-5, AC-6, AC-9)
// ---------------------------------------------------------------------------

// TestRegisterOpencodeMCPFromValues_RegistersMemory verifies that when a valid
// Memory URL is provided, the entry appears in opencode.json with {env:VAR}
// bearer ref (never a literal secret -- SEC-OC-R5 / AC-9).
func TestRegisterOpencodeMCPFromValues_RegistersMemory(t *testing.T) {
	dir := t.TempDir()
	settingsPath := dir + "/opencode.json"

	t.Setenv("MEMORY_MCP_BEARER", "")

	mcp := opencodeMCPValues{
		MemoryURL:       "https://mcp.example.com/mcp",
		Context7Enabled: false,
	}
	registerOpencodeMCPFromValues(mcp, settingsPath, tokenModeEnvRef, opencodeMCPSecrets{})

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("opencode.json not written: %v", err)
	}
	content := string(data)

	// Must contain the {env:MEMORY_MCP_BEARER} reference.
	if !strings.Contains(content, "{env:MEMORY_MCP_BEARER}") {
		t.Error("opencode.json missing {env:MEMORY_MCP_BEARER}")
	}
	// Must NOT contain the word "context7" (disabled).
	if strings.Contains(content, "context7") {
		t.Error("context7 entry unexpectedly written when Context7Enabled=false")
	}
}

// TestRegisterOpencodeMCPFromValues_RegistersContext7 verifies that when
// Context7Enabled is true, the entry appears in opencode.json.
func TestRegisterOpencodeMCPFromValues_RegistersContext7(t *testing.T) {
	dir := t.TempDir()
	settingsPath := dir + "/opencode.json"

	t.Setenv("MEMORY_MCP_BEARER", "")
	t.Setenv("CONTEXT7_API_KEY", "ctx7sk-testkey")

	mcp := opencodeMCPValues{
		MemoryURL:       "",
		Context7Enabled: true,
	}
	registerOpencodeMCPFromValues(mcp, settingsPath, tokenModeEnvRef, opencodeMCPSecrets{})

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("opencode.json not written: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "context7") {
		t.Error("context7 entry missing from opencode.json")
	}
	if strings.Contains(content, "ctx7sk-testkey") {
		t.Error("API key literal found in opencode.json (SEC-OC-R1 violated)")
	}
}

// TestRegisterOpencodeMCPFromValues_InvalidURLIsRejected verifies that an
// invalid Memory URL causes validateMCPURL to return an error (the sink exits
// non-zero on provided-but-invalid URL -- AC-5). Tested via the validator
// directly to avoid in-process os.Exit.
func TestRegisterOpencodeMCPFromValues_InvalidURLIsRejected(t *testing.T) {
	badURL := "javascript:alert(1)"
	if err := validateMCPURL(badURL); err == nil {
		t.Errorf("validateMCPURL(%q) returned nil; provided-but-invalid URL must be rejected (AC-5)", badURL)
	}
}

// TestRegisterOpencodeMCPFromValues_EnvVarRefInJSON verifies that the written
// opencode.json uses {env:VAR} syntax for the bearer (not a literal value).
// This is the SEC-OC-R5 / AC-9 names-only / no-secret-value contract.
func TestRegisterOpencodeMCPFromValues_EnvVarRefInJSON(t *testing.T) {
	dir := t.TempDir()
	settingsPath := dir + "/opencode.json"

	t.Setenv("MEMORY_MCP_BEARER", "literal-secret-must-not-appear")

	mcp := opencodeMCPValues{
		MemoryURL:       "https://mcp.example.com/mcp",
		Context7Enabled: false,
	}
	registerOpencodeMCPFromValues(mcp, settingsPath, tokenModeEnvRef, opencodeMCPSecrets{})

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read opencode.json: %v", err)
	}
	content := string(data)

	if strings.Contains(content, "literal-secret-must-not-appear") {
		t.Error("literal bearer value found in opencode.json (SEC-OC-R5 / AC-9 violated)")
	}
	if !strings.Contains(content, "{env:MEMORY_MCP_BEARER}") {
		t.Error("{env:MEMORY_MCP_BEARER} reference missing from opencode.json")
	}
}

// ---------------------------------------------------------------------------
// Suite -- printOpencodeApplySummary (operator-locked minimal output)
// ---------------------------------------------------------------------------

// TestPrintOpencodeApplySummary_ContainsInstalledSuccessfully verifies that the
// summary prints "Installed successfully." on stdout and then returns -- no detail
// block follows.
func TestPrintOpencodeApplySummary_ContainsInstalledSuccessfully(t *testing.T) {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printOpencodeApplySummary()

	w.Close()
	os.Stdout = oldStdout

	buf := make([]byte, 65536)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	if !strings.Contains(output, "Installed successfully") {
		t.Errorf("summary missing 'Installed successfully' headline:\n%s", output)
	}
}

// ---------------------------------------------------------------------------
// Suite -- summary detail-block absence (operator-locked: ends at "Installed successfully.")
// ---------------------------------------------------------------------------

// TestPrintOpencodeApplySummary_NoComponentsBlock verifies that the
// "Components placed" detail block is absent from the summary output.
func TestPrintOpencodeApplySummary_NoComponentsBlock(t *testing.T) {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printOpencodeApplySummary()

	w.Close()
	os.Stdout = oldStdout

	buf := make([]byte, 65536)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	if strings.Contains(output, "Components placed") {
		t.Errorf("summary contains removed 'Components placed' block:\n%s", output)
	}
	if strings.Contains(output, "agents  ->") || strings.Contains(output, "agents  →") {
		t.Errorf("summary contains removed 'agents ->' line:\n%s", output)
	}
}

// TestPrintOpencodeApplySummary_NoSettingsBlock verifies that the
// "Settings written" detail block is absent from the summary output.
func TestPrintOpencodeApplySummary_NoSettingsBlock(t *testing.T) {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printOpencodeApplySummary()

	w.Close()
	os.Stdout = oldStdout

	buf := make([]byte, 65536)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	if strings.Contains(output, "Settings written") {
		t.Errorf("summary contains removed 'Settings written' block:\n%s", output)
	}
}

// TestPrintOpencodeApplySummary_NoMCPBlock verifies that the "MCP servers"
// status block and per-server state strings are absent from the summary output.
func TestPrintOpencodeApplySummary_NoMCPBlock(t *testing.T) {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printOpencodeApplySummary()

	w.Close()
	os.Stdout = oldStdout

	buf := make([]byte, 65536)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	for _, forbidden := range []string{
		"MCP servers",
		"already configured",
		"skipped",
		"registered",
		"Update later",
	} {
		if strings.Contains(output, forbidden) {
			t.Errorf("summary contains removed detail-block text %q:\n%s", forbidden, output)
		}
	}
}

func TestRegisterOpencodeMCPFromValues_SkipsWhenAbsent(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "opencode.json")

	t.Setenv("MEMORY_MCP_BEARER", "")

	mcp := opencodeMCPValues{
		MemoryURL:       "",
		Context7Enabled: false,
	}
	// If either URL is invalid, the function calls os.Exit(1) — which would
	// abort the test. The absence path should NOT exit.
	registerOpencodeMCPFromValues(mcp, settingsPath, tokenModeEnvRef, opencodeMCPSecrets{})

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read opencode.json: %v", err)
	}
	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("parse opencode.json: %v", err)
	}
	if _, exists := config["default_agent"]; exists {
		t.Error("installation selected a default agent")
	}
	assertOpencodeWorkflowGuide(t, settingsPath)
	if _, ok := config["mcp"]; ok {
		t.Error("mcp config was written despite both servers being absent")
	}
}
