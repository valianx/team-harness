package main

import (
	"fmt"
	"os"
	"strings"
)

// runtimeFlag holds the --runtime flag value (default: claude-code).
var runtimeFlag = "claude-code"

// scopeFlag holds the --scope flag value (default: global).
var scopeFlag = "global"

// opencodeDirFlag holds the --opencode-dir flag value (default: "", uses scope).
var opencodeDirFlag = ""

// codexDirFlag holds the --codex-dir override (default: "", uses scope).
var codexDirFlag = ""

// memoryURLFlag holds the optional --memory-url value. Existing MCP entries are
// preserved; this flag is the explicit opt-in path for operators who already
// manage a compatible knowledge-graph server.
var memoryURLFlag = ""

var context7Flag bool
var nonInteractiveFlag bool

func dispatchSubcommand() bool {
	if len(os.Args) < 2 {
		return false
	}

	// Parse global flags before the subcommand name.
	// Flags may appear as --flag=value or --flag value.
	args := os.Args[1:]
	helpRequested := false
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			helpRequested = true
			break
		}
	}
	args = parseDispatchFlags(args)
	if helpRequested {
		printNativeInstallerHelp()
		return true
	}

	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "setup":
		fmt.Fprintln(os.Stderr, "Configure models in OpenCode. Team Harness no longer writes worker model profiles.")
		os.Exit(1)
		return true
	case "plan":
		runPlanCommand()
		return true
	case "apply":
		runApplyCommand()
		return true
	case "update":
		runUpdateCommand()
		return true
	case "uninstall":
		runUninstallCommand()
		return true
	default:
		return false
	}
}

func printNativeInstallerHelp() {
	fmt.Printf("Team Harness native installer v%s\n\n", version)
	fmt.Println("Usage: install <plan|apply|update|uninstall> --runtime opencode|codex [options]")
	fmt.Println("Codex commands only clean up legacy installer-owned agents. Use the Codex marketplace for the plugin.")
	fmt.Println()
	fmt.Println("  --scope global|project  Select the installation scope (default: global).")
	fmt.Println("  --opencode-dir ABS      Select an explicit OpenCode configuration root.")
	fmt.Println("  --codex-dir ABS         Select an explicit Codex configuration root.")
	fmt.Println("  --non-interactive       Skip lifecycle prompts.")
	fmt.Println("  --context7              Register Context7 using the CONTEXT7_API_KEY environment reference.")
	fmt.Println("  --memory-url URL        Register a Memory MCP endpoint explicitly.")
	fmt.Println("  --yes                   Confirm a lifecycle operation.")
	fmt.Println("  -h, --help              Show help without changing installation state.")
}

// parseDispatchFlags extracts --runtime, --scope, and runtime directory flags from
// args (which may precede or follow the subcommand name). Returns the remaining
// args with flags consumed.
//
// --runtime is FIRST-WINS: once set by an earlier occurrence, a later
// --runtime is ignored with a stderr warning. This makes the pin in
// bin/install-opencode.sh ("--runtime opencode") authoritative — an
// operator-supplied extra "--runtime claude-code" cannot silently override it.
// --scope and --opencode-dir remain last-wins (operators legitimately override
// these via "$@").
func parseDispatchFlags(args []string) []string {
	var remaining []string
	i := 0
	for i < len(args) {
		arg := args[i]
		switch {
		case arg == "--runtime" && i+1 < len(args):
			if runtimeFlag != "claude-code" {
				// Already set by an earlier occurrence — first-wins for --runtime.
				fmt.Fprintf(os.Stderr, "Warning: --runtime already set to %q; ignoring later --runtime %q\n", runtimeFlag, args[i+1])
			} else {
				runtimeFlag = args[i+1]
			}
			i += 2
		case strings.HasPrefix(arg, "--runtime="):
			val := strings.TrimPrefix(arg, "--runtime=")
			if runtimeFlag != "claude-code" {
				// Already set by an earlier occurrence — first-wins for --runtime.
				fmt.Fprintf(os.Stderr, "Warning: --runtime already set to %q; ignoring later --runtime=%q\n", runtimeFlag, val)
			} else {
				runtimeFlag = val
			}
			i++
		case arg == "--scope" && i+1 < len(args):
			scopeFlag = args[i+1]
			i += 2
		case strings.HasPrefix(arg, "--scope="):
			scopeFlag = strings.TrimPrefix(arg, "--scope=")
			i++
		case arg == "--opencode-dir" && i+1 < len(args):
			opencodeDirFlag = args[i+1]
			i += 2
		case strings.HasPrefix(arg, "--opencode-dir="):
			opencodeDirFlag = strings.TrimPrefix(arg, "--opencode-dir=")
			i++
		case arg == "--codex-dir" && i+1 < len(args):
			codexDirFlag = args[i+1]
			i += 2
		case strings.HasPrefix(arg, "--codex-dir="):
			codexDirFlag = strings.TrimPrefix(arg, "--codex-dir=")
			i++
		case arg == "--context7":
			context7Flag = true
			i++
		case arg == "--memory-url" && i+1 < len(args):
			memoryURLFlag = args[i+1]
			i += 2
		case strings.HasPrefix(arg, "--memory-url="):
			memoryURLFlag = strings.TrimPrefix(arg, "--memory-url=")
			i++
		case arg == "--non-interactive", arg == "--yes":
			// Both forms are accepted as aliases (SEC-DR-7).
			nonInteractiveFlag = true
			i++
		case arg == "--opencode-tier", strings.HasPrefix(arg, "--opencode-tier="),
			arg == "--worker-models-file", strings.HasPrefix(arg, "--worker-models-file="),
			arg == "--opencode-cli", strings.HasPrefix(arg, "--opencode-cli="), arg == "--dry-run":
			fmt.Fprintln(os.Stderr, "Use native OpenCode model settings. Team Harness model flags have been retired.")
			os.Exit(1)
		default:
			remaining = append(remaining, arg)
			i++
		}
	}
	return remaining
}

// selectPlacer returns the Placer for the configured runtime and scope.
func selectPlacer() (Placer, error) {
	switch runtimeFlag {
	case "claude-code", "":
		return newClaudeCodePlacer(), nil
	case "opencode":
		return newOpencodePlacer(scopeFlag, opencodeDirFlag)
	case "codex":
		return newCodexPlacer(scopeFlag, codexDirFlag)
	default:
		return nil, fmt.Errorf("unrecognized runtime %q (want claude-code|opencode|codex)", runtimeFlag)
	}
}

func selectTransform(placer Placer) (func([]byte, string, string) ([]byte, error), error) {
	if placer.Runtime() != "opencode" {
		return nil, nil
	}
	return bindOpencodeResources(placer, opencodeRuntimeTransform)
}

// selectLedgerFilename returns the runtime-scoped ledger filename.
// This prevents a claude-code uninstall from removing opencode files.
func selectLedgerFilename() string {
	switch runtimeFlag {
	case "opencode":
		return ledgerFilenameOpencode
	case "codex":
		return ledgerFilenameCodex
	}
	return ledgerFilename
}

// runPlanCommand runs the manifest plan (dry-run) subcommand.
// Exits non-zero on error.
func runPlanCommand() {
	placer, err := selectPlacer()
	if err != nil {
		fmt.Fprintf(os.Stderr, "plan: %v\n", err)
		os.Exit(1)
	}

	// Set the runtime-scoped ledger before any ledger I/O.
	configureLedger(placer)

	modules, components, err := loadDefaultManifests(runtimeFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "plan: load manifests: %v\n", err)
		os.Exit(1)
	}

	transform, err := selectTransform(placer)
	if err != nil {
		fmt.Fprintf(os.Stderr, "plan: %v\n", err)
		os.Exit(1)
	}

	selected := allComponentIDs(components)
	diff, err := ComputePlan(modules, components, selected, placer, EmbeddedAssets(), transform)
	if err != nil {
		fmt.Fprintf(os.Stderr, "plan: compute: %v\n", err)
		os.Exit(1)
	}

	PrintPlan(diff, os.Stdout)
}

// runApplyCommand runs the manifest apply subcommand.
// Exits non-zero on error.
func runApplyCommand() {
	// Show the welcome banner at the top of the apply output (Fix 2).
	// The dispatch path returns before main():70, so the banner would otherwise
	// be skipped entirely for opencode installs.
	printWelcomeBanner()

	placer, err := selectPlacer()
	if err != nil {
		fmt.Fprintf(os.Stderr, "apply: %v\n", err)
		os.Exit(1)
	}

	// Set the runtime-scoped ledger before any ledger I/O.
	configureLedger(placer)

	modules, components, err := loadDefaultManifests(runtimeFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "apply: load manifests: %v\n", err)
		os.Exit(1)
	}

	transform, err := selectTransform(placer)
	if err != nil {
		fmt.Fprintf(os.Stderr, "apply: %v\n", err)
		os.Exit(1)
	}

	selected := allComponentIDs(components)
	diff, err := ComputePlan(modules, components, selected, placer, EmbeddedAssets(), transform)
	if err != nil {
		fmt.Fprintf(os.Stderr, "apply: compute plan: %v\n", err)
		os.Exit(1)
	}
	if runtimeFlag == "opencode" {
		if err := validateTeamHarnessConfigFile(opencodeSettingsConfigPath(placer.ConfigRoot())); err != nil {
			fmt.Fprintf(os.Stderr, "apply: preflight config: %v\n", err)
			os.Exit(1)
		}
		if err := validateOpencodeJSONFile(placer.SettingsDocPath()); err != nil {
			fmt.Fprintf(os.Stderr, "apply: preflight config: %v\n", err)
			os.Exit(1)
		}
	}

	if err := ApplyPlan(diff, placer); err != nil {
		fmt.Fprintf(os.Stderr, "apply: execute: %v\n", err)
		os.Exit(1)
	}

	if runtimeFlag == "opencode" {
		opencodePlacer, ok := placer.(*opencodePlacer)
		if !ok {
			fmt.Fprintln(os.Stderr, "apply: internal error: opencode runtime has unexpected placer type")
			os.Exit(1)
		}
		runOpencodePostApply(opencodePlacer)
		return
	}

	fmt.Printf("apply: done (created %d, updated %d, skipped %d, removed %d)\n",
		len(diff.ToCreate), len(diff.ToUpdate), len(diff.ToSkipHashMatch), len(diff.ToRemove))
}

type opencodeMCPValues struct {
	MemoryURL       string
	Context7Enabled bool
}

func selectedOpencodeMCP() opencodeMCPValues {
	return opencodeMCPValues{MemoryURL: strings.TrimSpace(memoryURLFlag), Context7Enabled: context7Flag}
}

func runOpencodePostApply(placer *opencodePlacer) {
	cfgPath := opencodeSettingsConfigPath(placer.ConfigRoot())
	if err := writeOpencodeTeamHarnessConfig(cfgPath, placer); err != nil {
		fmt.Fprintf(os.Stderr, "apply: write .team-harness.json: %v\n", err)
		os.Exit(1)
	}
	registerOpencodeMCPFromValues(selectedOpencodeMCP(), placer.SettingsDocPath(), tokenModeEnvRef, opencodeMCPSecrets{})
	printOpencodeApplySummary()
}

func registerOpencodeMCPFromValues(mcp opencodeMCPValues, settingsDocPath string, mode tokenMode, secrets opencodeMCPSecrets) MCPRegisterOutcome {
	const context7URL = "https://mcp.context7.com/mcp"

	ctx7Wanted := false

	if mcp.MemoryURL != "" {
		// URL was provided — validate scheme; exit on bad value.
		if err := validateMCPURL(mcp.MemoryURL); err != nil {
			fmt.Fprintf(os.Stderr, "Error: Memory MCP URL is invalid: %s\n", err)
			os.Exit(1)
		}
		// Non-blocking warning when the bearer env var is unset at install time
		// AND we are using env-ref mode. On the literal path the bearer is already
		// embedded in opencode.json — no env var warning needed.
		if mode == tokenModeEnvRef && strings.TrimSpace(os.Getenv("MEMORY_MCP_BEARER")) == "" {
			fmt.Fprintln(os.Stderr, "Warning: MEMORY_MCP_BEARER is not set. opencode will send an empty Authorization header to the Memory MCP until you export MEMORY_MCP_BEARER in your shell.")
		}
	}

	if mcp.Context7Enabled {
		ctx7Wanted = true
	}

	ctx7URL := ""
	if ctx7Wanted {
		ctx7URL = context7URL
	}
	outcome, err := registerOpencodeMCP(mcp.MemoryURL, ctx7URL, settingsDocPath, mode, secrets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "apply: opencode.json configuration: %v\n", err)
		os.Exit(1)
	}
	return outcome
}

func printOpencodeApplySummary() {
	fmt.Println()
	fmt.Println("Installed successfully.")
}

// runUninstallCommand runs the manifest uninstall subcommand.
// Exits non-zero on error.
func runUninstallCommand() {
	placer, err := selectPlacer()
	if err != nil {
		fmt.Fprintf(os.Stderr, "uninstall: %v\n", err)
		os.Exit(1)
	}

	// Set the runtime-scoped ledger before any ledger I/O.
	configureLedger(placer)

	_, components, err := loadDefaultManifests(runtimeFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "uninstall: load manifests: %v\n", err)
		os.Exit(1)
	}

	report, err := Uninstall(allComponentIDs(components), placer)
	if err != nil {
		fmt.Fprintf(os.Stderr, "uninstall: %v\n", err)
		os.Exit(1)
	}

	if report.LedgerIntegrityWarning != "" {
		fmt.Fprintln(os.Stderr, "uninstall:", report.LedgerIntegrityWarning)
		os.Exit(1)
	}

	for _, comp := range report.Removed {
		for _, f := range comp.FilesRemoved {
			fmt.Printf("  removed file: %s\n", f)
		}
		for _, k := range comp.KeysRemoved {
			fmt.Printf("  removed key:  %s\n", k)
		}
	}
	for _, ic := range report.IncompleteComponents {
		fmt.Fprintf(os.Stderr, "  incomplete: %s — %s\n", ic.Component, ic.Err)
	}

	fmt.Printf("uninstall: done (%d components, %d incomplete)\n",
		len(report.Removed), len(report.IncompleteComponents))
	if len(report.IncompleteComponents) > 0 {
		os.Exit(1)
	}
}

// loadDefaultManifests returns the manifest set for the given runtime.
// For claude-code, the existing engine behavior is preserved (empty manifests,
// exercised via tests). For opencode, returns the real component set AND
// validates it against the schema/SEC-05 gates before returning (F3 — the
// production apply path always runs validateManifests so a malformed component
// fails loudly at install time rather than silently mis-emitting later).
func loadDefaultManifests(runtime string) ([]ModuleManifest, []ComponentManifest, error) {
	if runtime == "opencode" {
		modules, components, err := buildOpencodeManifests()
		if err != nil {
			return nil, nil, err
		}
		if err := validateManifests(modules, components, EmbeddedAssets()); err != nil {
			return nil, nil, fmt.Errorf("opencode manifest validation: %w", err)
		}
		return modules, components, nil
	}
	// claude-code: empty manifests (existing behavior — engine exercised via tests).
	return nil, nil, nil
}

// allComponentIDs returns the component ids from the given slice.
func allComponentIDs(components []ComponentManifest) []string {
	ids := make([]string, 0, len(components))
	for _, c := range components {
		ids = append(ids, c.Component)
	}
	return ids
}
